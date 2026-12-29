// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/syncthing/syncthing/lib/fs"
)

const (
	manifestName = "starlit-release.v1.json"
	maxManifest  = 32 << 20
	maxRelease   = 16 << 30
)

type releaseFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	Hash string `json:"sha256"`
}

type manifest struct {
	Folder     string        `json:"folder"`
	Sender     string        `json:"sender"`
	Project    string        `json:"project"`
	Generation int           `json:"generation"`
	Release    string        `json:"release"`
	Files      []releaseFile `json:"files"`
}

var errManifest = errors.New("Invalid or incomplete release manifest")

func validHex(s string, n int) bool {
	_, err := hex.DecodeString(s)
	return err == nil && len(s) == n && s == strings.ToLower(s)
}

func (m manifest) validate(f folder, id, sender string) error {
	if m.Folder != id || m.Sender != sender || !validHex(m.Project, 32) || m.Generation < 1 ||
		(!validHex(m.Release, 40) && !validHex(m.Release, 64)) || len(m.Files) == 0 || len(m.Files) > maxEntries {
		return errManifest
	}
	seen := make(map[string]bool, len(m.Files))
	left := int64(maxRelease)
	for _, file := range m.Files {
		key := fs.UnicodeLowercaseNormalized(file.Path)
		if seen[key] || key == manifestName || !f.allowed(file.Path) || strings.Contains(key, conflictMarker) || !validHex(file.Hash, 64) ||
			file.Size < 0 || file.Size > maxBatch || file.Size > left {
			return errManifest
		}
		seen[key] = true
		left -= file.Size
	}
	return nil
}

// The manifest is sent only on explicit request. Derive the complete set
// from the published Git tree, never from unreviewed files in the inbox.
func (s *Service) seal(ctx context.Context, p *project, item *Review) (int, error) {
	if s.ReadIndex == nil || s.Rehash == nil || s.Ready == nil || len(item.Recipients) < 2 ||
		!slices.Equal(item.Recipients, recipients(p.to)) {
		return 0, errors.New("Release devices changed. Check the original recipients.")
	}
	if err := s.Ready(p.to.ID); err != nil {
		return 0, err
	}
	if err := p.verifyHead(ctx); err != nil {
		return 0, err
	}
	f, err := openFolder(p.to, p.target)
	if err != nil {
		return 0, err
	}
	defer f.root.Close()
	if !f.permitted(manifestName) {
		return 0, errManifest
	}
	a := archive{repository: p.repo}
	tree, err := a.tree(ctx, p.Head)
	if err != nil {
		return 0, err
	}
	paths, missing, skipped, err := a.files(ctx, f, tree)
	if err != nil {
		return 0, err
	}
	if len(tree) == 0 || len(paths) != len(tree) || len(missing) != 0 || skipped != 0 {
		return 0, errors.New("The staging folder must contain exactly the published Git tree.")
	}
	m := manifest{Folder: p.to.ID, Sender: s.LocalID.String(), Project: filepath.Base(filepath.Dir(p.file)), Release: p.Head}
	for _, r := range p.Items {
		if r.State == "published" {
			m.Generation++
		}
	}
	slices.Sort(paths)
	var buf []byte
	left := int64(maxRelease)
	for _, name := range paths {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		data, _, n, err := f.readInto(name, min(left, maxBatch), buf, true)
		if err != nil || data == nil || !sameBlob(data, tree[name]) {
			return 0, stale(name)
		}
		buf = data
		left -= n
		m.Files = append(m.Files, releaseFile{name, n, sum(data)})
	}
	if err := m.validate(f, p.to.ID, s.LocalID.String()); err != nil {
		return 0, err
	}
	raw, err := json.Marshal(m)
	if err != nil || len(raw) > maxManifest {
		return 0, errManifest
	}
	guard := new(releaseGuard)
	cfg := p.cfg.Subscribe(guard)
	defer p.cfg.Unsubscribe(guard)
	current, _, ok := cfg.Folder(p.to.ID)
	if !ok || current.Paused || !sameFolder(current, p.to) || sharePath(current) != p.target {
		return 0, errors.New("Release folder configuration changed")
	}
	if err := checkReleaseLayout(p.cfg.Folders(), filepath.Dir(filepath.Dir(p.file)), p.to.ID, p.target); err != nil {
		return 0, err
	}
	old, before, _, err := f.read(manifestName, maxManifest, true)
	if err != nil {
		return 0, err
	}
	digest := sum(raw)
	if before != digest {
		if old != nil {
			var prev manifest
			if json.Unmarshal(old, &prev) != nil || prev.Project != m.Project || prev.Folder != m.Folder ||
				prev.Sender != m.Sender || prev.Generation >= m.Generation {
				return 0, errManifest
			}
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if err := f.replace(manifestName, before, digest, raw, 0600); err != nil {
			return 0, err
		}
	}
	if err := s.Rehash(p.to.ID, []string{manifestName}); err != nil {
		return 0, fmt.Errorf("Release manifest saved. Rescan the staging folder: %w", err)
	}
	return len(paths), nil
}
