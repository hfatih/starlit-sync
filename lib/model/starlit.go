// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package model

import (
	"context"
	"errors"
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
