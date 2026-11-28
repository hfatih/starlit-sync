// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package locations

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestStarlitDirectoriesAreSeparate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LocalAppData", home)
	t.Setenv("AppData", home)
	if got := windowsConfigDataDir(); got != filepath.Join(home, "StarlitSync") {
		t.Errorf("Windows config = %q, must be separate StarlitSync directory", got)
	}
	if got := darwinConfigDataDir(home); got != filepath.Join(home, "Library/Application Support/StarlitSync") {
		t.Errorf("macOS config = %q, must be separate StarlitSync directory", got)
	}
	oldSyncthingExists := func(path string) bool { return strings.Contains(filepath.ToSlash(path), "/syncthing/") }
	want := filepath.Join(home, ".local/state/starlit-sync")
	if got := unixConfigDir(home, "", "", oldSyncthingExists); got != want {
		t.Errorf("Unix config = %q, want %q; must not adopt Syncthing config", got, want)
	}
	if got := unixDataDir(home, want, "", "", oldSyncthingExists); got != want {
		t.Errorf("Unix data = %q, want %q; must not adopt Syncthing database", got, want)
	}
}
