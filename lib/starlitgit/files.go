// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	iofs "io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/syncthing/syncthing/lib/config"
	"github.com/syncthing/syncthing/lib/fs"
	"github.com/syncthing/syncthing/lib/ignore"
)

const maxBatch = 64 << 20
const maxFiles = 256
const maxEntries = 100000

type Change struct {
	Path    string `json:"path"`
	Before  string `json:"before"`
	After   string `json:"after"`
	OldSize int64  `json:"oldSize"`
	Size    int64  `json:"size"`
	// Source binds a partial review to the complete test file. After always
	// identifies the bytes that will actually be published.
	Lines  []string `json:"lines,omitempty"`
	Source string   `json:"source,omitempty"`
	Total  int      `json:"total,omitempty"`
}

type folder struct {
	root    *os.Root
	matcher *ignore.Matcher
	marker  string
	staging bool
}

type pair struct{ test, live folder }

func openFolder(cfg config.FolderConfiguration, path string) (folder, error) {
	if resolved, err := realPath(cfg.Filesystem().URI()); err != nil || resolved != path {
		return folder{}, errors.New("Folder path changed")
	}
	if err := cfg.CheckPath(); err != nil {
		return folder{}, err
	}
	m := ignore.New(cfg.Filesystem())
	if err := m.Load(".stignore"); err != nil && (!fs.IsNotExist(err) || ignore.IsParseError(err)) {
		return folder{}, err
	}
	root, err := os.OpenRoot(path)
	return folder{root: root, matcher: m, marker: fs.UnicodeLowercaseNormalized(cfg.MarkerName), staging: cfg.Type == config.FolderTypeSendOnly}, err
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func valid(path string) bool {
	if !iofs.ValidPath(path) || path == "." || !utf8.ValidString(path) || strings.ContainsAny(path, "\\:") || strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return false
	}
	if _, err := filepath.Localize(path); err != nil {
		return false
	}
	for _, part := range strings.Split(path, "/") {
		lower := fs.UnicodeLowercaseNormalized(part)
		if lower == ".git" || lower == ".gitmodules" || fs.IsInternal(part) || fs.IsTemporary(lower) || strings.TrimRight(part, " .") != part {
			return false
		}
	}
	return true
}

// A rule on either side excludes the item from both sides. Otherwise an
// ignored test file could look like a request to delete the live copy.
func (p pair) allowed(path string) bool {
	return p.test.allowed(path) && p.live.allowed(path)
}

func (f folder) allowed(path string) bool {
	if f.staging && strings.EqualFold(path, manifestName) {
		return false
	}
	return f.permitted(path)
}

func (f folder) permitted(path string) bool {
	if !valid(path) {
		return false
	}
	for name := filepath.FromSlash(path); name != "."; name = filepath.Dir(name) {
		n := fs.UnicodeLowercaseNormalized(name)
		if n == f.marker || f.matcher.Match(name).IsIgnored() {
			return false
		}
	}
	return true
}

func (f folder) stat(path string) (os.FileInfo, error) {
	if !valid(path) {
		return nil, errors.New("Invalid file path")
	}
	name := ""
	parts := strings.Split(path, "/")
	for i, part := range parts {
		name = filepath.Join(name, part)
		info, err := f.root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 || (i < len(parts)-1 && !info.IsDir()) || (i == len(parts)-1 && !info.Mode().IsRegular()) {
			return nil, fmt.Errorf("Only regular files are supported: %s", path)
		}
		if i == len(parts)-1 {
			return info, nil
		}
	}
	return nil, errors.New("Invalid path")
}

func (f folder) read(path string, limit int64, keep bool) ([]byte, string, int64, error) {
	data, digest, n, err := f.readInto(path, limit, nil, keep)
	if data != nil && err == nil {
		digest = sum(data)
	}
	return data, digest, n, err
}

// Reuse the caller's buffer for raw contents or streaming the digest. A
// missing file is nil, while an empty file has a non-nil zero-length slice.
func (f folder) readInto(path string, limit int64, buf []byte, keep bool) ([]byte, string, int64, error) {
	info, err := f.stat(path)
	if err != nil || info == nil {
		return nil, "", 0, err
	}
	if info.Size() > limit {
		return nil, "", 0, errors.New("Size limit exceeded. Select fewer files or narrow the subfolder.")
	}
	file, err := f.root.Open(filepath.FromSlash(path))
	if err != nil {
		return nil, "", 0, err
	}
	defer file.Close()
	var data []byte
	var digest string
	if keep {
		if buf == nil || int64(cap(buf)) < info.Size() {
			buf = make([]byte, info.Size())
		}
		data = buf[:info.Size()]
		_, err = io.ReadFull(file, data)
	} else {
		h := sha256.New()
		var n int64
		n, err = io.CopyBuffer(h, io.LimitReader(file, info.Size()+1), buf)
		if err == nil && n != info.Size() {
			return nil, "", 0, stale(path)
		}
		digest = hex.EncodeToString(h.Sum(nil))
	}
	if err != nil {
		return nil, "", 0, err
	}
	end, err := file.Stat()
	if err != nil || !os.SameFile(end, info) || end.Size() != info.Size() || !end.ModTime().Equal(info.ModTime()) {
		return nil, "", 0, stale(path)
	}
	// An editor can replace the path while the original handle stays valid.
	current, err := f.root.Lstat(filepath.FromSlash(path))
	if err != nil || !current.Mode().IsRegular() || !os.SameFile(end, current) || current.Size() != info.Size() || !current.ModTime().Equal(info.ModTime()) {
		return nil, "", 0, stale(path)
	}
	return data, digest, info.Size(), nil
}

var errFileChanged = errors.New("File changed. Compare again")

