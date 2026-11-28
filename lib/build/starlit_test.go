// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package build

import (
	"strings"
	"testing"
)

func TestStarlitVersionIdentity(t *testing.T) {
	if !strings.HasPrefix(LongVersion, "starlit-sync ") {
		t.Fatalf("version identity = %q, want starlit-sync", LongVersion)
	}
}
