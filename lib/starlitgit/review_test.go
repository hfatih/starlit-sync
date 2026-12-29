// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/syncthing/syncthing/lib/config"
	"github.com/syncthing/syncthing/lib/events"
	"github.com/syncthing/syncthing/lib/protocol"
)

type fixture struct {
	t          *testing.T
	s          *Service
	test, live string
}

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

func setup(t *testing.T) *fixture {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires local Git")
	}
	f := &fixture{t: t, test: t.TempDir(), live: t.TempDir()}
	data := t.TempDir()
	cfg := config.New(protocol.LocalDeviceID)
	for id, path := range map[string]string{"test": f.test, "live": f.live} {
		c := cfg.Defaults.Folder.Copy()
		c.ID = id
		c.Path = path
		c.MarkerName = ".stfolder"
		c.Devices = []config.FolderDeviceConfiguration{{DeviceID: protocol.LocalDeviceID}}
		c.FSWatcherEnabled = false
		if id == "live" {
			c.Type = config.FolderTypeSendOnly
		}
		must(t, os.Mkdir(filepath.Join(path, c.MarkerName), 0700))
		cfg.SetFolder(c)
	}
	w := config.Wrap(filepath.Join(data, "config.xml"), cfg, protocol.LocalDeviceID, events.NoopLogger)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); w.Serve(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	f.s = &Service{Data: data, Config: w}
	return f
}

func (f *fixture) put(root, name, content string) {
	path := filepath.Join(root, name)
	must(f.t, os.MkdirAll(filepath.Dir(path), 0700))
	must(f.t, os.WriteFile(path, []byte(content), 0644))
}

func (f *fixture) expect(root, name, content string) {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(root, name))
	must(f.t, err)
	if string(data) != content {
		f.t.Errorf("%s: got %q", name, data)
	}
}

func (f *fixture) call(q Request, fail bool) Reply {
	f.t.Helper()
	q.Test, q.Live = "test", "live"
	// Mirror the GUI's binding to the displayed review or recovery journal.
	if q.ID != 0 && q.Revision == 0 && q.Commit == "" {
		p, err := f.s.project(q)
		must(f.t, err)
		if item := p.get(q.ID); item != nil {
			q.Commit, q.Revision = item.Commit, len(item.History)
			if q.Action == "recover" && p.Pending != nil {
				q.Commit = p.Pending.Next
			}
		}
	}
	reply, err := f.s.Run(f.t.Context(), q)
	if (err != nil) != fail {
		f.t.Fatalf("%s: unexpected result: %v", q.Action, err)
	}
	return reply
}

