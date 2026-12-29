// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	iofs "io/fs"
	"os"
	"path/filepath"
)

type pendingFile string

func (p pendingFile) Error() string { return "Waiting for the published file: " + string(p) }

// Build outside every sync folder. A deterministic directory allows a
// restart to reuse verified files. The only activation step is the later
// replacement of current.json, never a rename over a running server tree.
func stageVersion(ctx context.Context, base string, inbox folder, m manifest, raw []byte) (string, error) {
	name := "v-" + sum(raw)
	version := filepath.Join(base, name)
	tree := filepath.Join(version, "files")
	for _, d := range []string{version, tree} {
		if err := os.Mkdir(d, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
		if fi, err := os.Lstat(d); err != nil || !fi.IsDir() {
			return "", errManifest
		}
	}
	parent, err := os.OpenRoot(version)
	if err != nil {
		return "", err
	}
	defer parent.Close()
	root, err := parent.OpenRoot("files")
	if err != nil {
		return "", err
	}
	defer root.Close()
	target := folder{root: root}
	scratch := make([]byte, 64<<10)
	var buf []byte
	for _, file := range m.Files {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		// Resuming a large tree must not rehash the whole prefix at every
		// retry. The final walk still hashes every file before activation.
		prior, err := target.stat(file.Path)
		if err != nil {
			return "", err
		}
		if prior != nil {
			if prior.Size() != file.Size {
				return "", fmt.Errorf("Unexpected change in prepared version: %s", file.Path)
			}
			continue
		}
		data, _, n, err := inbox.readInto(file.Path, maxBatch, buf, true)
		if err != nil {
			return "", err
		}
		if data == nil || n != file.Size || sum(data) != file.Hash {
			return "", pendingFile(file.Path)
		}
		buf = data
		if err := stageFile(parent, root, file.Path, data); err != nil {
			return "", err
		}
	}
	// Reject unknown files, links, case aliases and leftovers in a reused
	// staging directory. Verify the bytes that were actually persisted.
	expected := make(map[string]releaseFile, len(m.Files))
	for _, file := range m.Files {
		expected[file.Path] = file
	}
	err = iofs.WalkDir(root.FS(), ".", func(path string, d iofs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		file, ok := expected[path]
		if !ok || !d.Type().IsRegular() {
			return errManifest
		}
		_, digest, n, err := target.readInto(path, maxBatch, scratch, false)
		if err != nil {
			return err
		}
		if digest != file.Hash || n != file.Size {
			return fmt.Errorf("Unexpected change in prepared version: %s", path)
		}
		delete(expected, path)
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(expected) != 0 {
		return "", errManifest
	}
	if err := saveReviewFile(filepath.Join(version, "manifest.json"), raw); err != nil {
		return "", err
	}
	return name, nil
}

// Leave any interrupted write beside the tree. An exclusive link makes
// only flushed, complete files visible inside it, even after a crash.
func stageFile(parent, root *os.Root, path string, data []byte) error {
	name := filepath.Join("files", filepath.FromSlash(path))
	if err := root.MkdirAll(filepath.Dir(filepath.FromSlash(path)), 0700); err != nil {
		return err
	}
	part := ".part-" + rand.Text()
	tmp, err := parent.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer parent.Remove(part)
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if closed := tmp.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return err
	}
	return parent.Link(part, name)
}
