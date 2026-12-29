// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.

// Package starlitgit manages local reviews between two Syncthing folders.
package starlitgit

import (
	"bytes"
	"context"
	"crypto/rand"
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

func (g repository) runReader(ctx context.Context, input io.Reader, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	opts := []string{"--no-pager", "-c", "core.hooksPath=" + filepath.Join(g.dir, "disabled-hooks"),
		"-c", "core.longpaths=true", "-c", "gc.auto=0", "-c", "core.quotePath=false"}
	cmd := exec.CommandContext(ctx, g.binary, append(opts, args...)...)
	cmd.Dir = g.dir
	cmd.Env = []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_TERMINAL_PROMPT=0", "GIT_LITERAL_PATHSPECS=1", "GIT_NO_REPLACE_OBJECTS=1", "LC_ALL=C"}
	for _, key := range []string{"PATH", "SystemRoot", "TEMP", "TMP", "TMPDIR"} {
		if v := os.Getenv(key); v != "" {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	cmd.Stdin = input
	out, err := cmd.Output()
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
	var stream bytes.Buffer
	ref := fmt.Sprintf("refs/heads/reviews/%d", p.ID)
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
			} else {
				fmt.Fprintf(&stream, "M 100644 inline %s\ndata %d\n", strconv.Quote(file.Path), len(data))
				stream.Write(data)
				stream.WriteByte('\n')
			}
		}
		stream.WriteByte('\n')
	}
	stream.WriteString("done\n")
	if _, err := g.run(ctx, stream.Bytes(), "fast-import", "--quiet", "--done"); err != nil {
		return "", err
	}
	out, err := g.run(ctx, nil, "rev-parse", "--verify", ref)
	return strings.TrimSpace(string(out)), err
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
