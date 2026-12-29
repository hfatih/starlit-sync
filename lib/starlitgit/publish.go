// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/syncthing/syncthing/lib/config"
)

// Keep the destination paused while either the batch or its recovery is
// writing, including when another GUI or REST client modifies the config.
type releaseGuard struct{}

func (*releaseGuard) String() string                                     { return "local Git release" }
func (*releaseGuard) CommitConfiguration(_, _ config.Configuration) bool { return true }
func (*releaseGuard) VerifyConfiguration(from, to config.Configuration) error {
	if !reflect.DeepEqual(from.Folders, to.Folders) {
		return errors.New("Release in progress. Retry the folder edit shortly.")
	}
	return nil
}

func (p *project) guarded(fn func() error) error {
	guard := new(releaseGuard)
	cfg := p.cfg.Subscribe(guard)
	defer p.cfg.Unsubscribe(guard)
	f, _, ok := cfg.Folder(p.to.ID)
	source, _, exists := cfg.Folder(p.from.ID)
	if !ok || !exists || !f.Paused || !sameFolder(source, p.from) || !sameFolder(f, p.to) || source.Paused != p.from.Paused {
		return errors.New("Release folder configuration changed")
	}
	// A new share may have been added while reading Git, before subscribing.
	if err := checkReleaseLayout(p.cfg.Folders(), filepath.Dir(filepath.Dir(p.file)), p.to.ID, p.target); err != nil {
		return err
	}
	return fn()
}

func sameFolder(current, expected config.FolderConfiguration) bool {
	return current.Path == expected.Path && current.Type == expected.Type &&
		current.FilesystemType == expected.FilesystemType && current.MarkerName == expected.MarkerName &&
		slices.Equal(recipients(current), recipients(expected))
}

// Stop Syncthing's watcher, scanner and sender before modifying a batch.
// Wait for the model subscriber, then persist the pause for crash recovery.
func (p *project) pause(want bool) error {
	changed := false
	waiter, err := p.cfg.Modify(func(cfg *config.Configuration) {
		f, i, ok := cfg.Folder(p.to.ID)
		if !ok || !sameFolder(f, p.to) || f.Paused == want {
			return
		}
		cfg.Folders[i].Paused = want
		changed = true
	})
	if err != nil {
		return err
	}
	if !changed {
		return errors.New("Release folder configuration changed")
	}
	waiter.Wait()
	return p.cfg.Save()
}

func (c Change) matchesSource(f folder, scratch []byte) bool {
	expected := c.After
	if len(c.Lines) > 0 {
		expected = c.Source
	}
	_, actual, _, err := f.readInto(c.Path, maxBatch, scratch, false)
	return err == nil && actual == expected
}

func (p *project) check(ctx context.Context, item *Review, v pair, modes []os.FileMode) error {
	scratch := make([]byte, 64<<10)
	for i, c := range item.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !v.allowed(c.Path) || (item.Undo == 0 && !c.matchesSource(v.test, scratch)) {
			return stale(c.Path)
		}
		_, digest, _, err := v.live.readInto(c.Path, maxBatch, scratch, false)
		if err != nil || digest != c.Before {
			return stale(c.Path)
		}
		if modes == nil {
			continue
		}
		info, err := v.live.stat(c.Path)
		if err != nil {
			return err
		}
		modes[i] = 0644
		if info != nil {
			modes[i] = info.Mode().Perm()
		} else if item.Undo != 0 {
			// A legacy release did not persist deleted permissions. Do not
			// grant other users access to a restored private file by default.
			modes[i] = 0600
			if mode, ok := p.get(item.Undo).DeletedModes[c.Path]; ok {
				modes[i] = mode.Perm()
			}
		}
	}
	return v.checkConflicts(ctx, item)
}

func (p *project) releaseHead(ctx context.Context) (string, error) {
	current, err := p.repo.run(ctx, nil, "for-each-ref", "--format=%(objectname)", "refs/heads/live")
	return strings.TrimSpace(string(current)), err
}

