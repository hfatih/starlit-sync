// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

const progressName = "release-progress"

var errProgress = errors.New("Cannot verify release progress. Keep the release folder paused.")

func (p *project) progressFile() string {
	return filepath.Join(filepath.Dir(p.file), progressName)
}

// Bind the cursor to this attempt, its exact ordered changes and the Git
// lineage. Hash the large immutable part only once per operation.
func (p *project) bindProgress() error {
	j := *p.Pending
	item := p.get(j.ID)
	if item == nil || len(item.Files) == 0 || len(item.Files) > maxFiles || j.Source != p.source ||
		j.Test != p.from.ID || j.Live != p.to.ID || j.Target != p.target || len(j.Modes) != len(item.Files) {
		return errProgress
	}
	j.Completed, j.InFlight = nil, false
	raw, err := json.Marshal([]any{j, p.Head, item})
	if err != nil {
		return err
	}
	p.progressKey = sum(raw)
	return nil
}

// Even steps denote a known prefix, odd steps a single unresolved rename,
// link or deletion. Recovery walks the same cursor backwards. Replacing a
// small fixed-size record avoids rewriting the review board for each file.
func progressRecord(key string, step int) []byte {
	buf := binary.BigEndian.AppendUint16([]byte(key), uint16(step))
	return append(buf, sum(buf)...)
}

func (p *project) markProgress(count int, inFlight bool) error {
	if p.Pending.Attempt == "" { // legacy journal
		return nil
	}
	step := 2 * count
	if inFlight {
		step++
	}
	if err := saveReviewFile(p.progressFile(), progressRecord(p.progressKey, step)); err != nil {
		return errProgress
	}
	p.Pending.Completed, p.Pending.InFlight = &count, inFlight
	return nil
}

func readCursor(name string) (string, int, error) {
	const size = 64 + 2 + 64 // attempt key, uint16 step and hex SHA-256
	info, err := os.Lstat(name)
	if err != nil {
		return "", 0, err
	}
	if !info.Mode().IsRegular() || info.Size() != size {
		return "", 0, errProgress
	}
	f, err := os.Open(name)
	if err != nil {
		return "", 0, errProgress
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, size+1))
	if err != nil || len(raw) != size {
		return "", 0, errProgress
	}
	key := string(raw[:64])
	step := int(binary.BigEndian.Uint16(raw[64:]))
	if !bytes.Equal(raw, progressRecord(key, step)) {
		return "", 0, errProgress
	}
	return key, step, nil
}

// A crash before the initial board save can leave a zero cursor. A crash
// after the final save can leave a cursor for the just-settled attempt.
// Any other orphan may indicate a stale or partially restored board.
func unresolvedCursor(name, settled string) bool {
	key, step, err := readCursor(name)
	if err != nil {
		return !errors.Is(err, os.ErrNotExist)
	}
	return step != 0 && key != settled
}

func (p *project) readProgress() error {
	if err := p.bindProgress(); err != nil {
		return err
	}
	key, step, err := readCursor(p.progressFile())
	if err != nil || key != p.progressKey || step > 2*len(p.get(p.Pending.ID).Files) {
		return errProgress
	}
	count := step / 2
	p.Pending.Completed, p.Pending.InFlight = &count, step%2 == 1
	return nil
}

func (p *project) uncertainPath() string {
	if !p.Pending.InFlight || p.Pending.Attempt == "" {
		return ""
	}
	return p.get(p.Pending.ID).Files[*p.Pending.Completed].Path
}
