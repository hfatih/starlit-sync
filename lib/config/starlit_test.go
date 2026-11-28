// Copyright (C) 2026 The Starlit Sync Authors.
// This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0.

package config

import "testing"

func TestStarlitDefaultTheme(t *testing.T) {
	cfg := New(device1)
	if cfg.GUI.Theme != "starlit" {
		t.Fatalf("new profile theme = %q, want starlit", cfg.GUI.Theme)
	}
	cfg.GUI.Theme = "dark"
	if err := cfg.prepare(device1); err != nil {
        t.Fatal(err)
    }
	if cfg.GUI.Theme != "dark" {
		t.Fatal("existing theme preference must be preserved")
	}
}
