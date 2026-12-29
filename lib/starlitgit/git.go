// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.

// Package starlitgit manages local reviews between two Syncthing folders.
package starlitgit

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/syncthing/syncthing/lib/fs"
)

type repository struct {
	dir, binary string
}

// Only run plumbing commands in our own bare repository. Never discover a
// repository in a synced folder, run hooks, or read a user's Git configuration.
func (g repository) run(ctx context.Context, input []byte, args ...string) ([]byte, error) {
	return g.runReader(ctx, bytes.NewReader(input), args...)
}

func (g repository) command(ctx context.Context, input io.Reader, args ...string) *exec.Cmd {
	opts := []string{"--no-pager", "-c", "core.hooksPath=" + filepath.Join(g.dir, "disabled-hooks"),
		"-c", "core.fsync=committed,pack-metadata", "-c", "core.fsyncMethod=fsync",
		"-c", "core.longpaths=true", "-c", "gc.auto=0", "-c", "core.quotePath=false"}
	cmd := exec.CommandContext(ctx, g.binary, append(opts, args...)...)
	cmd.Dir = g.dir
	cmd.Env = []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_TERMINAL_PROMPT=0", "GIT_LITERAL_PATHSPECS=1", "GIT_NO_REPLACE_OBJECTS=1", "LC_ALL=C"}
	// An unavailable archive must never resolve to a parent repository or
	// trigger a lazy fetch from a configured promisor remote.
	cmd.Env = append(cmd.Env, "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
	if args[0] != "init" {
		cmd.Env = append(cmd.Env, "GIT_DIR="+g.dir)
	}
	for _, key := range []string{"PATH", "SystemRoot", "TEMP", "TMP", "TMPDIR"} {
		if v := os.Getenv(key); v != "" {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	cmd.Stdin = input
	return cmd
}

func (g repository) runReader(ctx context.Context, input io.Reader, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	out, err := g.command(ctx, input, args...).Output()
	if err != nil {
		var ex *exec.ExitError
		if args[0] == "diff" && errors.As(err, &ex) && ex.ExitCode() == 1 {
			return out, nil
		}
		return nil, fmt.Errorf("Git %s failed", args[0])
	}
	return out, nil
}

func (g repository) init(ctx context.Context) error {
	if err := os.MkdirAll(g.dir, 0700); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(g.dir, "HEAD")); errors.Is(err, os.ErrNotExist) {
		_, err = g.run(ctx, nil, "init", "--bare", "--template=", "--initial-branch=live", ".")
		return err
	} else {
		return err
	}
}

type contents struct{ before, after []byte }

// Import raw bytes, bypassing worktrees, end-of-line conversion and attributes.
// Length-prefixed data and C-quoted paths keep file data out of Git commands.
func (g repository) snapshot(ctx context.Context, p *Review, blobs []contents, parent string, publishing bool, reuse int) (string, error) {
	var parts []io.Reader
	var stream strings.Builder
	// A failed board write can leave a valid orphan ref for the same ID.
	ref := fmt.Sprintf("refs/heads/reviews/%d-%s", p.ID, rand.Text())
	if publishing {
		ref = fmt.Sprintf("refs/heads/releases/%d-%s", p.ID, rand.Text())
	}
	for step := 0; step < 2; step++ {
		title := fmt.Sprintf("Before review #%d", p.ID)
		if step == 1 {
			title = fmt.Sprintf("#%d %s", p.ID, p.Title)
		}
		fmt.Fprintf(&stream, "commit %s\nmark :%d\ncommitter Starlit Sync <local@starlit.invalid> %d +0000\ndata %d\n%s\n", ref, step+1, time.Now().Unix(), len(title), title)
		if step == 0 && parent != "" {
			fmt.Fprintf(&stream, "from %s\n", parent)
		}
		if step == 1 {
			stream.WriteString("from :1\n")
			if publishing {
				fmt.Fprintf(&stream, "merge %s\n", p.Commit)
			}
		}
		for i, file := range p.Files {
			data, digest := blobs[i].before, file.Before
			if step == 1 {
				data, digest = blobs[i].after, file.After
			}
			if digest == "" {
				fmt.Fprintf(&stream, "D %s\n", strconv.Quote(file.Path))
			} else if reuse != 0 {
				// Release and revert snapshots reuse verified objects from this repository.
				fmt.Fprintf(&stream, "M 100644 %s %s\n", blobID(data, reuse), strconv.Quote(file.Path))
			} else {
				fmt.Fprintf(&stream, "M 100644 inline %s\ndata %d\n", strconv.Quote(file.Path), len(data))
				parts = append(parts, strings.NewReader(stream.String()), bytes.NewReader(data))
				stream.Reset()
				stream.WriteByte('\n')
			}
		}
		stream.WriteByte('\n')
	}
	stream.WriteString("done\n")
	parts = append(parts, strings.NewReader(stream.String()))
	if _, err := g.runReader(ctx, io.MultiReader(parts...), "fast-import", "--quiet", "--done"); err != nil {
		return "", err
	}
	out, err := g.run(ctx, nil, "rev-parse", "--verify", ref)
	return strings.TrimSpace(string(out)), err
}

var errSnapshot = errors.New("Git snapshot does not match the reviewed file")

// A release's first parent is the pre-write snapshot, its second is the
// approved PR. The snapshot must descend from the recorded live head.
func (g repository) verifyRelease(ctx context.Context, next string, item *Review, head string) error {
	if _, err := hex.DecodeString(next); err != nil || (len(next) != 40 && len(next) != 64) {
		return errSnapshot
	}
	out, err := g.run(ctx, nil, "rev-list", "--no-walk=unsorted", "--parents", next, next+"^1")
	if err != nil {
		return err
	}
	release, before, ok := strings.Cut(strings.TrimSpace(string(out)), "\n")
	ids := strings.Fields(release)
	if !ok || len(ids) != 3 || ids[0] != next || ids[2] != item.Commit {
		return errSnapshot
	}
	want := ids[1]
	if head != "" {
		want += " " + head
	}
	if before != want {
		return errSnapshot
	}
	return nil
}

// Read both versions in one Git process. Paths are single-line and blobs are
// length-prefixed, so newlines and NULs inside file contents are unambiguous.
func (g repository) reviewBlobs(ctx context.Context, commit string, files []Change, keep bool) ([]contents, error) {
	if _, err := hex.DecodeString(commit); err != nil || (len(commit) != 40 && len(commit) != 64) || len(files) == 0 || len(files) > maxFiles {
		return nil, errSnapshot
	}
	var input strings.Builder
	remaining := int64(maxBatch)
	seen := make(map[string]bool, len(files))
	for _, c := range files {
		key := fs.UnicodeLowercaseNormalized(c.Path)
		if !valid(c.Path) || seen[key] || c.Before == c.After || c.OldSize < 0 || c.Size < 0 || c.OldSize > remaining || c.Size > remaining-c.OldSize {
			return nil, errSnapshot
		}
		seen[key] = true
		remaining -= c.OldSize + c.Size
		fmt.Fprintf(&input, "%s^:%s\n%s:%s\n", commit, c.Path, commit, c.Path)
	}
	data := make([]contents, len(files))
	err := g.blobBatch(ctx, input.String(), func(r *bufio.Reader) error {
		read := func(spec, digest string, size int64) ([]byte, error) {
			// Absence is part of the snapshot. A blank digest in the board
			// must never turn a modification into a deletion or creation.
			if digest == "" {
				header, err := r.ReadSlice('\n')
				if err != nil || size != 0 || string(header) != spec+" missing\n" {
					return nil, errSnapshot
				}
				return nil, nil
			}
			if !keep {
				return nil, verifyBlob(r, digest, size)
			}
			b, oid, err := readBlob(r, size)
			if err != nil || len(oid) != len(commit) || sum(b) != digest {
				return nil, errSnapshot
			}
			return b, nil
		}
		for i, c := range files {
			var err error
			if data[i].before, err = read(commit+"^:"+c.Path, c.Before, c.OldSize); err != nil {
				return err
			}
			if data[i].after, err = read(commit+":"+c.Path, c.After, c.Size); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (g repository) blobBatch(ctx context.Context, input string, consume func(*bufio.Reader) error) error {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	cmd := g.command(ctx, strings.NewReader(input), "cat-file", "--batch")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	r := bufio.NewReaderSize(out, 128<<10) // also fits missing-object replies for long Windows paths
	if err = consume(r); err == nil {
		if _, e := r.ReadByte(); e != io.EOF {
			err = errSnapshot
		}
	}
	if err != nil {
		cancel()
	}
	if e := cmd.Wait(); e != nil && err == nil {
		return errSnapshot
	}
	return err
}

// Bound the allocation before reading any file content. A negative expected
// size is used only for a history preview that has no review metadata.
func blobHeader(r *bufio.Reader, expected int64) (string, int64, error) {
	header, err := r.ReadSlice('\n')
	if err != nil {
		return "", 0, errSnapshot
	}
	oid, count, ok := strings.Cut(string(header[:len(header)-1]), " blob ")
	if !ok || (len(oid) != 40 && len(oid) != 64) {
		return "", 0, errSnapshot
	}
	size, err := strconv.ParseInt(count, 10, 64)
	if err != nil || size < 0 || size > maxBatch || (expected >= 0 && size != expected) {
		return "", 0, errSnapshot
	}
	return oid, size, nil
}

func readBlob(r *bufio.Reader, expected int64) ([]byte, string, error) {
	oid, size, err := blobHeader(r, expected)
	if err != nil {
		return nil, "", err
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, "", errSnapshot
	}
	if end, err := r.ReadByte(); err != nil || end != '\n' {
		return nil, "", errSnapshot
	}
	return data, oid, nil
}

func (a *archive) backupFile(ctx context.Context, commit, path string) ([]byte, error) {
	var data []byte
	err := a.blobBatch(ctx, commit+":"+path+"\n", func(r *bufio.Reader) error {
		b, oid, err := readBlob(r, -1)
		if err != nil {
			return errors.New("Unknown backup file")
		}
		if len(oid) != len(commit) || !sameBlob(b, oid) {
			return errSnapshot
		}
		data = b
		return nil
	})
	return data, err
}

// Verify the actual Git bytes without allocating a second copy of the file.
func (a *archive) verifyBackup(ctx context.Context, path, digest string, size int64) error {
	return a.blobBatch(ctx, historyRef+":"+path+"\n", func(r *bufio.Reader) error {
		return verifyBlob(r, digest, size)
	})
}

func verifyBlob(r *bufio.Reader, digest string, size int64) error {
	if _, _, err := blobHeader(r, size); err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.CopyN(h, r, size); err != nil {
		return errSnapshot
	}
	if end, err := r.ReadByte(); err != nil || end != '\n' || hex.EncodeToString(h.Sum(nil)) != digest {
		return errSnapshot
	}
	return nil
}

func (g repository) diff(ctx context.Context, data contents) (string, error) {
	return g.diffContext(ctx, data, "--unified=4")
}

func (g repository) diffContext(ctx context.Context, data contents, lines string) (string, error) {
	if bytes.Equal(data.before, data.after) {
		return "", nil
	}
	for _, b := range [][]byte{data.before, data.after} {
		if len(b) > 512<<10 || !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
			return "", nil
		}
	}
	tmp, err := os.MkdirTemp(g.dir, "preview-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	a, b := filepath.Join(tmp, "live"), filepath.Join(tmp, "test")
	if err = os.WriteFile(a, data.before, 0600); err != nil {
		return "", err
	}
	if err = os.WriteFile(b, data.after, 0600); err != nil {
		return "", err
	}
	output, err := g.run(ctx, nil, "diff", "--no-index", "--no-color", "--no-textconv", "--no-ext-diff", lines, "--", a, b)
	if err != nil {
		return "", err
	}
	// Do not return the local temporary file names to the browser.
	_, hunks, ok := strings.Cut(string(output), "\n@@ ")
	if !ok {
		return "", nil
	}
	return "@@ " + hunks, nil
}
