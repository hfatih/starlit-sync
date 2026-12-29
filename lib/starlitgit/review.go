// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/syncthing/syncthing/lib/config"
	"github.com/syncthing/syncthing/lib/fs"
	"github.com/syncthing/syncthing/lib/osutil"
	"github.com/syncthing/syncthing/lib/protocol"
)

type Request struct {
	Action    string   `json:"action"`
	Test      string   `json:"test"`
	Live      string   `json:"live"`
	Prefix    string   `json:"prefix"`
	ID        int      `json:"id"`
	Revision  int      `json:"revision"`
	Commit    string   `json:"commit"`
	Title     string   `json:"title"`
	Note      string   `json:"note"`
	Issue     int      `json:"issue"`
	Files     []Change `json:"files"`
	Path      string   `json:"path"`
	Confirm   string   `json:"confirm"`
	Deletes   bool     `json:"deletes"`
	Attempt   string   `json:"attempt"`
	Uncertain string   `json:"uncertain"`
}

type Event struct {
	At     time.Time `json:"at"`
	Action string    `json:"action"`
	Text   string    `json:"text,omitempty"`
}

type Review struct {
	ID           int                    `json:"id"`
	Title        string                 `json:"title"`
	State        string                 `json:"state"`
	Issue        int                    `json:"issue,omitempty"`
	Undo         int                    `json:"undo,omitempty"`
	Files        []Change               `json:"files,omitempty"`
	Commit       string                 `json:"commit,omitempty"`
	Release      string                 `json:"release,omitempty"`
	DeletedModes map[string]os.FileMode `json:"deletedModes,omitempty"`
	Recipients   []string               `json:"recipients,omitempty"`
	History      []Event                `json:"history"`
}

func (p *Review) record(action, note string) {
	p.History = append(p.History, Event{time.Now().UTC(), action, note})
}

type Journal struct {
	Attempt string        `json:"attempt,omitempty"`
	Source  string        `json:"source,omitempty"`
	Test    string        `json:"test,omitempty"`
	Live    string        `json:"live,omitempty"`
	Target  string        `json:"target,omitempty"`
	Next    string        `json:"next"`
	ID      int           `json:"id"`
	Modes   []os.FileMode `json:"modes"`
	// The confirmed prefix still subject to rollback. Older journals may
	// lack this boundary. InFlight covers only the file directly after it.
	Completed *int `json:"completed,omitempty"`
	InFlight  bool `json:"inFlight,omitempty"`
}

type Board struct {
	Settled string    `json:"settled,omitempty"`
	Items   []*Review `json:"items"`
	Head    string    `json:"head,omitempty"`
	Pending *Journal  `json:"pending,omitempty"`
}

type Reply struct {
	*Board
	Sealed   int       `json:"sealed,omitempty"`
	Delivery *Delivery `json:"delivery,omitempty"`
	File     *Change   `json:"file,omitempty"`
	Files    []Change  `json:"files,omitempty"`
	Diff     string    `json:"diff,omitempty"`
	Edits    []Edit    `json:"edits,omitempty"`
	Warning  string    `json:"warning,omitempty"`
}

type Service struct {
	mu            sync.Mutex
	LocalID       protocol.DeviceID
	ReadIndex     func(context.Context, string, protocol.DeviceID, []string) ([]protocol.FileInfo, string, error)
	History       *History
	Data          string
	Config        config.Wrapper
	Ready         func(string) error
	PrepareRehash func(string, []string) error
	Rehash        func(string, []string) error
}

func recipients(f config.FolderConfiguration) []string {
	var ids []string
	for _, id := range f.DeviceIDs() {
		ids = append(ids, id.String())
	}
	slices.Sort(ids)
	return ids
}

type project struct {
	holds          *releaseHolds
	prepareRehash  func(string, []string) error
	rehash         func(string, []string) error
	repo           repository
	file           string
	cfg            config.Wrapper
	from, to       config.FolderConfiguration
	source, target string
	progressKey    string
	*Board
}

func realPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

