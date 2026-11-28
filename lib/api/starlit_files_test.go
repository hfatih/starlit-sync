// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package api

import (
	"github.com/syncthing/syncthing/lib/fs"
	"github.com/syncthing/syncthing/lib/ignore"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStarlitLocalFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"readme.txt", "nested/özel [1].txt", ".stignore"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("private contents"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := starlitReadDirectory(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 2 || got.Entries[0].Name != "nested" || got.Entries[0].Type != "directory" {
		t.Fatalf("root: %+v", got)
	}
	got, err = starlitReadDirectory(dir, "nested")
	if err != nil || len(got.Entries) != 1 || got.Entries[0].Name != "özel [1].txt" {
		t.Fatalf("nested: %+v, %v", got, err)
	}
	for _, name := range []string{"../", "nested/../../", "/", `C:\Windows`, `nested\..`, ".stignore"} {
		if _, err := starlitReadDirectory(dir, name); err == nil {
			t.Errorf("accepted unsafe path %q", name)
		}
	}
}

func TestStarlitLocalFilesCannotFollowEscapeLink(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "escape")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := starlitReadDirectory(dir, "escape"); err == nil {
		t.Fatal("followed symlink outside folder")
	}
}

func TestStarlitLocalFilesBounded(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 1001; i++ {
		if _, err := os.MkdirTemp(dir, "item-"); err != nil {
			t.Fatal(err)
		}
	}
	got, err := starlitReadDirectory(dir, "")
	if err != nil || len(got.Entries) != 1000 || !got.Truncated {
		t.Fatalf("count=%d truncated=%v error=%v", len(got.Entries), got.Truncated, err)
	}
}

func TestStarlitLiteralIgnorePatterns(t *testing.T) {
	for _, rules := range []string{"#escape=\\\n/notes/\\[draft\\]\\*\\?.txt", "#escape=|\n/notes/|[draft|]|*|?.txt"} {
		matcher := ignore.New(fs.NewFilesystem(fs.FilesystemTypeBasic, t.TempDir()))
		if err := matcher.Parse(strings.NewReader(rules), ".stignore"); err != nil {
			t.Fatal(err)
		}
		if !matcher.Match("notes/[draft]*?.txt").IsIgnored() {
			t.Fatalf("literal did not match: %q", rules)
		}
		for _, other := range []string{"notes/draft12.txt", "else/notes/[draft]*?.txt", "notes/[draft]more.txt"} {
			if matcher.Match(other).IsIgnored() {
				t.Fatalf("pattern %q unexpectedly matched %q", rules, other)
			}
		}
	}
}
