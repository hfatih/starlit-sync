// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.

// Package starlitgit manages local reviews between two Syncthing folders.
package starlitgit

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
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
func (g repository) snapshot(ctx context.Context, p *Review, blobs []contents, parent string, publishing bool) (string, error) {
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
			} else if publishing {
				// The review already owns these verified objects in this repository.
				fmt.Fprintf(&stream, "M 100644 %s %s\n", blobID(data, len(p.Commit)), strconv.Quote(file.Path))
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

// Read both versions in one Git process. Paths are single-line and blobs are
// length-prefixed, so newlines and NULs inside file contents are unambiguous.
func (g repository) reviewBlobs(ctx context.Context, commit string, files []Change) ([]contents, error) {
	invalid := errors.New("Git snapshot does not match the reviewed file")
	if _, err := hex.DecodeString(commit); err != nil || (len(commit) != 40 && len(commit) != 64) || len(files) == 0 || len(files) > maxFiles {
		return nil, invalid
	}
	var input strings.Builder
	remaining := int64(maxBatch)
	for _, c := range files {
		if !valid(c.Path) || c.Before == c.After || c.OldSize < 0 || c.Size < 0 || c.OldSize > remaining || c.Size > remaining-c.OldSize {
			return nil, invalid
		}
		remaining -= c.OldSize + c.Size
		if c.Before != "" {
			fmt.Fprintf(&input, "%s^:%s\n", commit, c.Path)
		}
		if c.After != "" {
			fmt.Fprintf(&input, "%s:%s\n", commit, c.Path)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	cmd := g.command(ctx, strings.NewReader(input.String()), "cat-file", "--batch")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	r := bufio.NewReader(out)
	read := func(digest string, size int64) ([]byte, error) {
		if digest == "" && size == 0 {
			return nil, nil
		}
		header, err := r.ReadSlice('\n')
		if err != nil || len(header) <= len(commit) || string(header[len(commit):]) != " blob "+strconv.FormatInt(size, 10)+"\n" {
			return nil, invalid
		}
		b := make([]byte, size)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil, invalid
		}
		if end, err := r.ReadByte(); err != nil || end != '\n' || sum(b) != digest {
			return nil, invalid
		}
		return b, nil
	}
	data := make([]contents, len(files))
	for i, c := range files {
		data[i].before, err = read(c.Before, c.OldSize)
		if err == nil {
			data[i].after, err = read(c.After, c.Size)
		}
		if err != nil {
			cancel()
			cmd.Wait()
			return nil, err
		}
	}
	if _, err := r.ReadByte(); err != io.EOF {
		cancel()
		cmd.Wait()
		return nil, invalid
	}
	if err := cmd.Wait(); err != nil {
		return nil, invalid
	}
	return data, nil
}

func (g repository) read(ctx context.Context, commit, path, digest string) ([]byte, error) {
	if digest == "" {
		return nil, nil
	}
	data, err := g.run(ctx, nil, "cat-file", "blob", commit+":"+path)
	if err != nil || sum(data) != digest {
		return nil, errors.New("Git snapshot does not match the reviewed file")
	}
	return data, nil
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