func overlaps(a, b string) bool {
	sep := string(filepath.Separator)
	a = fs.UnicodeLowercaseNormalized(strings.TrimSuffix(filepath.Clean(a), sep) + sep)
	b = fs.UnicodeLowercaseNormalized(strings.TrimSuffix(filepath.Clean(b), sep) + sep)
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}

func sharePath(f config.FolderConfiguration) string {
	root := f.Filesystem().URI()
	if resolved, err := realPath(root); err == nil {
		return resolved
	}
	return root
}

func checkReleaseLayout(folders map[string]config.FolderConfiguration, home, live, target string) error {
	for id, f := range folders {
		if f.FilesystemType != config.FilesystemTypeBasic {
			continue
		}
		root := sharePath(f)
		if overlaps(root, home) || (id != live && overlaps(root, target)) {
			return errors.New("Release and Git storage must be separate from all other sync folders")
		}
	}
	return nil
}

func (s *Service) project(q Request) (*project, error) {
	folders := s.Config.Folders()
	from, ok := folders[q.Test]
	to, ok2 := folders[q.Live]
	if !ok || !ok2 || q.Test == q.Live || from.FilesystemType != config.FilesystemTypeBasic || to.FilesystemType != config.FilesystemTypeBasic || from.Type == config.FolderTypeReceiveEncrypted || to.Type != config.FolderTypeSendOnly {
		return nil, errors.New("Select a test folder and a separate send-only release folder")
	}
	b, err := realPath(to.Filesystem().URI())
	if err != nil {
		return nil, err
	}
	data, err := realPath(s.Data)
	if err != nil {
		return nil, err
	}
	a, sourceErr := realPath(from.Filesystem().URI())
	key := reviewKey(q.Test, a, q.Live, b)
	if sourceErr != nil {
		// Only a known pending release can be opened without its source.
		// Never look up an unrelated archive by folder ID alone.
		if s.History == nil || (q.Action != "list" && q.Action != "recover") {
			return nil, sourceErr
		}
		key = s.History.holds.recoveryKey(q.Test, q.Live, b)
		if key == "" {
			return nil, sourceErr
		}
	} else if overlaps(a, b) {
		return nil, errors.New("Test and release folders must not overlap")
	}
	home := filepath.Join(data, "starlit-reviews")
	if info, e := os.Lstat(home); e == nil && !info.IsDir() {
		return nil, errors.New("Invalid Git storage directory")
	}
	if err := checkReleaseLayout(folders, home, q.Live, b); err != nil {
		return nil, err
	}
	binary, err := exec.LookPath("git")
	if err != nil {
		return nil, errors.New("Git is required on this device. Install Git and restart Starlit Sync.")
	}
	dir := filepath.Join(home, key)
	p := &project{repo: repository{filepath.Join(dir, "archive.git"), binary}, file: filepath.Join(dir, "reviews.json"), cfg: s.Config, from: from, to: to, source: a, target: b, Board: &Board{Items: []*Review{}}}
	p.rehash = s.Rehash
	p.prepareRehash = s.PrepareRehash
	if s.History != nil {
		p.holds = &s.History.holds
	}
	for _, name := range []string{dir, p.repo.dir} {
		if info, e := os.Lstat(name); e == nil && !info.IsDir() {
			return nil, errors.New("Invalid local archive")
		}
	}
	if info, e := os.Lstat(p.file); e == nil && !info.Mode().IsRegular() {
		return nil, errors.New("Invalid local archive")
	}
	raw, err := os.ReadFile(p.file)
	if err == nil {
		err = json.Unmarshal(raw, p.Board)
		if err == nil {
			if p.Items == nil {
				return nil, errors.New("Invalid local archive")
			}
			for i, item := range p.Items {
				if item == nil || item.ID != i+1 || len(item.History) == 0 {
					return nil, errors.New("Invalid local archive")
				}
			}
		}
	} else if errors.Is(err, os.ErrNotExist) {
		if _, e := os.Lstat(p.progressFile()); !errors.Is(e, os.ErrNotExist) {
			return nil, errProgress
		}
		err = nil
	}
	if err != nil {
		return nil, err
	}
	if sourceErr != nil {
		if p.Pending == nil || p.Pending.Attempt == "" || p.Pending.Test != q.Test || p.Pending.Live != q.Live ||
			p.Pending.Target != b || !filepath.IsAbs(p.Pending.Source) || overlaps(p.Pending.Source, b) ||
			reviewKey(q.Test, p.Pending.Source, q.Live, b) != key {
			return nil, sourceErr
		}
		p.source = p.Pending.Source
	}
	if p.Pending != nil && p.Pending.Attempt != "" {
		if err := p.readProgress(); err != nil {
			return nil, err
		}
	} else if p.Pending != nil {
		if _, e := os.Lstat(p.progressFile()); !errors.Is(e, os.ErrNotExist) || p.Pending.InFlight || p.Pending.Source != "" {
			return nil, errProgress
		}
	}
	if p.Pending == nil && unresolvedCursor(p.progressFile(), p.Settled) {
		return nil, errProgress
	}
	if p.Pending == nil && p.holds != nil && p.holds.held(key) {
		return nil, errors.New("Recovery journal is unavailable. Keep the release folder paused.")
	}
	return p, nil
}

