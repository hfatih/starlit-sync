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

func TestStarlitSeparateNetworkDefaults(t *testing.T) {
	cfg := New(device1)
	if cfg.GUI.Address() != "127.0.0.1:8385" || cfg.Options.LocalAnnPort != 21028 || cfg.Options.LocalAnnMCAddr != "[ff12::8385]:21028" {
		t.Fatalf("defaults: %+v / %+v", cfg.GUI, cfg.Options)
	}
	addresses := cfg.Options.ListenAddresses()
	if len(addresses) != 3 || addresses[0] != "tcp://0.0.0.0:22001" || addresses[2] != "quic://0.0.0.0:22001" {
		t.Fatalf("listeners: %v", addresses)
	}
	if DefaultTCPPort != 22000 || DefaultQUICPort != 22000 {
		t.Fatal("implicit peer dial ports must stay upstream-compatible")
	}
	cfg.Options.RawListenAddresses = []string{"tcp://127.0.0.1:23000"}
	cfg.Options.LocalAnnPort = 21027
	cfg.Options.LocalAnnMCAddr = "[ff12::8384]:21027"
	if err := cfg.prepare(device1); err != nil {
		t.Fatal(err)
	}
	if cfg.Options.ListenAddresses()[0] != "tcp://127.0.0.1:23000" || cfg.Options.LocalAnnPort != 21027 {
		t.Fatal("explicit settings were replaced")
	}
}