func (p *project) verifyHead(ctx context.Context) error {
	head, err := p.releaseHead(ctx)
	if err != nil {
		return err
	}
	if head != p.Head {
		return errors.New("Release history and the review board do not match")
	}
	return nil
}

func (p *project) preflight(ctx context.Context, item *Review, keep bool) ([]contents, error) {
	if !slices.Equal(item.Recipients, recipients(p.to)) {
		return nil, errors.New("Release devices changed. Open a new review.")
	}
	if item.Undo != 0 {
		if err := p.checkRevert(ctx, p.get(item.Undo), item); err != nil {
			return nil, err
		}
	}
	v, err := p.open()
	if err != nil {
		return nil, err
	}
	err = p.check(ctx, item, v, nil)
	v.close()
	if err != nil {
		return nil, err
	}
	data, err := p.repo.reviewBlobs(ctx, item.Commit, item.Files, keep)
	if err != nil {
		return nil, err
	}
	if err = p.verifyHead(ctx); err != nil {
		return nil, err
	}
	return data, ctx.Err()
}

func (p *project) publish(ctx context.Context, item *Review, ready func(string) error) (string, error) {
	data, err := p.preflight(ctx, item, true)
	if err != nil {
		return "", err
	}
	// Reading a large PR can take time. Check the current sync state before
	// creating the release ref and pausing the destination.
	if ready != nil {
		for _, id := range []string{p.from.ID, p.to.ID} {
			if err = ready(id); err != nil {
				return "", err
			}
		}
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	next, err := p.repo.snapshot(ctx, item, data, p.Head, true, len(item.Commit))
	if err != nil {
		return "", err
	}
	// Recovery after a restart reads this ref. Check it while the original
	// files are still present and before stopping the sync runner.
	if err := p.repo.verifyRelease(ctx, next, item, p.Head); err != nil {
		return "", err
	}
	if _, err := p.repo.reviewBlobs(ctx, next, item.Files, false); err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if err = p.pause(true); err != nil {
		return "", err
	}
	// Once the destination is paused, losing the HTTP client must not kill
	// Git halfway through an update. Keep a bounded local deadline.
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
	defer cancel()
	if err = p.guarded(func() error { return p.apply(finish, item, data, next) }); err != nil {
		if p.Pending != nil {
			warning, e := p.recover(ctx, data)
			if e != nil {
				return "", fmt.Errorf("Release interrupted. Keep the folder paused until recovery: %w", e)
			}
			if warning != "" {
				return "", errors.New(warning)
			}
		} else if e := p.pause(false); e != nil {
			return "", e
		}
		return "", err
	}
	return p.resume(item, false), nil
}

// Both paths have already committed their local state. Never present a
// resume or scheduling problem as a reason to replay the write.
func (p *project) resume(item *Review, recovered bool) string {
	if err := p.pause(false); err != nil {
		if recovered {
			return "Previous files restored. Check the release folder and resume sync manually."
		}
		return "Files saved. Check the release folder and resume sync manually."
	}
	if p.rehash != nil {
		if err := p.rehash(p.to.ID, item.paths()); err != nil {
			return "Local changes saved. Check the release folder and rescan before continuing."
		}
	}
	return ""
}

func (r *Review) paths() []string {
	paths := make([]string, len(r.Files))
	for i, c := range r.Files {
		paths[i] = c.Path
	}
	return paths
}

func (p *project) apply(ctx context.Context, item *Review, data []contents, next string) error {
	v, err := p.open()
	if err != nil {
		return err
	}
	defer v.close()
	modes := make([]os.FileMode, len(item.Files))
	if err = p.check(ctx, item, v, modes); err != nil {
		return err
	}
	if err = p.verifyHead(ctx); err != nil {
		return err
	}
	if info, e := os.Lstat(p.progressFile()); !errors.Is(e, os.ErrNotExist) && (e != nil || !info.Mode().IsRegular()) {
		return errProgress
	}
	p.Pending = &Journal{Attempt: rand.Text(), Source: p.source, Test: p.from.ID, Live: p.to.ID, Target: p.target, ID: item.ID, Modes: modes, Next: next}
	// Install the empty cursor before the board points to it. Neither file
	// can authorize any release writes on its own.
	if err = p.bindProgress(); err == nil {
		err = p.markProgress(0, false)
	}
	if err == nil {
		err = p.save()
	}
	if err != nil {
		p.Pending = nil
		return err
	}
	for i, c := range item.Files {
		if err = ctx.Err(); err != nil {
			return err
		}
		begin := func() error { return p.markProgress(i, true) }
		if err = v.live.replaceWithIntent(c.Path, c.Before, c.After, data[i].after, modes[i], begin); err != nil {
			// A failed final content check or exclusive creation is definitive.
			// Do not let recovery claim an identical file created by someone else.
			if p.Pending.InFlight && errors.Is(err, errFileChanged) {
				if e := p.markProgress(i, false); e != nil {
					return e
				}
			}
			return err
		}
		if err = p.markProgress(i+1, false); err != nil {
			return err
		}
	}
	if err = p.verifyBatch(ctx, item, true); err != nil {
		return err
	}
	prev := p.Head
	if prev == "" {
		prev = strings.Repeat("0", len(next))
	}
	if _, err = p.repo.run(ctx, nil, "update-ref", "refs/heads/live", next, prev); err != nil {
		return err
	}
	pending := p.Pending
	oldHead := p.Head
	oldSettled := p.Settled
	p.Settled = p.progressKey
	p.Head = next
	p.Pending = nil
	item.Release = next
	for i, c := range item.Files {
		if c.After == "" {
			if item.DeletedModes == nil {
				item.DeletedModes = make(map[string]os.FileMode)
			}
			item.DeletedModes[c.Path] = modes[i]
		}
	}
	item.State = "published"
	item.record("publish", "")
	if err = p.save(); err != nil {
		p.Pending = pending
		p.Head = oldHead
		p.Settled = oldSettled
		item.Release = ""
		item.DeletedModes = nil
		item.State = "approved"
		item.History = item.History[:len(item.History)-1]
		return err
	}
	_ = os.Remove(p.progressFile())
	return nil
}

// A bound recovery reads only the local snapshot and the release folder.
// Legacy journals and publications still require both original folders.
func (p *project) openBatch(publishing bool) (pair, error) {
	if publishing || p.Pending.Attempt == "" {
		return p.open()
	}
	live, err := openFolder(p.to, p.target)
	return pair{live: live}, err
}

// Reopen to catch changes to the folder targets and ignore rules made while
// the batch was being written. Do not clear the journal on a mismatch.
func (p *project) verifyBatch(ctx context.Context, item *Review, publishing bool) error {
	v, err := p.openBatch(publishing)
	if err != nil {
		return err
	}
	defer v.close()
	scratch := make([]byte, 64<<10)
	for _, c := range item.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !v.batchAllowed(c.Path) || (publishing && item.Undo == 0 && !c.matchesSource(v.test, scratch)) {
			return stale(c.Path)
		}
		want := c.Before
		if publishing {
			want = c.After
		}
		if _, actual, _, err := v.live.readInto(c.Path, maxBatch, scratch, false); err != nil || actual != want {
			return stale(c.Path)
		}
	}
	if publishing {
		if err := v.checkConflicts(ctx, item); err != nil {
			return err
		}
	}
	if p.prepareRehash != nil {
		return p.prepareRehash(p.to.ID, item.paths())
	}
	return nil
}

