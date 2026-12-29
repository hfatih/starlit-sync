// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package model

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/syncthing/syncthing/lib/config"
	"github.com/syncthing/syncthing/lib/fs"
	"github.com/syncthing/syncthing/lib/protocol"
)

// ApplyLocalChange serializes a restore and the following rehash with pulls,
// scans and receive-only reverts. No model lock is held across disk I/O.
func (m *model) ApplyLocalChange(ctx context.Context, id, path string, change func() error) (bool, error) {
	m.mut.RLock()
	err := m.checkFolderRunningRLocked(id)
	runner, ok := m.folderRunners.Get(id)
	m.mut.RUnlock()
	if err != nil {
		return false, err
	}
	if !ok {
		return false, ErrFolderMissing
	}
	return runner.applyLocalChange(ctx, path, change)
}

// RepairMissingRelease queues only absent files in a dedicated receive-only
// inbox. Never revert a whole share, replace a local edit or alter a sender.
func (m *model) RepairMissingRelease(ctx context.Context, folder config.FolderConfiguration, source protocol.DeviceID, paths []string) error {
	m.mut.RLock()
	runner, _ := m.folderRunners.Get(folder.ID)
	f, ok := runner.(*receiveOnlyFolder)
	online := m.remoteFolderStates[source][folder.ID] == remoteFolderValid
	m.mut.RUnlock()
	if !ok || !online || f.Type != config.FolderTypeReceiveOnly || f.Path != folder.Path || !f.SharedWith(source) {
		return errors.New("Waiting for the release sender")
	}
	// The change callback runs on the folder worker. A missing receive-only
	// file can have a local deletion flag that suppresses the normal pull.
	req := syncRequest{
		err: make(chan error, 1),
		change: func() error {
			if err := f.CheckPath(); err != nil {
				return err
			}
			defer f.SchedulePull()
			for _, name := range paths {
				if err := ctx.Err(); err != nil {
					return err
				}
				name = filepath.FromSlash(name)
				if _, err := f.mtimefs.Lstat(name); !fs.IsNotExist(err) || f.ignores.Match(name).IsIgnored() {
					continue
				}
				remote, found, err := m.sdb.GetDeviceFile(folder.ID, source, name)
				if err != nil {
					return err
				}
				if !found || remote.IsDeleted() || remote.IsInvalid() || remote.Type != protocol.FileInfoTypeFile {
					continue
				}
				local, found, err := m.sdb.GetDeviceFile(folder.ID, protocol.LocalDeviceID, name)
				if err != nil {
					return err
				}
				if !found {
					continue
				}
				if !local.IsDeleted() {
					f.ScheduleForceRescan(name)
					continue
				}
				if !local.IsReceiveOnlyChanged() || local.Type != protocol.FileInfoTypeFile {
					continue
				}
				local.LocalFlags &^= protocol.FlagLocalReceiveOnly
				local.Version = protocol.Vector{}
				if err := f.updateLocalsFromScanning([]protocol.FileInfo{local}); err != nil {
					return err
				}
			}
			return nil
		},
		fn: func(context.Context) error { return nil },
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-f.done:
		return context.Canceled
	case f.doInSyncChan <- req:
		return <-req.err
	}
}

func (f *folder) applyLocalChange(ctx context.Context, path string, change func() error) (bool, error) {
	select {
	case <-f.initialScanFinished:
	default:
		return false, errors.New("Wait for the folder to finish syncing")
	}
	written := false
	req := syncRequest{
		change: func() error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := change(); err != nil {
				return err
			}
			written = true
			return nil
		},
		fn: func(folderCtx context.Context) error {
			// Use the runner lifetime once committed. A normal scan may skip
			// same-size edits inside the filesystem's timestamp window.
			return f.forceRescan(folderCtx, []string{path})
		},
		err: make(chan error, 1),
	}
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case <-f.done:
		return false, context.Canceled
	case f.doInSyncChan <- req:
		// Never tell a caller it can retry while an accepted write is running.
		err := <-req.err
		return written, err
	}
}

// PrepareLocalRehash persists the existing file invalidations before the
// release journal is cleared. The initial scan can then detect same-size
// edits even if the process dies before the new runner picks up its queue.
func (m *model) PrepareLocalRehash(id string, paths []string) error {
	f, ok := m.cfg.Folder(id)
	if !ok || !f.Paused || f.Type != config.FolderTypeSendOnly {
		return errors.New("Release folder configuration changed")
	}
	return markForRescan(m.sdb, id, paths)
}

// RehashLocalChanges schedules the verified release paths on the new runner
// after the paused share has resumed, even when file watching is disabled.
func (m *model) RehashLocalChanges(id string, paths []string) error {
	m.mut.RLock()
	defer m.mut.RUnlock()
	runner, ok := m.folderRunners.Get(id)
	if !ok {
		return ErrFolderMissing
	}
	for _, path := range paths {
		runner.ScheduleForceRescan(path)
	}
	return nil
}

// ReleaseIndex reads the requested paths from one device's announced index.
// A cached index from a previous connection cannot confirm a new release.
func (m *model) ReleaseIndex(ctx context.Context, folder string, device protocol.DeviceID, paths []string) ([]protocol.FileInfo, string, error) {
	handler, status := m.releasePeer(folder, device)
	if status != "" {
		return nil, status, nil
	}
	seq, err := m.sdb.GetDeviceSequence(folder, device)
	if err != nil {
		return nil, "", err
	}
	if handler != nil && seq < handler.remoteMaxSequence {
		return nil, "indexing", nil
	}
	files := make([]protocol.FileInfo, len(paths))
	for i, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		file, ok, err := m.sdb.GetDeviceFile(folder, device, path)
		if err != nil {
			return nil, "", err
		}
		if ok {
			files[i] = file
		}
	}
	end, err := m.sdb.GetDeviceSequence(folder, device)
	if err != nil {
		return nil, "", err
	}
	current, status := m.releasePeer(folder, device)
	if status != "" {
		return nil, status, nil
	}
	if seq != end || handler != current {
		return nil, "indexing", nil
	}
	return files, "", nil
}

func (m *model) releasePeer(folder string, device protocol.DeviceID) (*indexHandler, string) {
	m.mut.RLock()
	defer m.mut.RUnlock()
	if m.checkFolderRunningRLocked(folder) != nil {
		return nil, "paused"
	}
	if device == protocol.LocalDeviceID {
		return nil, ""
	}
	if len(m.deviceConnIDs[device]) == 0 {
		return nil, "offline"
	}
	if state := m.remoteFolderStates[device][folder]; state != remoteFolderValid {
		return nil, state.String()
	}
	registry, ok := m.indexHandlers.Get(device)
	if !ok || m.connections[registry.conn.ConnectionID()] == nil {
		return nil, "indexing"
	}
	// The registry owns its service map. Never wait on an incoming index
	// transaction with the model lock held.
	if !registry.mut.TryLock() {
		return nil, "indexing"
	}
	defer registry.mut.Unlock()
	handler, ok := registry.indexHandlers.Get(folder)
	if !ok || handler.paused {
		return nil, "indexing"
	}
	return handler, ""
}