func saveReviewFile(path string, payload []byte) error {
	f, err := osutil.CreateAtomic(path)
	if err != nil {
		return err
	}
	if _, err = f.Write(payload); err != nil {
		f.Close()
		return err
	}
	if err = f.CloseSynced(); err != nil {
		// AtomicWriter can report a permission error after the rename.
		// Rolling back an already-committed board would split it from Git.
		actual, readErr := os.ReadFile(path)
		if readErr != nil || !bytes.Equal(actual, payload) {
			return err
		}
	}
	return nil
}

func (p *project) save() error {
	payload, err := json.Marshal(p.Board)
	if err != nil {
		return err
	}
	if err = saveReviewFile(p.file, payload); err != nil {
		return err
	}
	if p.holds != nil {
		var pair heldPair
		if p.Pending != nil {
			pair = heldPair{p.from.ID, p.to.ID, p.target}
		}
		p.holds.set(filepath.Base(filepath.Dir(p.file)), pair)
	}
	return nil
}

func (p *project) get(id int) *Review {
	if id < 1 || id > len(p.Items) {
		return nil
	}
	return p.Items[id-1]
}

func (p *project) open() (pair, error) {
	a, err := openFolder(p.from, p.source)
	if err != nil {
		return pair{}, err
	}
	b, err := openFolder(p.to, p.target)
	if err != nil {
		a.root.Close()
		return pair{}, err
	}
	return pair{a, b}, nil
}

func (v pair) close() {
	if v.test.root != nil {
		v.test.root.Close()
	}
	v.live.root.Close()
}

func (v pair) batchAllowed(path string) bool {
	return v.live.allowed(path) && (v.test.root == nil || v.test.allowed(path))
}