// Restore only known before/after states. Never overwrite a third-party edit.
func (p *project) recover(ctx context.Context, data []contents) (string, error) {
	item := p.get(p.Pending.ID)
	if data == nil && ctx.Err() != nil {
		return "", ctx.Err()
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
	defer cancel()
	if err := p.guarded(func() error { return p.restore(finish, data) }); err != nil {
		return "", err
	}
	return p.resume(item, true), nil
}

func (p *project) restore(ctx context.Context, data []contents) error {
	if (p.Pending.Test != "" && p.Pending.Test != p.from.ID) || (p.Pending.Live != "" && p.Pending.Live != p.to.ID) ||
		(p.Pending.Target != "" && p.Pending.Target != p.target) {
		return errors.New("Release folder configuration changed")
	}
	item := p.get(p.Pending.ID)
	if item == nil || item.State != "approved" || p.Pending.Next == "" || p.Pending.Next == p.Head || len(item.Files) == 0 || len(p.Pending.Modes) != len(item.Files) {
		return errors.New("Incomplete recovery journal")
	}
	if !slices.Equal(item.Recipients, recipients(p.to)) {
		return errors.New("Restore the original release devices before recovery")
	}
	completed := len(item.Files)
	if p.Pending.Completed != nil {
		completed = *p.Pending.Completed
		if completed < 0 || completed > len(item.Files) {
			return errors.New("Incomplete recovery journal")
		}
		// Only an explicit recovery request confirmed the uncertain path.
		// Never undo an unconfirmed creation during automatic rollback.
		if data == nil && p.Pending.Attempt != "" && p.Pending.InFlight {
			completed++
		}
	}
	// A crash may have advanced the branch before the board was saved.
	head, err := p.releaseHead(ctx)
	if err != nil {
		return err
	}
	if head != p.Head && head != p.Pending.Next {
		return errors.New("Release history changed. Keep the release folder paused.")
	}
	v, err := p.openBatch(false)
	if err != nil {
		return err
	}
	defer v.close()
	// In-process recovery already owns the verified before/after bytes.
	// After a restart, read the exact interrupted release from its journal.
	if data == nil {
		// Older journals with no recorded target predate this validation.
		if p.Pending.Target != "" {
			if err = p.repo.verifyRelease(ctx, p.Pending.Next, item, p.Head); err != nil {
				return err
			}
		}
		data, err = p.repo.reviewBlobs(ctx, p.Pending.Next, item.Files, true)
		if err != nil {
			return err
		}
	}
	// Check the entire set before touching even the first file.
	var revert []int
	scratch := make([]byte, 64<<10)
	for i, c := range item.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !v.batchAllowed(c.Path) {
			return stale(c.Path)
		}
		_, actual, _, e := v.live.readInto(c.Path, maxBatch, scratch, false)
		if e != nil {
			return e
		}
		// A concurrently created file may have the exact proposed bytes.
		// Do not remove or overwrite it if this release never wrote it.
		if i < completed && actual == c.After {
			revert = append(revert, i)
		} else if actual != c.Before {
			return stale(c.Path)
		}
	}
	// Shrink the eligible prefix after each rollback. A second interruption
	// cannot make an already restored path eligible for another write.
	for _, i := range slices.Backward(revert) {
		if err := ctx.Err(); err != nil {
			return err
		}
		c := item.Files[i]
		begin := func() error { return p.markProgress(i, true) }
		if err = v.live.replaceWithIntent(c.Path, c.After, c.Before, data[i].before, p.Pending.Modes[i], begin); err != nil {
			return err
		}
		if err = p.markProgress(i, false); err != nil {
			return err
		}
	}
	if p.Pending.Attempt != "" && (*p.Pending.Completed != 0 || p.Pending.InFlight) {
		if err = p.markProgress(0, false); err != nil {
			return err
		}
	}
	if err = p.verifyBatch(ctx, item, false); err != nil {
		return err
	}
	if head == p.Pending.Next {
		if p.Head == "" {
			_, err = p.repo.run(ctx, nil, "update-ref", "-d", "refs/heads/live", p.Pending.Next)
		} else {
			_, err = p.repo.run(ctx, nil, "update-ref", "refs/heads/live", p.Head, p.Pending.Next)
		}
		if err != nil {
			return err
		}
	}
	if err = p.verifyHead(ctx); err != nil {
		return err
	}
	pending := p.Pending
	oldSettled := p.Settled
	p.Settled = p.progressKey
	p.Pending = nil
	item.State = "open"
	item.record("recover", "")
	if err := p.save(); err != nil {
		p.Pending = pending
		p.Settled = oldSettled
		item.State = "approved"
		item.History = item.History[:len(item.History)-1]
		return err
	}
	if pending.Attempt != "" {
		_ = os.Remove(p.progressFile())
	}
	return nil
}