func stale(path string) error { return fmt.Errorf("%w: %s", errFileChanged, path) }

func (p pair) compare(ctx context.Context, prefix string) ([]Change, error) {
	if prefix == "" {
		prefix = "."
	} else if !p.allowed(prefix) {
		return nil, errors.New("Invalid or excluded subfolder")
	}
	names := make(map[string]string)
	count := 0
	for _, f := range []folder{p.test, p.live} {
		if prefix != "." {
			// WalkDir follows symlinks in intermediate components of its
			// initial path. Check each directory before starting the walk.
			dir := ""
			for _, part := range strings.Split(prefix, "/") {
				dir = filepath.Join(dir, part)
				info, err := f.root.Lstat(dir)
				if errors.Is(err, os.ErrNotExist) {
					break
				}
				if err != nil {
					return nil, err
				}
				if !info.IsDir() {
					return nil, errors.New("Invalid or excluded subfolder")
				}
			}
		}
		err := iofs.WalkDir(f.root.FS(), prefix, func(path string, d iofs.DirEntry, err error) error {
			if path == prefix && errors.Is(err, os.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if path == "." {
				return nil
			}
			count++
			if count > 2*maxEntries {
				return errors.New("Too many entries. Narrow the subfolder.")
			}
			if !p.allowed(path) {
				if d.IsDir() {
					return iofs.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("Unsupported file or symbolic link: %s", path)
			}
			key := fs.UnicodeLowercaseNormalized(path)
			if prev, ok := names[key]; ok && prev != path {
				return fmt.Errorf("Resolve filename case conflict: %s / %s", prev, path)
			}
			names[key] = path
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	var remaining int64 = 16 << 30
	scratch := make([]byte, 64<<10)
	changes := make([]Change, 0)
	for _, path := range names {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		_, before, oldSize, err := p.live.readInto(path, remaining, scratch, false)
		if err != nil {
			return nil, err
		}
		remaining -= oldSize
		_, after, size, err := p.test.readInto(path, remaining, scratch, false)
		if err != nil {
			return nil, err
		}
		remaining -= size
		if before != after {
			changes = append(changes, Change{Path: path, Before: before, After: after, OldSize: oldSize, Size: size})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes, nil
}

// Recompute sizes and digests. The browser supplies expectations, never data.
func (p pair) selectFiles(files []Change) ([]contents, error) {
	if len(files) == 0 || len(files) > maxFiles {
		return nil, errors.New("Select between 1 and 256 files")
	}
	seen := make(map[string]bool)
	result := make([]contents, len(files))
	remaining := int64(maxBatch)
	for i, c := range files {
		key := fs.UnicodeLowercaseNormalized(c.Path)
		if !p.allowed(c.Path) || seen[key] || c.Before == c.After || c.Source != "" || c.Total != 0 {
			return nil, errors.New("Invalid, duplicate or excluded selection")
		}
		seen[key] = true
		before, x, n, err := p.live.read(c.Path, remaining, true)
		if err != nil {
			return nil, err
		}
		remaining -= n
		after, y, m, err := p.test.read(c.Path, remaining, true)
		if err != nil {
			return nil, err
		}
		remaining -= m
		if x != c.Before || y != c.After {
			return nil, stale(c.Path)
		}
		files[i].OldSize, files[i].Size = n, m
		result[i] = contents{before, after}
	}
	return result, nil
}

// Replace via a reserved Syncthing temporary file in the same directory.
func (f folder) replace(path, expected, digest string, data []byte, mode os.FileMode) error {
	return f.replaceWithIntent(path, expected, digest, data, mode, nil)
}

// Persist the intent after staging, but before the last content check so
// flushing the journal doesn't widen the check-to-replace interval.
func (f folder) replaceWithIntent(path, expected, digest string, data []byte, mode os.FileMode, begin func() error) error {
	_, actual, _, err := f.read(path, maxBatch, false)
	if err != nil {
		return err
	}
	if actual != expected {
		return stale(path)
	}
	name := filepath.FromSlash(path)
	dir := filepath.Dir(name)
	tmp := filepath.Join(dir, fs.UnixTempPrefix+rand.Text()+".tmp")
	if digest == "" {
		// Recovery of a deletion must be able to recreate the path without
		// replacing another writer's file. Check support before removing it.
		if err = f.root.Link(name, tmp); err != nil {
			return fmt.Errorf("Cannot safely recreate this file on the destination filesystem: %s", path)
		}
		if err = f.root.Remove(tmp); err != nil {
			return err
		}
		if begin != nil {
			if err = begin(); err != nil {
				return err
			}
		}
		if _, current, _, e := f.read(path, maxBatch, false); e != nil || current != expected {
			return stale(path)
		}
		return f.root.Remove(name)
	}
	if sum(data) != digest {
		return errors.New("Incorrect snapshot content")
	}
	if err = f.root.MkdirAll(dir, 0755); err != nil {
		return err
	}
	file, err := f.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.root.Remove(tmp)
	_, err = file.Write(data)
	if err == nil {
		err = file.Chmod(mode.Perm())
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if begin != nil {
		if err = begin(); err != nil {
			return err
		}
	}
	_, actual, _, err = f.read(path, maxBatch, false)
	if err != nil {
		return err
	}
	if actual != expected {
		return stale(path)
	}
	if expected == "" {
		// Rename can overwrite a concurrent creation after the last check.
		// Link publishes the complete staged file only if the name is free.
		if err := f.root.Link(tmp, name); errors.Is(err, os.ErrExist) {
			return stale(path)
		} else if err != nil {
			return fmt.Errorf("Cannot safely recreate this file on the destination filesystem: %s", path)
		}
		return nil
	}
	return f.root.Rename(tmp, name)
}
