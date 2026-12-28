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

func (a *archive) tree(ctx context.Context, rev string) (map[string]string, error) {
	entries := make(map[string]string)
	if rev == "" {
		return entries, nil
	}
	out, err := a.run(ctx, nil, "ls-tree", "-r", "-z", rev)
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
	if oid == "" {
		return false
	}
	var digest hash.Hash
	switch len(oid) {
	case 40:
		digest = sha1.New() // Git's default object format
	case 64:
		digest = sha256.New()
	default:
		return false
	}
	fmt.Fprintf(digest, "blob %d%c", len(data), 0)
	digest.Write(data)
	return fmt.Sprintf("%x", digest.Sum(nil)) == oid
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

// Existing file edits need no directory walk. Reconcile the file list on
// creation, deletion or type changes, and on the periodic full scan.
func (a *archive) selection(ctx context.Context, f folder, previous map[string]string, changed map[string]bool, skipped int) ([]string, int, bool, error) {
	if len(changed) > 0 {
		paths := make([]string, 0, len(changed))
		for path := range changed {
			if previous[path] == "" || !f.allowed(path) {
				break
			}
			info, err := f.stat(path)
			if err != nil || info == nil || info.Size() > maxBatch {
				break
			}
			paths = append(paths, path)
		}
		if len(paths) == len(changed) {
			sort.Strings(paths)
			return paths, skipped, false, nil
		}
	}
	paths, skipped, err := a.files(ctx, f)
	return paths, skipped, true, err
}

// The import stream stays on the backup volume. Reuse Git objects for unchanged
// paths and publish a single commit only when the tree actually changed.
func (a *archive) checkpoint(ctx context.Context, f folder, changed map[string]bool, title string, skipped int) (int, error) {
	head, err := a.head(ctx)
	if err != nil {
		return 0, err
	}
	previous, err := a.tree(ctx, head)
	if err != nil {
		return 0, err
	}
	paths, skipped, rebuild, err := a.selection(ctx, f, previous, changed, skipped)
	if err != nil {
		return 0, err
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
	if rebuild {
		fmt.Fprintln(w, "deleteall")
	}
	dirty := head == "" || rebuild && len(previous) != len(paths)
	for _, path := range paths {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		oid := previous[path]
		if oid == "" || changed == nil || changed[path] {
			data, _, _, err := f.read(path, maxBatch, true)
			if err != nil {
				return 0, err
			}
			if data == nil {
				return 0, stale(path)
			}
			if !sameBlob(data, oid) {
				dirty = true
				fmt.Fprintf(w, "M 100644 inline %s\ndata %d\n", strconv.Quote(path), len(data))
				if _, err = w.Write(data); err != nil {
					return 0, err
				}
				w.WriteByte('\n')
				continue
			}
		}
		if rebuild {
			fmt.Fprintf(w, "M 100644 %s %s\n", oid, strconv.Quote(path))
		}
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
	_, err = a.runReader(ctx, tmp, "fast-import", "--quiet", "--done")
	return skipped, err
}
