// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/syncthing/syncthing/lib/config"
	"github.com/syncthing/syncthing/lib/events"
	"github.com/syncthing/syncthing/lib/osutil"
)

const enabledMarker = "enabled\n"

// History runs with the sync engine, independently of browser and review sessions.
type History struct {
	cfg        config.Wrapper
	events     events.Logger
	data, root string
	mu         sync.Mutex
	status     map[string]backupStatus
}

type backupStatus struct {
	Checked time.Time `json:"checked,omitzero"`
	Problem string    `json:"problem,omitempty"`
	Skipped int       `json:"skipped,omitempty"`
}

type archive struct {
	repository
	cfg               config.FolderConfiguration
	path, key, marker string
}

func NewHistory(data string, cfg config.Wrapper, logger events.Logger) *History {
	root := data
	if runtime.GOOS == "windows" {
		root = "K:\\FivemYedek"
	}
	return &History{cfg: cfg, events: logger, data: data, root: root, status: make(map[string]backupStatus)}
}

func (h *History) archive(id string) (*archive, error) {
	f, ok := h.cfg.Folder(id)
	if !ok || f.FilesystemType != config.FilesystemTypeBasic ||
		(f.Type != config.FolderTypeSendReceive && f.Type != config.FolderTypeReceiveOnly) {
		return nil, errors.New("Choose a two-way or receive-only test folder")
	}
	src, err := realPath(f.Filesystem().URI())
	if err != nil {
		return nil, err
	}
	key := sum([]byte(strings.Join([]string{h.data, id, src}, "\x00")))[:32]
	// This opt-in marker never contains file contents. Keep it independent of
	// the backup volume so a disconnected disk cannot silently disable backups.
	dir := filepath.Join(h.root, "StarlitSync", key)
	return &archive{repository: repository{dir: filepath.Join(dir, "history.git")}, cfg: f,
		path: src, key: key, marker: filepath.Join(h.data, "starlit-history-"+key+".enabled")}, nil
}

func (a *archive) enabled() (bool, error) {
	info, err := os.Lstat(a.marker)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() || info.Size() != int64(len(enabledMarker)) {
		return false, errors.New("Invalid backup setting")
	}
	raw, err := os.ReadFile(a.marker)
	if err != nil {
		return false, err
	}
	if string(raw) != enabledMarker {
		return false, errors.New("Invalid backup setting")
	}
	return true, nil
}

func (a *archive) enable() error {
	w, err := osutil.CreateAtomic(a.marker)
	if err != nil {
		return err
	}
	// AtomicWriter reports any write failure on Close.
	w.Write([]byte(enabledMarker))
	return w.Close()
}

func (h *History) prepare(a *archive) error {
	// Never fall back to a synchronized drive if the backup volume goes away.
	root, err := realPath(h.root)
	if err != nil || !strings.EqualFold(filepath.Clean(h.root), root) {
		return errors.New("Backup volume is unavailable")
	}
	home := filepath.Join(root, "StarlitSync")
	for _, p := range []string{home, filepath.Dir(a.dir), a.dir} {
		if info, e := os.Lstat(p); e == nil && !info.IsDir() || e != nil && !errors.Is(e, os.ErrNotExist) {
			return errors.New("Invalid Git storage directory")
		}
	}
	if err := h.checkLayout(a); err != nil {
		return err
	}
	a.binary, err = exec.LookPath("git")
	if err != nil {
		return errors.New("Git is required on this device. Install Git and restart Starlit Sync.")
	}
	return nil
}

// Also check the local marker before disabling backups with the disk offline.
func (h *History) checkLayout(a *archive) error {
	data, err := realPath(h.data)
	if err != nil {
		return err
	}
	marker := filepath.Join(data, filepath.Base(a.marker))
	home := filepath.Join(h.root, "StarlitSync")
	for id, f := range h.cfg.Folders() {
		if f.FilesystemType != config.FilesystemTypeBasic {
			continue
		}
		path := f.Filesystem().URI()
		if real, e := realPath(path); e == nil {
			path = real
		}
		if overlaps(path, home) || overlaps(path, marker) || id != a.cfg.ID && overlaps(path, a.path) {
			return errors.New("Keep the test folder, backups and other shares separate")
		}
	}
	return nil
}

