// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/syncthing/syncthing/lib/events"
)

func historyFixture(t *testing.T) (*fixture, *History) {
	t.Helper()
	f := setup(t)
	h := NewHistory(f.s.Data, f.s.Config, events.NoopLogger)
	// Only synthetic fixtures, with an isolated simulated backup volume.
	h.root = t.TempDir()
	return f, h
}

func historyCall(t *testing.T, h *History, q HistoryRequest, fail bool) HistoryReply {
	t.Helper()
	if q.Test == "" {
		q.Test = "test"
	}
	r, err := h.Run(t.Context(), q)
	if (err != nil) != fail {
		t.Fatalf("%s: unexpected error: %v", q.Action, err)
	}
	return r
}

func TestHistoryWithoutReview(t *testing.T) {
	f, h := historyFixture(t)
	cfg := "config/[özel]/server.cfg"
	before := "\ufeffsv_hostname Live\r\nsv_maxclients 32\r\nport 3010\r\nset locale tr\r\nset debug 0"
	now := "\ufeffsv_hostname Test\r\nsv_maxclients 128\r\nport 3020\r\nset locale en\r\nset debug 1"
	f.put(f.test, cfg, before)
	f.put(f.test, "empty", "")
	f.put(f.test, ".stignore", "/secret\n")
	f.put(f.test, "secret", "never")
	f.put(f.test, ".git/config", "never")
	f.put(f.live, cfg, "live stays")
	call := func(q HistoryRequest) HistoryReply { return historyCall(t, h, q, false) }
	h.sweep(t.Context(), nil)
	if got := call(HistoryRequest{Action: "history"}); got.Enabled || len(got.Revisions) > 0 {
		t.Fatal(got)
	}
	first := call(HistoryRequest{Action: "enable"})
	if !first.Enabled || len(first.Revisions) != 1 {
		t.Fatal(first)
	}
	rev := first.Revisions[0].Commit
	if paths := call(HistoryRequest{Action: "browse", Commit: rev}).Paths; !slices.Equal(paths, []string{cfg, "empty"}) {
		t.Fatal(paths)
	}
	f.put(f.test, cfg, now)
	f.put(f.test, "binary", "\x00abc")
	// Recreate the worker. An edit while offline must be captured on startup.
	h = NewHistory(h.data, h.cfg, h.events)
	h.root = filepath.Dir(filepath.Dir(filepath.Dir(first.Location)))
	h.sweep(t.Context(), nil)
	saved := call(HistoryRequest{Action: "save"})
	if len(saved.Revisions) != 2 || saved.Revisions[0].Title != "Automatic backup" {
		t.Fatal(saved)
	}
	q := HistoryRequest{Action: "preview", Commit: rev, Path: cfg}
	preview := call(q)
	if len(preview.Edits) != 5 {
		t.Fatal(preview)
	}
	q.Lines = []string{preview.Edits[2].ID}
	q.Before = preview.File.Before
	if diff := call(q).Diff; !strings.Contains(diff, "+port 3010") || strings.Contains(diff, "+sv_maxclients") {
		t.Fatal(diff)
	}
	q.Action = "restore"
	q.Confirm = "test"
	call(q)
	want := strings.Replace(now, "3020", "3010", 1)
	f.expect(f.test, cfg, want)
	f.expect(f.live, cfg, "live stays")
	f.put(f.test, cfg, "not scanned yet")
	q.Before = sum([]byte("not scanned yet"))
	q.Whole = true
	q.Lines = nil
	call(q)
	f.expect(f.test, cfg, before)
	log := call(HistoryRequest{Action: "history", Path: cfg})
	if len(log.Revisions) != 5 || log.Revisions[1].Title != "Before restore" {
		t.Fatal(log)
	}
	files := call(HistoryRequest{Action: "browse", Commit: log.Revisions[0].Commit}).Paths
	if !slices.Equal(files, []string{"binary", cfg, "empty"}) {
		t.Fatalf("incremental restore lost files: %v", files)
	}
	q.Commit = log.Revisions[1].Commit
	q.Before = sum([]byte(before))
	call(q)
	f.expect(f.test, cfg, "not scanned yet")
	if len(f.call(Request{Action: "list"}, false).Items) != 0 {
		t.Fatal("unexpected PR")
	}
	a, err := h.archive("test")
	must(t, err)
	must(t, h.prepare(a))
	_, err = a.run(t.Context(), nil, "fsck", "--full")
	must(t, err)
	remotes, err := a.run(t.Context(), nil, "remote")
	must(t, err)
	if len(remotes) > 0 {
		t.Fatal("unexpected remote")
	}
}

