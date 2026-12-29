// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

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

func (c Change) matchesSource(f folder) bool {
	expected := c.After
	if len(c.Lines) > 0 {
		expected = c.Source
	}
	_, actual, _, err := f.read(c.Path, maxBatch, false)
	return err == nil && actual == expected
}

func (p *project) check(item *Review, v pair) ([]os.FileMode, error) {
	modes := make([]os.FileMode, len(item.Files))
	for i, c := range item.Files {
		if !v.allowed(c.Path) || (item.Undo == 0 && !c.matchesSource(v.test)) {
			return nil, stale(c.Path)
		}
		_, digest, _, err := v.live.read(c.Path, maxBatch, false)
		if err != nil || digest != c.Before {
			return nil, stale(c.Path)
		}
		info, err := v.live.stat(c.Path)
		if err != nil {
			return nil, err
		}
		modes[i] = 0644
		if info != nil {
			modes[i] = info.Mode().Perm()
		}
	}
	return modes, nil
}

func (p *project) releaseHead(ctx context.Context) (string, error) {
	current, err := p.repo.run(ctx, nil, "for-each-ref", "--format=%(objectname)", "refs/heads/live")
	return strings.TrimSpace(string(current)), err
}

func (p *project) publish(ctx context.Context, item *Review, ready func(string) error) (string, error) {
	v, err := p.open()
	if err != nil {
		return "", err
	}
	_, err = p.check(item, v)
	v.close()
	if err != nil {
		return "", err
	}
	data, err := p.blobs(ctx, item)
	if err != nil {
		return "", err
	}
	// Detect divergence before writing files, not only at the final CAS.
	head, err := p.releaseHead(ctx)
	if err != nil {
		return "", err
	}
	if head != p.Head {
		return "", errors.New("Release history and the review board do not match")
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
	next, err := p.repo.snapshot(ctx, item, data, p.Head, true)
	if err != nil {
		return "", err
	}
	if err = p.pause(true); err != nil {
		return "", err
	}
	// Never resume automatically if there is an unresolved partial write.
	if err = p.guarded(func() error { return p.apply(ctx, item, data, next) }); err != nil {
		if p.Pending != nil {
			if e := p.recover(context.WithoutCancel(ctx)); e != nil {
				return "", fmt.Errorf("Release interrupted. Keep the folder paused until recovery: %w", e)
			}
		} else if e := p.pause(false); e != nil {
			return "", e
		}
		return "", err
	}
	if err = p.pause(false); err != nil {
		return "Files saved. Check the release folder and resume sync manually.", nil
	}
	return "", nil
}

func (p *project) apply(ctx context.Context, item *Review, data []contents, next string) error {
	v, err := p.open()
	if err != nil {
		return err
	}
	defer v.close()
	modes, err := p.check(item, v)
	if err != nil {
		return err
	}
	p.Pending = &Journal{Test: p.from.ID, Live: p.to.ID, ID: item.ID, Modes: modes, Next: next}
	if err = p.save(); err != nil {
		p.Pending = nil
		return err
	}
	for i, c := range item.Files {
		if err = ctx.Err(); err != nil {
			return err
		}
		if err = v.live.replace(c.Path, c.Before, c.After, data[i].after, modes[i]); err != nil {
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
	p.Head = next
	p.Pending = nil
	item.Release = next
	item.State = "published"
	item.record("publish", "")
	if err = p.save(); err != nil {
		p.Pending = pending
		p.Head = oldHead
		item.Release = ""
		item.State = "approved"
		item.History = item.History[:len(item.History)-1]
		return err
	}
	return nil
}

// Reopen to catch changes to the folder targets and ignore rules made while
// the batch was being written. Do not clear the journal on a mismatch.
func (p *project) verifyBatch(ctx context.Context, item *Review, publishing bool) error {
	v, err := p.open()
	if err != nil {
		return err
	}
	defer v.close()
	for _, c := range item.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !v.allowed(c.Path) || (publishing && item.Undo == 0 && !c.matchesSource(v.test)) {
			return stale(c.Path)
		}
		want := c.Before
		if publishing {
			want = c.After
		}
		if _, actual, _, err := v.live.read(c.Path, maxBatch, false); err != nil || actual != want {
			return stale(c.Path)
		}
	}
	return nil
}

// Restore only known before/after states. Never overwrite a third-party edit.
func (p *project) recover(ctx context.Context) error {
	if err := p.guarded(func() error { return p.restore(ctx) }); err != nil {
		return err
	}
	return p.pause(false)
}

func (p *project) restore(ctx context.Context) error {
	if (p.Pending.Test != "" && p.Pending.Test != p.from.ID) || (p.Pending.Live != "" && p.Pending.Live != p.to.ID) {
		return errors.New("Release folder configuration changed")
	}
	item := p.get(p.Pending.ID)
	if item == nil || item.State != "approved" || p.Pending.Next == "" || len(p.Pending.Modes) != len(item.Files) {
		return errors.New("Incomplete recovery journal")
	}
	if !slices.Equal(item.Recipients, recipients(p.to)) {
		return errors.New("Restore the original release devices before recovery")
	}
	// A crash may have advanced the branch before the board was saved.
	head, err := p.releaseHead(ctx)
	if err != nil {
		return err
	}
	if head != p.Head && head != p.Pending.Next {
		return errors.New("Release history changed. Keep the release folder paused.")
	}
	v, err := p.open()
	if err != nil {
		return err
	}
	defer v.close()
	data, err := p.blobs(ctx, item)
	if err != nil {
		return err
	}
	// Check the entire set before touching even the first file.
	var revert []int
	for i, c := range item.Files {
		if !v.allowed(c.Path) {
			return stale(c.Path)
		}
		_, actual, _, e := v.live.read(c.Path, maxBatch, false)
		if e != nil {
			return e
		}
		if actual == c.After {
			revert = append(revert, i)
		} else if actual != c.Before {
			return stale(c.Path)
		}
	}
	for _, i := range revert {
		if err := ctx.Err(); err != nil {
			return err
		}
		c := item.Files[i]
		if err = v.live.replace(c.Path, c.After, c.Before, data[i].before, p.Pending.Modes[i]); err != nil {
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
	p.Pending = nil
	item.State = "open"
	item.record("recover", "")
	return p.save()
}
