// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFiveAdjacentSettings(t *testing.T) {
	f := setup(t)
	const path = "server.cfg"
	live := "\ufeffname Canlı\r\nslots 32\r\nport 3010\r\nmode live\r\ntrace 0"
	test := "\ufeffname Test\nslots 128\nport 3020\nmode staging\ntrace 1"
	want := strings.Replace(live, "3010", "3020", 1)
	f.put(f.live, path, live)
	f.put(f.test, path, test)
	files := f.call(Request{Action: "compare"}, false).Files
	preview := f.call(Request{Action: "preview", Files: files}, false)
	if len(preview.Edits) != 5 || preview.Edits[2].Old != "port 3010" || preview.Edits[2].New != "port 3020" {
		t.Fatalf("%+v", preview.Edits)
	}
	files[0].Lines = []string{preview.Edits[2].ID}
	proposal := f.call(Request{Action: "preview", Files: files}, false)
	if !strings.Contains(proposal.Diff, "+port 3020") || strings.Contains(proposal.Diff, "staging") {
		t.Fatal(proposal.Diff)
	}
	f.call(Request{Action: "create", Title: "only port", Files: files}, false)
	board := f.call(Request{Action: "list"}, false)
	file := board.Items[0].Files[0]
	if file.After != sum([]byte(want)) || file.Source != sum([]byte(test)) || file.Size != int64(len(want)) || file.Total != 5 {
		t.Fatalf("%+v", file)
	}
	f.expect(f.live, path, live)
	f.call(Request{Action: "approve", ID: 1}, false)
	publish := Request{Action: "publish", ID: 1, Confirm: "live"}
	f.put(f.test, path, test+"x")
	f.call(publish, true)
	f.put(f.test, path, test)
	f.put(f.live, path, live+"x")
	f.call(publish, true)
	f.expect(f.live, path, live+"x")
	f.put(f.live, path, live)
	f.call(publish, false)
	f.expect(f.live, path, want)
	f.expect(f.test, path, test)
	pending := f.call(Request{Action: "compare"}, false)
	next := f.call(Request{Action: "preview", Files: pending.Files}, false)
	if len(next.Edits) != 4 {
		t.Fatalf("expected four remaining edits, got %d", len(next.Edits))
	}
	f.call(Request{Action: "rollback", ID: 1}, false)
	f.call(Request{Action: "approve", ID: 2}, false)
	f.call(Request{Action: "publish", ID: 2, Confirm: "live"}, false)
	f.expect(f.live, path, live)
	f.expect(f.test, path, test)
}

func TestIndividualEdits(t *testing.T) {
	f := setup(t)
	p, err := f.s.project(Request{Test: "test", Live: "live"})
	must(t, err)
	must(t, p.repo.init(t.Context()))
	for _, tc := range []struct {
		before, after string
		selected      []int
		want          string
	}{
		{"a\nb\nc\n", "a\nnew 1\nnew 2\nb\nc\n", []int{1}, "a\nnew 2\nb\nc\n"},
		{"a\nb\nc\nd\n", "a\nd\n", []int{0}, "a\nc\nd\n"},
		{"x\nsame\nx\nsame\n", "first\nsame\nlast\nsame\n", []int{1}, "x\nsame\nlast\nsame\n"},
		{"first\n1\n2\n3\n4\n5\n6\n7\n8\n9\nend", "A\n1\n2\n3\n4\n5\n6\n7\n8\n9\nZ", []int{1}, "first\n1\n2\n3\n4\n5\n6\n7\n8\n9\nZ"},
		{"a\nb\nc\nd", "A\nb\nC\nD", []int{0, 2}, "A\nb\nc\nD"},
		{"", "a\nb\nc\n", []int{1}, "b\n"},
		{"a\nb\nc\n", "", []int{1}, "a\nc\n"},
		{"name X\r\nkeep\r\n", "name Y\nkeep\nnew\n", []int{1}, "name X\r\nkeep\r\nnew\r\n"},
		{"a\nb", "a\nb\nc", []int{1}, "a\nb\nc"},
		{"a\nb\n", "a\nb", []int{0}, "a\nb"},
		{"port 3010\nsv_maxclients 32\n", "set debug 1\nport 3020\nsv_maxclients 64\n", []int{1}, "port 3020\nsv_maxclients 32\n"},
		{"set a 0\nset b 0\nset c 0\n", "set a 1\nset c 1\n", []int{1}, "set a 0\nset c 0\n"},
		{"set a 0\nset b 0\nset c 0\n", "set a 1\nset c 1\n", []int{2}, "set a 0\nset b 0\nset c 1\n"},
	} {
		data := contents{[]byte(tc.before), []byte(tc.after)}
		edits, err := p.repo.edits(t.Context(), data, "")
		must(t, err)
		var ids []string
		for _, i := range tc.selected {
			if i >= len(edits) {
				t.Fatalf("%q -> %q: %+v", tc.before, tc.after, edits)
			}
			ids = append(ids, edits[i].ID)
		}
		out, err := applyLines(data, edits, ids)
		must(t, err)
		if string(out) != tc.want {
			t.Errorf("%q -> %q, wanted %q got %q", tc.before, tc.after, tc.want, out)
		}
	}
}

