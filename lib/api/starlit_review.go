// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/syncthing/syncthing/lib/locations"
	"github.com/syncthing/syncthing/lib/protocol"
	"github.com/syncthing/syncthing/lib/starlitgit"
)

func (s *service) starlitReady(id string) error {
	state, _, err := s.model.State(id)
	if err != nil || state != "idle" {
		return errors.New("Wait for the folder to finish syncing")
	}
	if issues, err := s.model.FolderErrors(id); err != nil || len(issues) > 0 {
		return errors.New("Resolve folder errors first")
	}
	progress, err := s.model.Completion(s.id, id)
	if err != nil || progress.NeedItems != 0 || progress.NeedDeletes != 0 {
		return errors.New("Wait for the folder to finish syncing")
	}
	return nil
}

type localGitSync interface {
	ApplyLocalChange(context.Context, string, string, func() error) (bool, error)
	PrepareLocalRehash(string, []string) error
	RehashLocalChanges(string, []string) error
	ReleaseIndex(context.Context, string, protocol.DeviceID, []string) ([]protocol.FileInfo, string, error)
}

func (s *service) starlitHistory(ctx context.Context, q starlitgit.HistoryRequest) (starlitgit.HistoryReply, error) {
	if q.Action != "restore" {
		return s.history.Run(ctx, q)
	}
	if err := s.starlitReady(q.Test); err != nil {
		return starlitgit.HistoryReply{}, err
	}
	syncer, ok := s.model.(localGitSync)
	if !ok {
		return starlitgit.HistoryReply{}, errors.New("Sync worker is unavailable")
	}
	return s.history.RunWithSync(ctx, q, func(write func() error) (bool, error) {
		return syncer.ApplyLocalChange(ctx, q.Test, q.Path, func() error {
			if err := s.starlitReady(q.Test); err != nil {
				return err
			}
			return write()
		})
	})
}

func (s *service) starlitReviewHandler() http.HandlerFunc {
	reviews := starlitgit.Service{Data: locations.GetBaseDir(locations.DataBaseDir), Config: s.cfg, History: s.history, Ready: s.starlitReady}
	if syncer, ok := s.model.(localGitSync); ok {
		reviews.LocalID = s.id
		reviews.ReadIndex = syncer.ReleaseIndex
		reviews.PrepareRehash = syncer.PrepareLocalRehash
		reviews.Rehash = syncer.RehashLocalChanges
	}
	return localGitHandler(s, reviews.Run, func(q starlitgit.Request) bool {
		// Serialize board writes across GUI handler restarts, folder restores
		// and edits to ignore rules, including approval and revert creation.
		return q.Action != "list" && q.Action != "compare" && q.Action != "preview" && q.Action != "delivery"
	})
}

func (s *service) lockLocalChanges(w http.ResponseWriter) bool {
	if s.starlitWrites.TryLock() {
		return true
	}
	http.Error(w, "Another review or sync operation is running. Retry shortly.", http.StatusConflict)
	return false
}

// Acquire before acknowledging the asynchronous action, and hold until the
// worker is done. A queued override or revert must not race a later Git write.
func (s *service) runFolderAction(w http.ResponseWriter, fn func()) {
	if !s.lockLocalChanges(w) {
		return
	}
	go func() {
		defer s.starlitWrites.Unlock()
		fn()
	}()
}

func localGitHandler[Q, R any](s *service, run func(context.Context, Q) (R, error), writes func(Q) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "JSON required", http.StatusUnsupportedMediaType)
			return
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		dec.DisallowUnknownFields()
		var q Q
		if dec.Decode(&q) != nil || dec.Decode(new(any)) != io.EOF {
			http.Error(w, "Invalid review request", http.StatusBadRequest)
			return
		}
		// A restore must not change the test source during a release or recovery.
		if writes(q) {
			if !s.lockLocalChanges(w) {
				return
			}
			defer s.starlitWrites.Unlock()
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		defer cancel()
		res, err := run(ctx, q)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		sendJSON(w, res)
	}
}
