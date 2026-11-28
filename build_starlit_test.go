// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package main

import "testing"

func TestStarlitResourceVersion(t *testing.T) {
	for _, tc := range []struct {
		value               string
		major, minor, patch int
	}{
		{"v2.1.7-starlit.3", 2, 1, 7},
		{"2.1.7-starlit.3", 2, 1, 7},
		{"v12.20.30+local", 12, 20, 30},
		{"unknown-dev", 0, 0, 0},
	} {
		major, minor, patch := semanticVersion(tc.value)
		if major != tc.major || minor != tc.minor || patch != tc.patch {
			t.Fatalf("%q: got %d.%d.%d", tc.value, major, minor, patch)
		}
	}
}