func TestHistoryMissingAndBinary(t *testing.T) {
	f, h := historyFixture(t)
	f.put(f.test, "data.bin", "\x00abc")
	f.put(f.test, "empty", "")
	f.put(f.test, "a.txt", "one\ntwo\n")
	start := historyCall(t, h, HistoryRequest{Action: "enable"}, false)
	for _, name := range []string{"empty", "data.bin", "a.txt"} {
		must(t, os.Remove(filepath.Join(f.test, name)))
	}
	h.sweep(t.Context(), nil)
	list := historyCall(t, h, HistoryRequest{Action: "history"}, false)
	if len(list.Revisions) != 2 {
		t.Fatal(list)
	}
	for _, name := range []string{"empty", "data.bin", "a.txt"} {
		q := HistoryRequest{Action: "preview", Path: name, Commit: start.Revisions[0].Commit}
		res := historyCall(t, h, q, false)
		if res.File.Before != "" {
			t.Fatal(res)
		}
		q.Action = "restore"
		q.Confirm = "test"
		if name == "a.txt" {
			q.Lines = []string{res.Edits[1].ID}
		} else {
			q.Whole = true
		}
		historyCall(t, h, q, false)
	}
	f.expect(f.test, "data.bin", "\x00abc")
	f.expect(f.test, "empty", "")
	f.expect(f.test, "a.txt", "two\n")
}

func TestHistoryGuards(t *testing.T) {
	f, h := historyFixture(t)
	f.put(f.test, "server.cfg", "x")
	historyCall(t, h, HistoryRequest{Action: "enable", Test: "live"}, true)
	start := historyCall(t, h, HistoryRequest{Action: "enable"}, false)
	f.put(f.test, "server.cfg", "y")
	q := HistoryRequest{Action: "restore", Path: "server.cfg", Before: sum([]byte("y")), Commit: start.Revisions[0].Commit, Whole: true, Confirm: "test"}
	for _, mutate := range []func(*HistoryRequest){
		func(q *HistoryRequest) { q.Commit = "HEAD" },
		func(q *HistoryRequest) { q.Commit = strings.Repeat("0", 40) },
		func(q *HistoryRequest) { q.Test = "live"; q.Confirm = "live" },
		func(q *HistoryRequest) { q.Path = "../server.cfg" },
		func(q *HistoryRequest) { q.Before = "stale" },
		func(q *HistoryRequest) { q.Confirm = "wrong" },
		func(q *HistoryRequest) { q.Whole = false },
		func(q *HistoryRequest) { q.Whole = false; q.Lines = []string{} },
		func(q *HistoryRequest) { q.Whole = false; q.Lines = []string{"bogus"} },
		func(q *HistoryRequest) { q.Lines = []string{"0:1:1"} },
	} {
		bad := q
		mutate(&bad)
		historyCall(t, h, bad, true)
	}
	f.put(f.test, ".stignore", "/server.cfg\n")
	historyCall(t, h, q, true)
	f.expect(f.test, "server.cfg", "y")
	historyCall(t, h, HistoryRequest{Action: "disable"}, false)
	h.sweep(t.Context(), nil)
	if r := historyCall(t, h, HistoryRequest{Action: "history"}, false); r.Enabled || len(r.Revisions) != 1 {
		t.Fatal(r)
	}
	h.root = f.live
	historyCall(t, h, HistoryRequest{Action: "enable"}, true)
	h.root = filepath.Join(f.s.Data, "missing-volume")
	historyCall(t, h, q, true)
	f.expect(f.test, "server.cfg", "y")
}

func TestHistoryIndexEvent(t *testing.T) {
	f, h := historyFixture(t)
	f.put(f.test, "server.cfg", "a")
	historyCall(t, h, HistoryRequest{Action: "enable"}, false)
	h.events = events.NewLogger()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go h.events.Serve(ctx)
	go func() { defer close(done); h.Serve(ctx) }()
	defer func() { cancel(); <-done }()
	start := time.Now()
	for time.Since(start) < 10*time.Second {
		r := historyCall(t, h, HistoryRequest{Action: "history"}, false)
		if r.Checked.After(start) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	f.put(f.test, "server.cfg", "b")
	h.events.Log(events.LocalIndexUpdated, map[string]any{"folder": "test", "filenames": []string{"server.cfg"}})
	for range 60 {
		time.Sleep(150 * time.Millisecond)
		r := historyCall(t, h, HistoryRequest{Action: "history"}, false)
		if len(r.Revisions) == 2 && r.Revisions[0].Title == "Automatic backup" {
			return
		}
	}
	t.Fatal("no automatic snapshot after index update")
}
