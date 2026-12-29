// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/syncthing/syncthing/lib/config"
	"github.com/syncthing/syncthing/lib/protocol"
)

// ReleaseSync exposes only the index and targeted repair operations.
type ReleaseSync interface {
	RehashLocalChanges(string, []string) error
	ReleaseIndex(context.Context, string, protocol.DeviceID, []string) ([]protocol.FileInfo, string, error)
	RepairMissingRelease(context.Context, config.FolderConfiguration, protocol.DeviceID, []string) error
}

type ReceiverRequest struct {
	Action  string `json:"action"`
	Folder  string `json:"folder"`
	Confirm string `json:"confirm"`
	Sender  string `json:"sender"`
}

type ReceiverStatus struct {
	Enabled bool     `json:"enabled"`
	Folder  string   `json:"folder"`
	Sender  string   `json:"sender"`
	Root    string   `json:"root"`
	Active  string   `json:"active,omitempty"`
	Phase   string   `json:"phase"`
	Problem string   `json:"problem,omitempty"`
	Missing []string `json:"missing,omitempty"`
}

type binding struct {
	Folder, Path, Sender string
}

// Receiver owns one explicit, pinned receive-only inbox per profile.
// Neither the game process nor any command supplied by a peer is run here.
type Receiver struct {
	h      *History
	local  protocol.DeviceID
	engine ReleaseSync
	mu     sync.Mutex
	status ReceiverStatus
	epoch  uint64
	wake   chan struct{}
	cancel context.CancelFunc
}

func NewReceiver(h *History, local protocol.DeviceID, engine ReleaseSync) *Receiver {
	return &Receiver{h: h, local: local, engine: engine, wake: make(chan struct{}, 1)}
}

func (r *Receiver) String() string  { return "Starlit release receiver" }
func (r *Receiver) setting() string { return filepath.Join(r.h.data, "starlit-receiver.json") }

func readRecord(name string, limit int64, dst any) error {
	fi, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() || fi.Size() > limit {
		return errManifest
	}
	fd, err := os.Open(name)
	if err != nil {
		return err
	}
	defer fd.Close()
	raw, err := io.ReadAll(io.LimitReader(fd, limit+1))
	if err != nil || int64(len(raw)) != fi.Size() || json.Unmarshal(raw, dst) != nil {
		return errManifest
	}
	return nil
}

func (r *Receiver) resolve(id string) (config.FolderConfiguration, binding, string, error) {
	f, ok := r.h.cfg.Folder(id)
	if !ok || f.Type != config.FolderTypeReceiveOnly || f.FilesystemType != config.FilesystemTypeBasic ||
		len(f.Devices) != 2 || !f.SharedWith(r.local) || f.IgnoreDelete {
		return f, binding{}, "", errors.New("Use a dedicated receive-only inbox with one trusted sender and deletions enabled.")
	}
	path, err := realPath(f.Filesystem().URI())
	if err != nil {
		return f, binding{}, "", err
	}
	data, err := realPath(r.h.data)
	if err != nil {
		return f, binding{}, "", err
	}
	if err := checkReleaseLayout(r.h.cfg.Folders(), data, id, path); err != nil {
		return f, binding{}, "", err
	}
	b := binding{Folder: id, Path: path}
	for _, peer := range f.DeviceIDs() {
		if peer != r.local {
			b.Sender = peer.String()
		}
	}
	if b.Sender == "" {
		return f, binding{}, "", errManifest
	}
	root := filepath.Join(data, "starlit-live", sum([]byte(id + "\x00" + path + "\x00" + b.Sender))[:32])
	for _, d := range []string{filepath.Dir(root), root} {
		if info, e := os.Lstat(d); !errors.Is(e, os.ErrNotExist) && (e != nil || !info.IsDir()) {
			return f, binding{}, "", errManifest
		}
	}
	return f, b, root, nil
}

