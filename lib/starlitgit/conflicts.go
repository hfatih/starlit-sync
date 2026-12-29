// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/syncthing/syncthing/lib/fs"
)

const conflictMarker = ".sync-conflict-"

// Match Syncthing's conflictName, which inserts the marker before the
// final extension. Read each selected parent once, without interpreting
// literal resource names such as [cars] as glob expressions.
func (f folder) checkConflicts(ctx context.Context, files []Change) error {
	parents := make(map[string]map[string]string)
	for _, file := range files {
		if !f.allowed(file.Path) {
			return errors.New("Invalid or excluded selection")
		}
		dir, base := path.Split(file.Path)
		base = fs.UnicodeLowercaseNormalized(base)
		if strings.Contains(base, conflictMarker) {
			return fmt.Errorf("Resolve the Syncthing conflict first: %s", file.Path)
		}
		if parents[dir] == nil {
			parents[dir] = make(map[string]string)
		}
		parents[dir][base] = file.Path
	}
	for dir, names := range parents {
		if err := ctx.Err(); err != nil {
			return err
		}
		d, err := f.root.Open(filepath.Clean(filepath.FromSlash(dir)))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		err = checkConflictNames(ctx, d, names)
		d.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func checkConflictNames(ctx context.Context, dir *os.File, names map[string]string) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, err := dir.Readdirnames(256)
		for _, name := range entries {
			if len(name) < len(conflictMarker) || !strings.Contains(name, "-") {
				continue
			}
			stem, suffix, ok := strings.Cut(fs.UnicodeLowercaseNormalized(name), conflictMarker)
			if !ok {
				continue
			}
			if i := strings.IndexByte(suffix, '.'); i >= 0 {
				stem += suffix[i:]
			}
			if selected := names[stem]; selected != "" {
				return fmt.Errorf("Resolve the Syncthing conflict first: %s", selected)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (v pair) checkConflicts(ctx context.Context, item *Review) error {
	if item.Undo == 0 {
		if err := v.test.checkConflicts(ctx, item.Files); err != nil {
			return err
		}
	}
	return v.live.checkConflicts(ctx, item.Files)
}
