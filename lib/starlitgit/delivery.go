// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/syncthing/syncthing/lib/protocol"
)

// Delivery describes a point-in-time index comparison, not a remote disk
// read or a guarantee that the receiving application has loaded the files.
type Delivery struct {
	Checked time.Time        `json:"checked"`
	Devices []DeviceDelivery `json:"devices"`
}

// DeviceDelivery identifies unmatched paths only when the peer index is available.
type DeviceDelivery struct {
	ID      string   `json:"id"`
	State   string   `json:"state"`
	Matched int      `json:"matched"`
	Pending []string `json:"pending,omitempty"`
}

func (s *Service) delivery(ctx context.Context, p *project, item *Review) (*Delivery, error) {
	if s.ReadIndex == nil || p.to.Paused || len(item.Files) == 0 || len(item.Files) > maxFiles {
		return nil, errors.New("Release index is unavailable. Check the release folder.")
	}
	if !slices.Equal(item.Recipients, recipients(p.to)) {
		return nil, errors.New("Release devices changed. Check the original recipients.")
	}
	live, err := openFolder(p.to, p.target)
	if err != nil {
		return nil, err
	}
	defer live.root.Close()
	if err := live.checkConflicts(ctx, item.Files); err != nil {
		return nil, err
	}
	paths := item.paths()
	local, state, err := s.ReadIndex(ctx, p.to.ID, protocol.LocalDeviceID, paths)
	if err != nil {
		return nil, err
	}
	if state != "" || len(local) != len(paths) {
		return nil, errors.New("Wait for the folder to finish syncing")
	}
	// Bind the local index to the exact published bytes, including partial
	// line selections. Read each path once, regardless of recipient count.
	// A non-nil empty slice represents an existing empty file. A missing
	// path returns nil and requires a deletion record on both sides.
	buf := make([]byte, 0)
	remaining := int64(maxBatch)
	for i, c := range item.Files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, _, size, err := live.readInto(c.Path, remaining, buf, true)
		if err != nil {
			return nil, err
		}
		remaining -= size
		if len(data) > cap(buf) {
			buf = data
		}
		if size != c.Size || (c.After == "") != (data == nil) || (data != nil && sum(data) != c.After) {
			return nil, fmt.Errorf("Release folder changed since publication: %s", c.Path)
		}
		if !matchesIndex(local[i], data) {
			return nil, fmt.Errorf("Waiting for the local release index: %s", c.Path)
		}
	}
	result := &Delivery{Devices: make([]DeviceDelivery, 0, len(item.Recipients))}
	for _, id := range item.Recipients {
		device, err := protocol.DeviceIDFromString(id)
		if err != nil || device == protocol.LocalDeviceID || device == protocol.EmptyDeviceID {
			return nil, errors.New("Invalid release device")
		}
		if device == s.LocalID {
			continue
		}
		remote, state, err := s.ReadIndex(ctx, p.to.ID, device, paths)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		report := DeviceDelivery{ID: id, State: state}
		if err != nil || (state == "" && len(remote) != len(paths)) {
			report.State = "unknown"
		} else if state == "" {
			report.State = "matched"
			for i, path := range paths {
				if indexesMatch(local[i], remote[i]) {
					report.Matched++
				} else {
					report.State = "pending"
					report.Pending = append(report.Pending, path)
				}
			}
		}
		result.Devices = append(result.Devices, report)
	}
	current, ok := p.cfg.Folder(p.to.ID)
	if !ok || current.Paused || !sameFolder(current, p.to) {
		return nil, errors.New("Release folder configuration changed")
	}
	result.Checked = time.Now().UTC()
	return result, nil
}

func matchesIndex(file protocol.FileInfo, data []byte) bool {
	if file.Name == "" || file.Type != protocol.FileInfoTypeFile || file.IsInvalid() || len(file.Version.Counters) == 0 {
		return false
	}
	if data == nil {
		return file.IsDeleted()
	}
	if file.IsDeleted() || file.Size != int64(len(data)) || len(file.Blocks) == 0 {
		return false
	}
	for _, block := range file.Blocks {
		if block.Size < 0 || block.Size > len(data) {
			return false
		}
		hash := sha256.Sum256(data[:block.Size])
		if !bytes.Equal(hash[:], block.Hash) {
			return false
		}
		data = data[block.Size:]
	}
	return len(data) == 0
}

func indexesMatch(local, remote protocol.FileInfo) bool {
	if remote.Name != local.Name || remote.Type != local.Type || remote.IsInvalid() ||
		remote.IsDeleted() != local.IsDeleted() || !remote.Version.Equal(local.Version) {
		return false
	}
	// A missing entry isn't a deletion acknowledgement. Require a matching
	// tombstone or all bytes of the same version in the recipient index.
	return local.IsDeleted() || (remote.Size == local.Size && slices.EqualFunc(local.Blocks, remote.Blocks, func(a, b protocol.BlockInfo) bool {
		return a.Size == b.Size && bytes.Equal(a.Hash, b.Hash)
	}))
}
