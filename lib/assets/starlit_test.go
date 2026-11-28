// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package assets

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestStarlitRapidThemeChangesInvalidateCachedAssets(t *testing.T) {
	light := Asset{Content: "light", Filename: "theme.css", Modified: time.Unix(100, 1).UTC()}
	starlit := Asset{Content: "starlit", Filename: "theme.css", Modified: time.Unix(100, 2).UTC()}
	first := httptest.NewRecorder()
	Serve(first, httptest.NewRequest(http.MethodGet, "/theme.css", nil), light)
	request := httptest.NewRequest(http.MethodGet, "/theme.css", nil)
	request.Header.Set("If-None-Match", first.Header().Get("ETag"))
	request.Header.Set("If-Modified-Since", first.Header().Get("Last-Modified"))
	changed := httptest.NewRecorder()
	Serve(changed, request, starlit)
	if changed.Code != http.StatusOK || changed.Body.String() != "starlit" {
		t.Fatalf("cached old theme: status=%d body=%q", changed.Code, changed.Body.String())
	}
	if first.Header().Get("ETag") == changed.Header().Get("ETag") {
		t.Fatal("different theme changes in the same second need distinct ETags")
	}
	request.Header.Set("If-None-Match", changed.Header().Get("ETag"))
	unchanged := httptest.NewRecorder()
	Serve(unchanged, request, starlit)
	if unchanged.Code != http.StatusNotModified {
		t.Fatalf("unchanged theme: %d", unchanged.Code)
	}
}

func TestStarlitETagTakesPrecedenceOverCachedDate(t *testing.T) {
	asset := Asset{Content: "starlit", Filename: "theme.css", Modified: time.Unix(100, 1).UTC()}
	request := httptest.NewRequest(http.MethodGet, "/theme.css", nil)
	request.Header.Set("If-None-Match", `"old-theme"`)
	request.Header.Set("If-Modified-Since", time.Unix(200, 0).UTC().Format(http.TimeFormat))
	changed := httptest.NewRecorder()
	Serve(changed, request, asset)
	if changed.Code != http.StatusOK || changed.Body.String() != "starlit" {
		t.Fatalf("stale cache date overrode ETag: %d %q", changed.Code, changed.Body.String())
	}
}