func TestReviewRelease(t *testing.T) {
	f := setup(t)
	path := "resources/[özel]/İş.cfg"
	f.put(f.live, path, "port 1\r\n")
	f.put(f.test, path, "port 2\r\n")
	f.put(f.test, "wait.cfg", "later")
	f.put(f.test, ".stignore", "/private.cfg\n")
	f.put(f.live, "private.cfg", "untouched")
	f.put(f.live, ".stignore", "/secret.key\n")
	f.put(f.test, "secret.key", "never")
	f.put(f.test, ".git/config", "never")
	f.put(f.test, "~syncthing~partial.tmp", "never")
	f.put(f.live, ".stversions/old", "never")
	files := f.call(Request{Action: "compare"}, false).Files
	if len(files) != 2 || files[0].Path != path {
		t.Fatalf("unexpected changes: %+v", files)
	}
	sel := files[:1]
	diff := f.call(Request{Action: "preview", Files: sel}, false).Diff
	if !strings.Contains(diff, "-port 1") || !strings.Contains(diff, "+port 2") {
		t.Fatal(diff)
	}
	f.call(Request{Action: "issue", Title: "Port"}, false)
	f.call(Request{Action: "comment", ID: 1, Note: "Test OK"}, false)
	f.call(Request{Action: "create", Title: "Config", Issue: 1, Files: sel}, false)
	r := f.call(Request{Action: "list"}, false)
	if len(r.Items) != 2 || len(r.Items[0].History) != 2 || r.Items[1].Issue != 1 || r.Items[1].Commit == "" {
		t.Fatal(r)
	}
	f.expect(f.live, path, "port 1\r\n")
	publish := Request{Action: "publish", ID: 2, Confirm: "live"}
	f.call(publish, true)
	f.call(Request{Action: "approve", ID: 2}, false)
	f.call(Request{Action: "hold", ID: 2}, false)
	f.call(publish, true)
	f.call(Request{Action: "approve", ID: 2}, false)
	f.call(Request{Action: "publish", ID: 2, Confirm: "wrong"}, true)
	f.put(f.test, path, "new edit")
	f.call(publish, true)
	if saved := f.call(Request{Action: "preview", ID: 2, Path: path}, false).Diff; saved != diff {
		t.Fatal(saved)
	}
	f.put(f.test, path, "port 2\r\n")
	f.put(f.live, path, "live edit")
	f.call(publish, true)
	f.expect(f.live, path, "live edit")
	f.put(f.live, path, "port 1\r\n")
	r = f.call(publish, false)
	if r.Head == "" || r.Items[1].State != "published" || r.Pending != nil {
		t.Fatal(r)
	}
	f.expect(f.live, path, "port 2\r\n")
	f.expect(f.live, "private.cfg", "untouched")
	if _, err := os.Stat(filepath.Join(f.live, "wait.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unselected file was copied")
	}
	f.call(publish, true)
	f.call(Request{Action: "rollback", ID: 2}, false)
	f.call(Request{Action: "approve", ID: 3}, false)
	f.call(Request{Action: "publish", ID: 3, Confirm: "live"}, false)
	f.expect(f.live, path, "port 1\r\n")
	f.expect(f.test, path, "port 2\r\n")
	p, err := f.s.project(Request{Test: "test", Live: "live"})
	must(t, err)
	remotes, err := p.repo.run(t.Context(), nil, "remote")
	must(t, err)
	if len(remotes) > 0 {
		t.Fatal("unexpected remote")
	}
	_, err = p.repo.run(t.Context(), nil, "fsck", "--full")
	must(t, err)
}

