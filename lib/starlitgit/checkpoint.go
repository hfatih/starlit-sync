// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	iofs "io/fs"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/syncthing/syncthing/lib/fs"
)

const historyRef = "refs/heads/test"

func (a *archive) head(ctx context.Context) (string, error) {
	out, err := a.run(ctx, nil, "for-each-ref", "--format=%(objectname)", historyRef)
	return strings.TrimSpace(string(out)), err
}

func (a *archive) tree(ctx context.Context, rev string, paths ...string) (map[string]string, error) {
	entries := make(map[string]string)
	if rev == "" {
		return entries, nil
	}
	args := []string{"ls-tree", "-r", "-z", rev}
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	out, err := a.run(ctx, nil, args...)
	if err != nil {
		return nil, err
	}
	for record := range bytes.SplitSeq(out, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		meta, path, ok := strings.Cut(string(record), "\t")
		oid, blob := strings.CutPrefix(meta, "100644 blob ")
		if !ok || !blob || !valid(path) || len(entries) >= maxEntries {
			return nil, errors.New("Invalid backup tree")
		}
		entries[path] = oid
	}
	return entries, nil
}

// Match Git's stored object ID over raw bytes without applying filters or
// spawning a separate Git process for each file.
func sameBlob(data []byte, oid string) bool {
	return oid != "" && blobID(data, len(oid)) == oid
}

func blobID(data []byte, hexLength int) string {
	var digest hash.Hash
	switch hexLength {
	case 40:
		digest = sha1.New() // Git's default object format
	case 64:
		digest = sha256.New()
	default:
		return ""
	}
	fmt.Fprintf(digest, "blob %d%c", len(data), 0)
	digest.Write(data)
	return fmt.Sprintf("%x", digest.Sum(nil))
}

func (a *archive) files(ctx context.Context, f folder) ([]string, int, error) {
	var paths []string
	skipped := 0
	seen := make(map[string]string)
	err := iofs.WalkDir(f.root.FS(), ".", func(path string, d iofs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if path == "." {
			return nil
		}
		if !f.allowed(path) {
			if d.IsDir() {
				return iofs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			skipped++
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > maxBatch {
			skipped++
			return nil
		}
		if len(paths) >= maxEntries {
			return errors.New("Too many files for automatic backup")
		}
		key := fs.UnicodeLowercaseNormalized(path)
		if prev := seen[key]; prev != "" {
			return fmt.Errorf("Resolve filename case conflict: %s / %s", prev, path)
		}
		seen[key] = path
		paths = append(paths, path)
		return nil
	})
	sort.Strings(paths)
	return paths, skipped, err
}

// Restrict small batches to literal paths. Leave room for Git's options and
// quoting on Windows. Larger batches can still skip the directory walk.
func lookupPaths(changed map[string]bool) []string {
	if len(changed) > 64 {
		return nil
	}
	var paths []string
	budget := 12000
	for path := range changed {
		budget -= len(path) + 3
		if budget < 0 || !valid(path) {
			return nil
		}
		paths = append(paths, path)
	}
	return paths
}

func existingEdits(f folder, previous map[string]string, changed map[string]bool) []string {
	paths := make([]string, 0, len(changed))
	for path := range changed {
		if previous[path] == "" || !f.allowed(path) {
			return nil
		}
		info, err := f.stat(path)
		if err != nil || info == nil || info.Size() > maxBatch {
			return nil
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// The import stream stays on the backup volume. Reuse Git objects for unchanged
// paths and publish a single commit only when the tree actually changed.
func (h *History) checkpoint(ctx context.Context, a *archive, f folder, changed map[string]bool, title string, skipped int) (int, error) {
	head, err := a.head(ctx)
	if err != nil {
		return 0, err
	}
	if head == "" {
		if enabled, err := a.enabled(); err != nil || enabled {
			return 0, errors.New("Backup archive is unavailable")
		}
	}
	lookup := lookupPaths(changed)
	previous, err := a.tree(ctx, head, lookup...)
	if err != nil {
		return 0, err
	}
	paths := existingEdits(f, previous, changed)
	reconcile := len(paths) == 0
	if reconcile {
		if len(lookup) > 0 {
			previous, err = a.tree(ctx, head)
			if err != nil {
				return 0, err
			}
		}
		paths, skipped, err = a.files(ctx, f)
		if err != nil {
			return 0, err
		}
	}
	tmp, err := os.CreateTemp(a.dir, "capture-")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	w := bufio.NewWriter(tmp)
	fmt.Fprintf(w, "commit %s\ncommitter Starlit Sync <local@starlit.invalid> %d +0000\ndata %d\n%s\n", historyRef, time.Now().Unix(), len(title), title)
	if head != "" {
		fmt.Fprintf(w, "from %s\n", head)
	}
	dirty := head == ""
	if reconcile {
		// Inherit unchanged paths from the parent. Delete missing paths first
		// so conversions between files and directories work in either direction.
		for path := range previous {
			if i := sort.SearchStrings(paths, path); i == len(paths) || paths[i] != path {
				dirty = true
				fmt.Fprintf(w, "D %s\n", strconv.Quote(path))
			}
		}
	}
	buf := []byte{}
	for _, path := range paths {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		oid := previous[path]
		if oid != "" && len(changed) > 0 && !changed[path] {
			continue
		}
		buf, _, _, err = f.readInto(path, maxBatch, buf, true)
		if err != nil {
			return 0, err
		}
		if buf == nil {
			return 0, stale(path)
		}
		if sameBlob(buf, oid) {
			continue
		}
		dirty = true
		fmt.Fprintf(w, "M 100644 inline %s\ndata %d\n", strconv.Quote(path), len(buf))
		if _, err = w.Write(buf); err != nil {
			return 0, err
		}
		w.WriteByte('\n')
	}
	if !dirty {
		return skipped, nil
	}
	fmt.Fprint(w, "\ndone\n")
	if err = w.Flush(); err != nil {
		return 0, err
	}
	if _, err = tmp.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	// Do not import a long scan under an outdated set of exclusions or
	// after a mount, marker or share configuration change.
	if err := h.verifyCapture(a, f); err != nil {
		return 0, err
	}
	_, err = a.runReader(ctx, tmp, "fast-import", "--quiet", "--done")
	return skipped, err
}