func (s *Service) Run(ctx context.Context, q Request) (Reply, error) {
	if !s.mu.TryLock() {
		return Reply{}, errors.New("Another review operation is running. Retry shortly.")
	}
	defer s.mu.Unlock()
	q.Title = strings.TrimSpace(q.Title)
	q.Note = strings.TrimSpace(q.Note)
	if len(q.Title) > 240 || len(q.Note) > 4000 {
		return Reply{}, errors.New("Title or comment too long")
	}
	p, err := s.project(q)
	if err != nil {
		return Reply{}, err
	}
	res := Reply{Board: p.Board}
	if q.Action == "list" {
		return res, nil
	}
	if p.Pending != nil && q.Action != "recover" {
		return res, errors.New("Recover the interrupted release first")
	}
	item := p.get(q.ID)
	if q.Action == "delivery" {
		if item == nil || item.State != "published" || item.Release == "" || q.Commit != item.Release || q.Revision != len(item.History) {
			return Reply{}, errors.New("Review changed. Refresh and inspect it again.")
		}
		// No board replay or Git mutation on a delivery check.
		status, err := s.delivery(ctx, p, item)
		return Reply{Delivery: status}, err
	}
	// A commit survives hold/reapprove and close/reopen cycles. Bind every
	// decision to the exact history shown to the caller as well as the bytes.
	switch q.Action {
	case "approve", "hold", "close", "reopen", "comment", "publish", "rollback", "recover", "seal":
		if item == nil || q.Revision != len(item.History) || (len(item.Files) > 0 && item.Commit == "") {
			return res, errors.New("Review changed. Refresh and inspect it again.")
		}
		expected := item.Commit
		if q.Action == "seal" {
			expected = item.Release
		}
		if q.Action == "recover" {
			if p.Pending == nil || p.Pending.Next == "" {
				return res, errors.New("Confirm the interrupted release folder")
			}
			expected = p.Pending.Next
		}
		if q.Commit != expected {
			return res, errors.New("Review changed. Refresh and inspect it again.")
		}
	case "preview":
		if q.ID != 0 && (item == nil || item.Commit != q.Commit || q.Revision != len(item.History)) {
			return res, errors.New("Review changed. Refresh and inspect it again.")
		}
	}
	if p.Head != "" || p.Pending != nil || slices.ContainsFunc(p.Items, func(i *Review) bool { return i != nil && i.Commit != "" }) {
		if info, e := os.Lstat(filepath.Join(p.repo.dir, "HEAD")); e != nil || !info.Mode().IsRegular() {
			return res, errors.New("Review archive is unavailable")
		}
	} else if err = p.repo.init(ctx); err != nil {
		return res, err
	}
	if q.Action == "recover" {
		if p.Pending == nil || q.ID != p.Pending.ID || q.Confirm != q.Live {
			return res, errors.New("Confirm the interrupted release folder")
		}
		if q.Attempt != p.Pending.Attempt || q.Uncertain != p.uncertainPath() {
			return res, errors.New("Review changed. Refresh and inspect it again.")
		}
		res.Warning, err = p.recover(ctx, nil)
		return res, err
	}
	switch q.Action {
	case "seal":
		if q.Confirm != p.to.ID || item.State != "published" || p.Head == "" || item.Release != p.Head || p.to.Paused {
			return res, errors.New("Confirm the latest published review and the staging folder.")
		}
		res.Sealed, err = s.seal(ctx, p, item)
	case "issue", "create", "rollback":
		err = p.create(ctx, q, item)
	case "comment", "close", "reopen", "approve", "hold":
		err = p.transition(ctx, item, q)
	case "compare", "preview":
		if item != nil && q.Action == "preview" {
			res.Diff, err = p.preview(ctx, item, q.Path)
			break
		}
		if q.ID != 0 {
			return res, errors.New("Unknown review")
		}
		v, e := p.open()
		if e != nil {
			return res, e
		}
		defer v.close()
		if q.Action == "compare" {
			res.Files, err = v.compare(ctx, q.Prefix)
		} else {
			if len(q.Files) != 1 {
				return res, errors.New("Select one file")
			}
			q.Files = slices.Clone(q.Files)
			blobs, e := v.selectFiles(q.Files)
			if e != nil {
				return res, e
			}
			if q.Files[0].Lines == nil {
				res.Edits, err = p.repo.edits(ctx, blobs[0], q.Files[0].Path)
			} else {
				err = p.repo.prepareLines(ctx, q.Files, blobs)
			}
			if err == nil {
				res.Diff, err = p.repo.diff(ctx, blobs[0])
				// Return only the result metadata, without echoing thousands of edit IDs.
				c := q.Files[0]
				res.File = &Change{Path: c.Path, Before: c.Before, After: c.After, OldSize: c.OldSize, Size: c.Size}
			}
		}
	case "publish":
		if item == nil || item.State != "approved" || q.Confirm != p.to.ID || p.from.Paused || p.to.Paused {
			return res, errors.New("Confirm an approved review with both folders running")
		}
		for _, file := range item.Files {
			if file.After == "" && !q.Deletes {
				return res, errors.New("Confirm deletions explicitly")
			}
		}
		res.Warning, err = p.publish(ctx, item, s.Ready)
	default:
		err = errors.New("Unknown review action")
	}
	return res, err
}