func TestDeleteAndBinary(t *testing.T) {
	f := setup(t)
	f.put(f.live, "old.cfg", "old")
	f.put(f.test, "file.bin", "\x00\xff")
	f.put(f.test, "empty", "")
	files := f.call(Request{Action: "compare"}, false).Files
	if len(files) != 3 {
		t.Fatal(files)
	}
	f.call(Request{Action: "create", Title: "new", Files: files}, false)
	f.call(Request{Action: "approve", ID: 1}, false)
	f.call(Request{Action: "publish", ID: 1, Confirm: "live"}, true)
	f.expect(f.live, "old.cfg", "old")
	f.call(Request{Action: "publish", ID: 1, Confirm: "live", Deletes: true}, false)
	f.expect(f.live, "file.bin", "\x00\xff")
	f.expect(f.live, "empty", "")
	if _, err := os.Stat(filepath.Join(f.live, "old.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("not deleted")
	}
	f.call(Request{Action: "rollback", ID: 1}, false)
	f.call(Request{Action: "approve", ID: 2}, false)
	f.call(Request{Action: "publish", ID: 2, Confirm: "live", Deletes: true}, false)
	f.expect(f.live, "old.cfg", "old")
	if len(f.call(Request{Action: "compare"}, false).Files) != 3 {
		t.Fatal("rollback failed")
	}
}

func TestPathAndApprovalGuards(t *testing.T) {
	f := setup(t)
	for _, path := range []string{"../x", "a\\b", "/x", ".GiT/config", "x/.stignore", ".StVersions/x", ".syncthing.foo", "C:/x", "x\nM 100644", "./x", "f:stream", "file. "} {
		if valid(path) {
			t.Errorf("invalid path accepted: %q", path)
		}
	}
	f.put(f.test, "x", "x")
	files := f.call(Request{Action: "compare"}, false).Files
	f.call(Request{Action: "create", Title: "dup", Files: append(files, files...)}, true)
	f.call(Request{Action: "create", Title: "pending", Files: files}, false)
	f.call(Request{Action: "approve", ID: 1}, false)
	f.put(f.live, ".stignore", "x\n")
	f.call(Request{Action: "publish", ID: 1, Confirm: "live"}, true)
	if _, err := f.s.Run(t.Context(), Request{Action: "compare", Test: "live", Live: "test"}); err == nil {
		t.Fatal("writable target allowed")
	}
	f.s.Data = f.test
	f.call(Request{Action: "compare"}, true)
}

func TestRecoverInterruptedBatch(t *testing.T) {
	f := setup(t)
	f.put(f.test, "x", "v2")
	f.put(f.live, "x", "v1")
	files := f.call(Request{Action: "compare"}, false).Files
	f.call(Request{Action: "create", Title: "recover", Files: files}, false)
	f.call(Request{Action: "approve", ID: 1}, false)
	p, err := f.s.project(Request{Test: "test", Live: "live"})
	must(t, err)
	must(t, p.pause(true))
	must(t, p.guarded(func() error {
		_, err := f.s.Config.Modify(func(cfg *config.Configuration) {
			_, i, _ := cfg.Folder("live")
			cfg.Folders[i].Paused = false
		})
		if err == nil {
			t.Fatal("concurrent resume accepted")
		}
		return nil
	}))
	p.Pending = &Journal{ID: 1, Modes: []os.FileMode{0644}, Next: p.Items[0].Commit}
	must(t, p.save())
	f.put(f.live, "x", "external")
	request := Request{Action: "recover", ID: 1, Confirm: "live"}
	f.call(request, true)
	f.expect(f.live, "x", "external")
	f.put(f.live, "x", "v2")
	f.call(request, false)
	f.expect(f.live, "x", "v1")
	if c, _ := f.s.Config.Folder("live"); c.Paused {
		t.Fatal("still paused")
	}
}

func TestRecipientChangeAndNewSubfolder(t *testing.T) {
	f := setup(t)
	f.put(f.test, "only-in-test/config.cfg", "new")
	f.put(f.test, "outside.cfg", "wait")
	files := f.call(Request{Action: "compare", Prefix: "only-in-test"}, false).Files
	if len(files) != 1 || files[0].Path != "only-in-test/config.cfg" {
		t.Fatal(files)
	}
	f.call(Request{Action: "create", Title: "new folder", Files: files}, false)
	approved := f.call(Request{Action: "approve", ID: 1}, false).Items[0]
	w, err := f.s.Config.Modify(func(cfg *config.Configuration) {
		remote := protocol.DeviceID{1, 2, 3}
		cfg.Devices = append(cfg.Devices, config.DeviceConfiguration{DeviceID: remote})
		_, i, _ := cfg.Folder("live")
		cfg.Folders[i].Devices = append(cfg.Folders[i].Devices, config.FolderDeviceConfiguration{DeviceID: remote})
	})
	must(t, err)
	w.Wait()
	_, err = f.s.Run(t.Context(), Request{Test: "test", Live: "live", Action: "publish", ID: 1, Confirm: "live", Commit: approved.Commit, Revision: len(approved.History)})
	if err == nil || !strings.Contains(err.Error(), "devices changed") {
		t.Fatalf("new recipient not blocked: %v", err)
	}
	if _, err = os.Stat(filepath.Join(f.live, "only-in-test")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("new recipient received a file")
	}
}

func TestSymlinkAndIgnoreGuards(t *testing.T) {
	f := setup(t)
	f.put(f.test, "nested/ok.cfg", "x")
	f.put(f.test, ".stignore", "!\n")
	f.call(Request{Action: "compare"}, true)
	f.put(f.test, ".stignore", "\n")
	t.Run("symlink", func(t *testing.T) {
		f := setup(t)
		f.put(f.test, "nested/ok.cfg", "x")
		if err := os.Symlink(filepath.Join(f.test, "nested"), filepath.Join(f.test, "alias")); err != nil {
			t.Skip(err)
		}
		f.call(Request{Action: "compare", Prefix: "alias"}, true)
		f.call(Request{Action: "preview", Files: []Change{{Path: "alias/ok.cfg", After: sum([]byte("x"))}}}, true)
	})
}

func TestIssueLifecycle(t *testing.T) {
	f := setup(t)
	f.call(Request{Action: "issue", Title: "Investigate"}, false)
	f.call(Request{Action: "approve", ID: 1}, true)
	f.call(Request{Action: "close", ID: 1}, false)
	f.call(Request{Action: "reopen", ID: 1}, false)
	f.call(Request{Action: "comment", ID: 1, Note: "Reproduced"}, false)
	board := f.call(Request{Action: "list"}, false)
	if board.Items[0].State != "open" || len(board.Items[0].History) != 4 {
		t.Fatal("missing issue history")
	}
}
