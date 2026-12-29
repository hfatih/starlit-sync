// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type HistoryRequest struct {
	Action  string   `json:"action"`
	Test    string   `json:"test"`
	Commit  string   `json:"commit"`
	Path    string   `json:"path"`
	Before  string   `json:"before"`
	Lines   []string `json:"lines"`
	Whole   bool     `json:"whole"`
	Confirm string   `json:"confirm"`
	Offset  int      `json:"offset"`
}

type revision struct {
	Commit string    `json:"commit"`
	At     time.Time `json:"at"`
	Title  string    `json:"title"`
}

type HistoryReply struct {
	backupStatus
	Enabled    bool       `json:"enabled"`
	Location   string     `json:"location"`
	Revisions  []revision `json:"revisions,omitempty"`
	More       bool       `json:"more,omitempty"`
	Paths      []string   `json:"paths,omitempty"`
	File       *Change    `json:"file,omitempty"`
	Diff       string     `json:"diff,omitempty"`
	Edits      []Edit     `json:"edits,omitempty"`
	SafetyCopy string     `json:"safetyCopy,omitempty"`
}

func (h *History) Run(ctx context.Context, q HistoryRequest) (HistoryReply, error) {
	return h.RunWithSync(ctx, q, nil)
}

// RestoreWriter runs just the final write and verification on the sync
// worker. The boolean distinguishes a later scan error from a refused write.
type RestoreWriter func(func() error) (bool, error)

func (h *History) RunWithSync(ctx context.Context, q HistoryRequest, writer RestoreWriter) (HistoryReply, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var res HistoryReply
	if err := ctx.Err(); err != nil {
		return res, err
	}
	a, err := h.archive(q.Test)
	if err != nil {
		return res, err
	}
	res.Location = a.dir
	res.Enabled, err = a.enabled()
	if err != nil {
		return res, err
	}
	if q.Action == "disable" && res.Enabled {
		if err = h.checkLayout(a); err != nil {
			return res, err
		}
		if err = os.Remove(a.marker); err != nil {
			return res, err
		}
		res.Enabled = false
		delete(h.retries, a.cfg.ID)
		status := h.status[a.key]
		status.Problem = ""
		status.RetryAt = time.Time{}
		h.status[a.key] = status
	}
	res.backupStatus = h.status[a.key]
	if err = h.prepare(a); err != nil {
		if q.Action == "save" && res.Enabled {
			h.recordFailure(a, err)
		}
		if q.Action == "history" || q.Action == "disable" {
			res.Problem = err.Error()
			return res, nil
		}
		return res, err
	}
	if q.Action == "enable" && !res.Enabled {
		if err = a.init(ctx); err != nil {
			return res, err
		}
		if _, err = a.run(ctx, nil, "symbolic-ref", "HEAD", historyRef); err != nil {
			return res, err
		}
		if err = h.capture(ctx, a, nil, "Initial backup"); err != nil {
			return res, err
		}
		if err = a.enable(); err != nil {
			return res, err
		}
		res.Enabled = true
	} else if info, e := os.Lstat(filepath.Join(a.dir, "HEAD")); e != nil || !info.Mode().IsRegular() {
		if q.Action == "history" || q.Action == "disable" {
			if res.Enabled || !errors.Is(e, os.ErrNotExist) {
				res.Problem = "Backup archive is unavailable"
			}
			return res, nil
		}
		return res, errors.New("Backup archive is unavailable")
	}
	switch q.Action {
	case "save":
		if !res.Enabled {
			return res, errors.New("Enable automatic backups first")
		}
		if err = h.capture(ctx, a, nil, "Manual backup"); err != nil {
			if ctx.Err() == nil {
				h.recordFailure(a, err)
			}
			return res, err
		}
	case "history", "enable", "disable":
	case "browse", "preview", "restore":
		f, e := openFolder(a.cfg, a.path)
		if e != nil {
			return res, e
		}
		defer f.root.Close()
		if e = a.validate(ctx, q.Commit); e != nil {
			return res, e
		}
		if q.Action == "browse" {
			tree, e := a.tree(ctx, q.Commit)
			if e != nil {
				return res, e
			}
			for path := range tree {
				if f.allowed(path) {
					res.Paths = append(res.Paths, path)
				}
			}
			sort.Strings(res.Paths)
			return res, nil
		}
		if !f.allowed(q.Path) {
			return res, errors.New("Invalid or excluded selection")
		}
		return h.restore(ctx, a, f, q, writer)
	default:
		return res, errors.New("Invalid backup request")
	}
	res.backupStatus = h.status[a.key]
	err = a.list(ctx, q, &res)
	return res, err
}