func (r *Receiver) notify() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *Receiver) Run(ctx context.Context, q ReceiverRequest) (ReceiverStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var saved binding
	err := readRecord(r.setting(), 64<<10, &saved)
	enabled := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return ReceiverStatus{}, err
	}
	if q.Action == "disable" && enabled && saved.Folder == q.Folder && q.Confirm == q.Folder {
		if err := os.Remove(r.setting()); err != nil {
			return ReceiverStatus{}, err
		}
		r.epoch++
		if r.cancel != nil {
			r.cancel()
		}
		r.status = ReceiverStatus{Phase: "disabled", Folder: q.Folder, Sender: saved.Sender}
		return r.status, nil
	}
	if enabled && q.Action == "status" && saved.Folder == q.Folder && r.status.Enabled {
		return r.status, nil
	}
	_, b, root, err := r.resolve(q.Folder)
	if err != nil {
		return ReceiverStatus{}, err
	}
	if enabled && saved != b {
		return ReceiverStatus{}, errors.New("Check the configured release inbox and sender first.")
	}
	if !enabled {
		r.status = ReceiverStatus{Folder: q.Folder, Sender: b.Sender, Root: root, Phase: "disabled"}
	} else if !r.status.Enabled {
		r.status = ReceiverStatus{Enabled: true, Folder: q.Folder, Sender: b.Sender, Root: root, Phase: "waiting"}
	}
	switch q.Action {
	case "status":
	case "enable":
		if enabled || q.Confirm != q.Folder || q.Sender != b.Sender || ctx.Err() != nil {
			return ReceiverStatus{}, errors.New("Confirm the release inbox and sender")
		}
		raw, err := json.Marshal(b)
		if err != nil {
			return ReceiverStatus{}, err
		}
		if err := saveReviewFile(r.setting(), raw); err != nil {
			return ReceiverStatus{}, err
		}
		r.epoch++
		r.status.Enabled = true
		r.status.Phase = "waiting"
		r.notify()
	case "retry":
		if enabled {
			r.notify()
		}
	default:
		return ReceiverStatus{}, errors.New("Unknown review action")
	}
	return r.status, nil
}

func (r *Receiver) Serve(ctx context.Context) error {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-r.wake:
		case <-timer.C:
		}
		r.mu.Lock()
		var b binding
		err := readRecord(r.setting(), 64<<10, &b)
		epoch := r.epoch
		if errors.Is(err, os.ErrNotExist) {
			r.mu.Unlock()
			timer.Stop()
			continue
		}
		attempt, cancel := context.WithCancel(ctx)
		r.cancel = cancel
		if err == nil {
			r.status.Enabled, r.status.Folder, r.status.Sender = true, b.Folder, b.Sender
			r.status.Phase = "checking"
		}
		r.mu.Unlock()
		if err == nil {
			status := ReceiverStatus{Enabled: true, Folder: b.Folder, Sender: b.Sender, Phase: "waiting"}
			if err := r.reconcile(attempt, b, epoch, &status); err != nil {
				status.Problem = err.Error()
			}
			r.mu.Lock()
			if r.epoch == epoch {
				r.status = status
			}
			r.mu.Unlock()
		}
		cancel()
		timer.Reset(15 * time.Second)
	}
}

func (r *Receiver) confirmed(ctx context.Context, b binding, peer protocol.DeviceID, raw []byte) error {
	paths := []string{manifestName}
	local, state, err := r.engine.ReleaseIndex(ctx, b.Folder, protocol.LocalDeviceID, paths)
	if err != nil || state != "" || len(local) != 1 || !matchesIndex(local[0], raw) {
		return errors.New("Waiting for the local manifest index")
	}
	remote, state, err := r.engine.ReleaseIndex(ctx, b.Folder, peer, paths)
	if err != nil || state != "" || len(remote) != 1 || !indexesMatch(local[0], remote[0]) {
		return errors.New("Waiting for the release sender")
	}
	return nil
}

type activeRelease struct {
	Project    string `json:"project"`
	Generation int    `json:"generation"`
	Release    string `json:"release"`
	Directory  string `json:"directory"`
	Digest     string `json:"digest"`
}