// Coalesce Syncthing index updates. Reconcile on startup and periodically as
// well, since notifications can be missed during restarts or long imports.
func (h *History) Serve(ctx context.Context) error {
	sub := h.events.Subscribe(events.LocalIndexUpdated)
	defer sub.Unsubscribe()
	pulse := time.NewTicker(2 * time.Second)
	defer pulse.Stop()
	full := time.NewTicker(5 * time.Minute)
	defer full.Stop()
	// Drain events while Git is busy. Only one sweep owns a batch at a time.
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	batches := make(chan map[string]map[string]bool)
	go func() {
		defer close(done)
		h.sweep(ctx, nil)
		for batch := range batches {
			h.sweep(ctx, batch)
		}
	}()
	defer func() {
		cancel()
		close(batches)
		<-done
	}()
	pending := make(map[string]map[string]bool)
	fullPending := false
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ev, ok := <-sub.C():
			if !ok {
				return nil
			}
			d, _ := ev.Data.(map[string]any)
			id, _ := d["folder"].(string)
			if id == "" || fullPending || pending[id]["."] {
				continue
			}
			if pending[id] == nil {
				pending[id] = make(map[string]bool)
			}
			names, _ := d["filenames"].([]string)
			if len(names) == 0 {
				pending[id] = map[string]bool{".": true}
			}
			for _, n := range names {
				if len(pending[id]) >= maxEntries || n == "." || strings.EqualFold(n, ".stignore") {
					pending[id] = map[string]bool{".": true}
					break
				}
				pending[id][filepath.ToSlash(n)] = true
			}
			continue
		case <-pulse.C:
			// Dispatch changes collected since the previous pulse.
		case <-full.C:
			fullPending = true
			pending = nil
		}
		if !fullPending && len(pending) == 0 {
			continue
		}
		select {
		case batches <- pending:
			pending = make(map[string]map[string]bool)
			fullPending = false
		default:
			// Retry on the next pulse with all intervening changes.
		}
	}
}

func (h *History) sweep(ctx context.Context, pending map[string]map[string]bool) {
	ids := maps.Keys(pending)
	if pending == nil {
		ids = maps.Keys(h.cfg.Folders())
	}
	for id := range ids {
		if ctx.Err() != nil {
			return
		}
		h.mu.Lock()
		a, err := h.archive(id)
		if err == nil && !a.cfg.Paused {
			enabled, e := a.enabled()
			if e != nil {
				slog.Warn("Cannot read Git backup setting", "folder", id, "error", e)
			}
			if enabled {
				paths := pending[id]
				if paths["."] || paths[".stignore"] || h.status[a.key].Problem != "" {
					paths = nil
				}
				if e = h.prepare(a); e == nil {
					e = h.capture(ctx, a, paths, "Automatic backup")
				}
				if e != nil && ctx.Err() == nil {
					h.status[a.key] = backupStatus{Problem: e.Error()}
					slog.Warn("Automatic Git backup failed", "folder", id, "error", e)
				}
			}
		}
		h.mu.Unlock()
	}
}

func (h *History) capture(ctx context.Context, a *archive, paths map[string]bool, title string) error {
	if a.cfg.Paused {
		return errors.New("Resume the test folder first")
	}
	f, err := openFolder(a.cfg, a.path)
	if err != nil {
		return err
	}
	defer f.root.Close()
	skipped, err := h.checkpoint(ctx, a, f, paths, title, h.status[a.key].Skipped)
	if err != nil {
		return err
	}
	h.status[a.key] = backupStatus{Checked: time.Now().UTC(), Skipped: skipped}
	return nil
}

func (h *History) verifyCapture(a *archive, initial folder) error {
	cfg, ok := h.cfg.Folder(a.cfg.ID)
	if !ok || cfg.Paused || !sameFolder(cfg, a.cfg) {
		return errors.New("Test folder configuration changed")
	}
	if err := h.checkLayout(a); err != nil {
		return err
	}
	current, err := openFolder(cfg, a.path)
	if err != nil {
		return err
	}
	defer current.root.Close()
	before, err := initial.root.Stat(".")
	if err != nil {
		return err
	}
	after, err := current.root.Stat(".")
	if err != nil || !os.SameFile(before, after) {
		return errors.New("Folder path changed")
	}
	if initial.matcher.Hash() != current.matcher.Hash() {
		return errors.New("Ignore patterns changed during backup. Back up again.")
	}
	return nil
}