func (a *archive) validate(ctx context.Context, rev string) error {
	if _, err := hex.DecodeString(rev); err != nil || (len(rev) != 40 && len(rev) != 64) {
		return errors.New("Unknown backup")
	}
	head, err := a.head(ctx)
	if err != nil || len(rev) != len(head) {
		return errors.New("Unknown backup")
	}
	_, err = a.run(ctx, nil, "merge-base", "--is-ancestor", rev, historyRef)
	if err != nil {
		return errors.New("Unknown backup")
	}
	return nil
}

func (a *archive) list(ctx context.Context, q HistoryRequest, res *HistoryReply) error {
	if q.Offset < 0 || q.Offset > 100000000 {
		return errors.New("Invalid backup request")
	}
	args := []string{"log", "--format=%H%x09%ct%x09%s", "--max-count=51", "--skip=" + strconv.Itoa(q.Offset), historyRef}
	if q.Path != "" {
		f, err := openFolder(a.cfg, a.path)
		if err != nil {
			return err
		}
		defer f.root.Close()
		if !f.allowed(q.Path) {
			return errors.New("Invalid or excluded selection")
		}
		args = append(args, "--no-renames", "--diff-filter=AM", "--", q.Path)
	}
	out, err := a.run(ctx, nil, args...)
	if err != nil {
		// Keep the stop control available even when Git cannot read the log.
		if q.Path == "" && (q.Action == "history" || q.Action == "disable") && ctx.Err() == nil {
			res.Problem = "Backup archive is unavailable"
			return nil
		}
		return err
	}
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		if len(res.Revisions) == 50 {
			res.More = true
			break
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			return errors.New("Invalid backup history")
		}
		sec, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return err
		}
		res.Revisions = append(res.Revisions, revision{parts[0], time.Unix(sec, 0).UTC(), parts[2]})
	}
	return nil
}