func (r *Receiver) reconcile(ctx context.Context, b binding, epoch uint64, status *ReceiverStatus) error {
	cfg, actual, root, err := r.resolve(b.Folder)
	if err != nil {
		return err
	}
	if b != actual || cfg.Paused {
		return errors.New("Check the configured release inbox and sender first.")
	}
	status.Root = root
	current := filepath.Join(root, "current.json")
	var old activeRelease
	if err := readRecord(current, 4096, &old); err == nil {
		if !validHex(old.Digest, 64) || old.Generation < 1 || !validHex(old.Project, 32) ||
			old.Directory != "v-"+old.Digest || (!validHex(old.Release, 40) && !validHex(old.Release, 64)) {
			return errManifest
		}
		status.Active = old.Release
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	f, err := openFolder(cfg, b.Path)
	if err != nil {
		return err
	}
	defer f.root.Close()
	if !f.permitted(manifestName) {
		return errManifest
	}
	peer, err := protocol.DeviceIDFromString(b.Sender)
	if err != nil {
		return err
	}
	raw, digest, _, err := f.read(manifestName, maxManifest, true)
	if err != nil {
		return err
	}
	if raw == nil {
		status.Missing = []string{manifestName}
		return r.engine.RepairMissingRelease(ctx, cfg, peer, status.Missing)
	}
	if digest == old.Digest {
		dir := filepath.Join(root, old.Directory)
		for _, path := range []string{dir, filepath.Join(dir, "files")} {
			if info, err := os.Lstat(path); err != nil || !info.IsDir() {
				return errManifest
			}
		}
		if fi, err := os.Lstat(filepath.Join(dir, "manifest.json")); err != nil || !fi.Mode().IsRegular() || fi.Size() != int64(len(raw)) {
			return errManifest
		}
		status.Phase = "active"
		return nil
	}
	var m manifest
	if json.Unmarshal(raw, &m) != nil || m.validate(f, b.Folder, b.Sender) != nil ||
		(old.Generation > 0 && (old.Project != m.Project || old.Generation >= m.Generation)) {
		return errManifest
	}
	if err := r.confirmed(ctx, b, peer, raw); err != nil {
		return err
	}
	var wrongSize []string
	for _, file := range m.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		fi, err := f.stat(file.Path)
		if err != nil {
			return err
		}
		if fi == nil {
			status.Missing = append(status.Missing, file.Path)
			if len(status.Missing) == maxFiles {
				break
			}
		} else if fi.Size() != file.Size && len(wrongSize) < maxFiles {
			wrongSize = append(wrongSize, file.Path)
		}
	}
	if len(status.Missing) > 0 {
		return r.engine.RepairMissingRelease(ctx, cfg, peer, status.Missing)
	}
	if len(wrongSize) > 0 {
		if err := r.engine.RehashLocalChanges(b.Folder, wrongSize); err != nil {
			return err
		}
		return fmt.Errorf("Waiting for the published file: %s", wrongSize[0])
	}
	// Keep the private staging tree outside all shares throughout the copy.
	guard := new(releaseGuard)
	r.h.cfg.Subscribe(guard)
	defer r.h.cfg.Unsubscribe(guard)
	latest, check, dest, err := r.resolve(b.Folder)
	if err != nil || latest.Paused || check != b || dest != root || !sameFolder(latest, cfg) {
		return errManifest
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	dir, err := stageVersion(ctx, root, f, m, raw)
	if err != nil {
		var mismatch pendingFile
		if errors.As(err, &mismatch) {
			if e := r.engine.RehashLocalChanges(b.Folder, []string{string(mismatch)}); e != nil {
				return e
			}
		}
		return err
	}
	// A newer seal or a disable request must win over this attempt.
	_, check, dest, err = r.resolve(b.Folder)
	if err != nil || check != b || dest != root {
		return errManifest
	}
	if _, got, _, e := f.read(manifestName, maxManifest, false); e != nil || got != digest {
		return errManifest
	}
	if err := r.confirmed(ctx, b, peer, raw); err != nil {
		return err
	}
	next := activeRelease{m.Project, m.Generation, m.Release, dir, digest}
	payload, err := json.Marshal(next)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var saved binding
	if epoch != r.epoch || ctx.Err() != nil || readRecord(r.setting(), 64<<10, &saved) != nil || saved != b {
		return context.Canceled
	}
	if err := saveReviewFile(current, payload); err != nil {
		return fmt.Errorf("activating release: %w", err)
	}
	status.Active, status.Phase = m.Release, "active"
	return nil
}