func TestPartialCreationAndDeletion(t *testing.T) {
	f := setup(t)
	f.put(f.test, "added.cfg", "wait\r\nnew\r\n")
	f.put(f.live, "removed.cfg", "keep\r\ndrop\r\n")
	f.put(f.test, "whole.cfg", "full\n")
	files := f.call(Request{Action: "compare"}, false).Files
	for i := range files {
		if files[i].Path == "whole.cfg" {
			continue
		}
		edits := f.call(Request{Action: "preview", Files: files[i : i+1]}, false).Edits
		if len(edits) != 2 {
			t.Fatalf("expected two lines for %s", files[i].Path)
		}
		files[i].Lines = []string{edits[1].ID}
	}
	f.call(Request{Action: "create", Title: "mixed", Files: files}, false)
	f.call(Request{Action: "approve", ID: 1}, false)
	f.call(Request{Action: "publish", ID: 1, Confirm: "live"}, false)
	f.expect(f.live, "added.cfg", "new\r\n")
	f.expect(f.live, "removed.cfg", "keep\r\n")
	f.expect(f.live, "whole.cfg", "full\n")
	f.expect(f.test, "added.cfg", "wait\r\nnew\r\n")

	// Removing the final line of a deleted file requires deletion approval.
	pending := f.call(Request{Action: "compare"}, false).Files
	if len(pending) != 2 || pending[1].Path != "removed.cfg" {
		t.Fatalf("unexpected pending changes: %+v", pending)
	}
	last := pending[1:]
	edits := f.call(Request{Action: "preview", Files: last}, false).Edits
	last[0].Lines = []string{edits[0].ID}
	f.call(Request{Action: "create", Title: "delete remaining", Files: last}, false)
	f.call(Request{Action: "approve", ID: 2}, false)
	publish := Request{Action: "publish", ID: 2, Confirm: "live"}
	f.call(publish, true)
	f.expect(f.live, "removed.cfg", "keep\r\n")
	publish.Deletes = true
	f.call(publish, false)
	if _, err := os.Stat(filepath.Join(f.live, "removed.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected deletion, got %v", err)
	}
}

func TestInvalidLineSelection(t *testing.T) {
	f := setup(t)
	f.put(f.test, "cfg", "x\ny\n")
	f.put(f.live, "cfg", "a\nb\n")
	f.put(f.test, "bin", "\x00hello")
	files := f.call(Request{Action: "compare"}, false).Files
	text := files[1]
	edit := f.call(Request{Action: "preview", Files: []Change{text}}, false).Edits[0]
	for _, ids := range [][]string{{}, {"99999"}, {edit.ID, edit.ID}} {
		text.Lines = ids
		f.call(Request{Action: "create", Title: "invalid", Files: []Change{text}}, true)
	}
	files[0].Lines = []string{edit.ID}
	f.call(Request{Action: "create", Title: "binary", Files: files[:1]}, true)
	text.Lines = []string{edit.ID}
	text.Source = "forged"
	f.call(Request{Action: "create", Title: "forged", Files: []Change{text}}, true)
	f.expect(f.live, "cfg", "a\nb\n")
}