func (h *History) restore(ctx context.Context, a *archive, f folder, q HistoryRequest, writer RestoreWriter) (HistoryReply, error) {
	var res HistoryReply
	copyRequired := filepath.VolumeName(a.path) != "" && overlaps(a.path, "C:\\FivemRP")
	keep := q.Action == "preview" || !q.Whole || copyRequired
	old, before, n, err := f.read(q.Path, maxBatch, keep)
	if err != nil {
		return res, err
	}
	if q.Action == "restore" || q.Lines != nil {
		if before != q.Before {
			return res, stale(q.Path)
		}
		if q.Whole == (q.Lines != nil) {
			return res, errSelection
		}
	}
	saved, err := a.backupFile(ctx, q.Commit, q.Path)
	if err != nil {
		return res, err
	}
	data := contents{old, saved}
	if !q.Whole {
		edits, e := a.edits(ctx, data, q.Commit+":"+q.Path)
		if e != nil {
			return res, e
		}
		if q.Lines == nil {
			res.Edits = edits
		} else {
			data.after, e = applyLines(data, edits, q.Lines)
			if e != nil {
				return res, e
			}
		}
	}
	after := sum(data.after)
	res.File = &Change{Path: q.Path, Before: before, After: after, OldSize: n, Size: int64(len(data.after))}
	if q.Action == "preview" {
		res.Diff, err = a.diff(ctx, data)
		return res, err
	}
	if a.cfg.Paused || q.Confirm != a.cfg.ID || before == after {
		return res, errors.New("Confirm the test folder before restoring")
	}
	// Block concurrent folder remapping. Never route a restore to a release
	// folder, even if configuration changed after the preview.
	guard := new(releaseGuard)
	cfg := h.cfg.Subscribe(guard)
	defer h.cfg.Unsubscribe(guard)
	current, _, ok := cfg.Folder(q.Test)
	if !ok || current.Paused || !sameFolder(current, a.cfg) {
		return res, errors.New("Test folder configuration changed")
	}
	if err = h.prepare(a); err != nil {
		return res, err
	}
	mode := os.FileMode(0600)
	if info, e := f.stat(q.Path); e != nil {
		return res, e
	} else if info != nil {
		mode = info.Mode().Perm()
	}
	// A save made since the last automatic snapshot must itself be recoverable.
	if err = h.captureRestore(ctx, a, q.Path, "Before restore", before, n); err != nil {
		return res, err
	}
	if before != "" && copyRequired {
		res.SafetyCopy, err = h.verifiedCopy(q.Path, old, before)
		if err != nil {
			return res, err
		}
	}
	// Do not retain a stale folder handle or ignore matcher while the
	// worker is finishing a concurrent pull.
	initialRoot, err := f.root.Stat(".")
	if err != nil {
		return res, err
	}
	verified := false
	write := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		target, err := openFolder(current, a.path)
		if err != nil {
			return err
		}
		defer target.root.Close()
		if currentRoot, err := target.root.Stat("."); err != nil || !os.SameFile(initialRoot, currentRoot) {
			return errors.New("Folder path changed")
		}
		if err := target.checkConflicts(ctx, []Change{*res.File}); err != nil {
			return err
		}
		if err := target.replace(q.Path, before, after, data.after, mode); err != nil {
			return err
		}
		_, digest, _, readErr := target.read(q.Path, maxBatch, false)
		verified = readErr == nil && digest == after
		return nil
	}
	if writer != nil {
		written, e := writer(write)
		if !written {
			if e == nil {
				e = stale(q.Path)
			}
			return res, e
		}
		if e != nil {
			res.Problem = "Test file restored. Rescan the test folder to update sync."
		}
	} else if err := write(); err != nil {
		return res, err
	}
	if !verified {
		res.Problem = "The file was written but could not be verified. Check the test file and rescan before continuing."
		if enabled, _ := a.enabled(); enabled {
			h.recordFailure(a, stale(q.Path))
		}
		return res, nil
	}
	// The write has committed. A disconnected browser must not cancel the
	// checkpoint, and a concurrent editor's version must not pass as ours.
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
	defer cancel()
	if err = h.captureRestore(finish, a, q.Path, "Restored version", after, res.File.Size); err != nil {
		if res.Problem != "" {
			res.Problem = "Test file restored. Backup and sync scan failed."
		} else {
			res.Problem = "Test file restored. Saving the new backup failed."
		}
	}
	return res, nil
}

func (h *History) captureRestore(ctx context.Context, a *archive, path, title, digest string, size int64) error {
	err := h.capture(ctx, a, map[string]bool{path: true}, title)
	if err == nil && digest != "" {
		err = a.verifyBackup(ctx, path, digest, size)
	}
	if err != nil && !errors.Is(ctx.Err(), context.Canceled) {
		if enabled, _ := a.enabled(); enabled {
			h.recordFailure(a, err)
		}
	}
	return err
}

func (h *History) verifiedCopy(path string, data []byte, digest string) (string, error) {
	dir, err := os.MkdirTemp(h.root, time.Now().Format("2006-01-02_1504")+"_StarlitSync_Restore_")
	if err != nil {
		return "", err
	}
	name := filepath.Join(dir, filepath.Base(path))
	if err = os.WriteFile(name, data, 0600); err != nil {
		return "", err
	}
	check, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer check.Close()
	hash := sha256.New()
	n, err := io.Copy(hash, io.LimitReader(check, int64(len(data))+1))
	if err != nil || n != int64(len(data)) || hex.EncodeToString(hash.Sum(nil)) != digest {
		return "", fmt.Errorf("Backup verification failed: %s", name)
	}
	return name, nil
}
