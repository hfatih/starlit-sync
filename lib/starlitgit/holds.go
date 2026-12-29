// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/syncthing/syncthing/lib/config"
)

// Keep Syncthing's ordinary resume and bulk configuration paths from sending
// an interrupted batch. The board is the only durable source of truth.
type releaseHolds struct {
	mu    sync.RWMutex
	pairs map[string]heldPair
}

type heldPair struct{ test, live, target string }

// A second share of a parent or child directory would otherwise transmit
// partial contents even while the original send-only ID remains paused.
func (p heldPair) protects(f config.FolderConfiguration) bool {
	return f.ID == p.live || (p.target != "" && f.FilesystemType == config.FilesystemTypeBasic && overlaps(sharePath(f), p.target))
}

func (r *releaseHolds) held(key string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, held := r.pairs[key]
	return held
}

// An offline test volume cannot resolve its canonical path. Require one
// unambiguous hold and let project verify the original paths against its key.
func (r *releaseHolds) recoveryKey(test, live, target string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var found string
	for key, pair := range r.pairs {
		if pair == (heldPair{test, live, target}) {
			if found != "" {
				return ""
			}
			found = key
		}
	}
	return found
}

func (r *releaseHolds) String() string                                     { return "local Git recovery" }
func (r *releaseHolds) CommitConfiguration(_, _ config.Configuration) bool { return true }

func (r *releaseHolds) set(key string, pair heldPair) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if pair.live == "" {
		delete(r.pairs, key)
		return
	}
	if r.pairs == nil {
		r.pairs = make(map[string]heldPair)
	}
	r.pairs[key] = pair
}

func (r *releaseHolds) VerifyConfiguration(from, to config.Configuration) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, pair := range r.pairs {
		for _, next := range to.Folders {
			if !next.Paused && pair.protects(next) {
				return errors.New("Recover the interrupted release first")
			}
		}
		for _, id := range []string{pair.test, pair.live} {
			old, _, existed := from.Folder(id)
			next, _, ok := to.Folder(id)
			if existed && (!ok || old.Path != next.Path || old.Type != next.Type || old.FilesystemType != next.FilesystemType || old.MarkerName != next.MarkerName) {
				return errors.New("Recover the interrupted release first")
			}
		}
	}
	return nil
}

func reviewKey(test, source, live, target string) string {
	return sum([]byte(strings.Join([]string{test, source, live, target}, "\x00")))[:32]
}

// Older journals used only the directory key. Resolve them once at startup.
func legacyPair(key string, folders map[string]config.FolderConfiguration) heldPair {
	paths := make(map[string]string)
	for id, f := range folders {
		if f.FilesystemType == config.FilesystemTypeBasic {
			root := f.Filesystem().URI()
			if path, err := realPath(root); err == nil {
				paths[id] = path
			} else if path, err := filepath.Abs(root); err == nil {
				// An offline plain volume can still identify the pair by its
				// exact directory key. This fallback only adds a pause.
				paths[id] = path
			}
		}
	}
	for live, target := range paths {
		if folders[live].Type != config.FolderTypeSendOnly {
			continue
		}
		for test, source := range paths {
			if reviewKey(test, source, live, target) == key {
				return heldPair{test, live, target}
			}
		}
	}
	return heldPair{}
}

// ProtectReleases must run before the model starts any folders. Never
// automatically recover files or resume a folder on application startup.
func (h *History) ProtectReleases() error {
	home := filepath.Join(h.data, "starlit-reviews")
	if info, err := os.Lstat(home); err == nil && !info.IsDir() {
		return errors.New("Invalid Git storage directory")
	}
	dirs, err := os.ReadDir(home)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	targets := make(map[string]bool)
	for _, d := range dirs {
		key := d.Name()
		if !d.IsDir() || len(key) != 32 {
			continue
		}
		if _, err := hex.DecodeString(key); err != nil {
			continue
		}
		name := filepath.Join(home, key, "reviews.json")
		info, err := os.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			if _, e := os.Lstat(filepath.Join(home, key, progressName)); errors.Is(e, os.ErrNotExist) {
				continue
			}
		}
		var board struct {
			Settled string     `json:"settled"`
			Pending *Journal   `json:"pending"`
			Items   []struct{} `json:"items"`
		}
		var raw []byte
		if err == nil && info.Mode().IsRegular() {
			raw, err = os.ReadFile(name)
		}
		// An unreadable board could contain an active journal. If its key
		// identifies a configured pair, keep that destination paused.
		var pair heldPair
		if err != nil || json.Unmarshal(raw, &board) != nil || board.Items == nil {
			slog.Warn("Unreadable local review board. Check paused releases.", "board", key)
		} else if board.Pending == nil {
			if !unresolvedCursor(filepath.Join(home, key, progressName), board.Settled) {
				continue
			}
			slog.Warn("Unresolved release progress. Check paused releases.", "board", key)
		} else {
			pair = heldPair{board.Pending.Test, board.Pending.Live, board.Pending.Target}
		}
		if pair.live == "" {
			pair = legacyPair(key, h.cfg.Folders())
		}
		if pair.live == "" {
			slog.Warn("Cannot identify interrupted release. Keep the folder paused.", "board", key)
			continue
		}
		if !filepath.IsAbs(pair.target) {
			pair.target = ""
			if live, ok := h.cfg.Folder(pair.live); ok {
				pair.target = sharePath(live)
			}
		}
		h.holds.set(key, pair)
		targets[pair.live] = true
		for id, f := range h.cfg.Folders() {
			if pair.protects(f) {
				targets[id] = true
			}
		}
	}
	h.cfg.Subscribe(&h.holds)
	if len(targets) == 0 {
		return nil
	}
	changed := false
	waiter, err := h.cfg.Modify(func(cfg *config.Configuration) {
		for i, f := range cfg.Folders {
			if targets[f.ID] && !f.Paused {
				cfg.Folders[i].Paused = true
				changed = true
			}
		}
	})
	if err != nil {
		return err
	}
	waiter.Wait()
	if !changed {
		return nil
	}
	return h.cfg.Save()
}