func (p *project) transition(ctx context.Context, item *Review, q Request) error {
	if item == nil {
		return errors.New("Unknown review or issue")
	}
	switch {
	case q.Action == "comment" && q.Note != "":
	case q.Action == "close" && (item.State == "open" || item.State == "approved"):
		item.State = "closed"
	case q.Action == "reopen" && item.State == "closed":
		if item.Undo != 0 {
			if err := p.checkRevert(ctx, p.get(item.Undo), item); err != nil {
				return err
			}
		}
		item.State = "open"
	case q.Action == "hold" && item.State == "approved":
		item.State = "open"
	case q.Action == "approve" && item.State == "open" && len(item.Files) > 0:
		if _, err := p.preflight(ctx, item, false); err != nil {
			return err
		}
		// Re-read the configuration after potentially slow Git and disk I/O.
		guard := new(releaseGuard)
		cfg := p.cfg.Subscribe(guard)
		defer p.cfg.Unsubscribe(guard)
		from, _, sourceOK := cfg.Folder(p.from.ID)
		to, _, targetOK := cfg.Folder(p.to.ID)
		if !sourceOK || !targetOK || !sameFolder(from, p.from) || !sameFolder(to, p.to) {
			return errors.New("Release folder configuration changed")
		}
		item.State = "approved"
	default:
		return errors.New("Invalid review transition")
	}
	item.record(q.Action, q.Note)
	return p.save()
}

func (p *project) create(ctx context.Context, q Request, original *Review) error {
	if q.Issue != 0 {
		issue := p.get(q.Issue)
		if issue == nil || len(issue.Files) != 0 {
			return errors.New("Unknown issue")
		}
	}
	item := &Review{ID: len(p.Items) + 1, Title: q.Title, State: "open", Issue: q.Issue}
	if q.Action == "rollback" {
		if err := p.verifyHead(ctx); err != nil {
			return err
		}
		if err := p.checkRevert(ctx, original, item); err != nil {
			return err
		}
		item.Undo = original.ID
		item.Title = fmt.Sprintf("Revert #%d · %s", original.ID, original.Title)
	}
	if item.Title == "" {
		return errors.New("Enter a title")
	}
	if q.Action != "issue" {
		item.Recipients = recipients(p.to)
		v, err := p.open()
		if err != nil {
			return err
		}
		defer v.close()
		var data []contents
		if item.Undo == 0 {
			item.Files = slices.Clone(q.Files)
			data, err = v.selectFiles(item.Files)
			if err == nil {
				err = p.repo.prepareLines(ctx, item.Files, data)
			}
		} else {
			for _, c := range original.Files {
				item.Files = append(item.Files, Change{Path: c.Path, Before: c.After, After: c.Before, OldSize: c.Size, Size: c.OldSize})
			}
			// Read the actual release and its first parent, even for a partial PR.
			data, err = p.repo.reviewBlobs(ctx, original.Release, original.Files, true)
			if err == nil {
				scratch := make([]byte, 64<<10)
				for i, c := range item.Files {
					if err := ctx.Err(); err != nil {
						return err
					}
					if !v.allowed(c.Path) {
						return stale(c.Path)
					}
					_, actual, _, e := v.live.readInto(c.Path, maxBatch, scratch, false)
					if e != nil || actual != c.Before {
						return stale(c.Path)
					}
					data[i] = contents{data[i].after, data[i].before}
				}
			}
		}
		if err != nil {
			return err
		}
		if err := v.checkConflicts(ctx, item); err != nil {
			return err
		}
		reuse := 0
		if item.Undo != 0 {
			reuse = len(original.Release)
		}
		item.Commit, err = p.repo.snapshot(ctx, item, data, "", false, reuse)
		if err != nil {
			return err
		}
	}
	item.record(q.Action, q.Note)
	p.Items = append(p.Items, item)
	return p.save()
}

func (p *project) preview(ctx context.Context, item *Review, path string) (string, error) {
	for _, c := range item.Files {
		if c.Path == path {
			data, err := p.repo.reviewBlobs(ctx, item.Commit, []Change{c}, true)
			if err != nil {
				return "", err
			}
			return p.repo.diff(ctx, data[0])
		}
	}
	return "", errors.New("File not in review")
}
