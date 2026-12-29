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

func (s *service) starlitHistory(ctx context.Context, q starlitgit.HistoryRequest) (starlitgit.HistoryReply, error) {
	if q.Action != "restore" {
		return s.history.Run(ctx, q)
	}
	if err := s.starlitReady(q.Test); err != nil {
		return starlitgit.HistoryReply{}, err
	}
	res, err := s.history.Run(ctx, q)
	if err != nil {
		return res, err
	}
	// Watchers and periodic rescans may both be disabled. The restore has
	// already committed locally, so a scan error must not prompt a second write.
	if err := s.model.ScanFolderSubdirs(q.Test, []string{q.Path}); err != nil {
		if res.Problem != "" {
			res.Problem = "Test file restored. Backup and sync scan failed."
		} else {
			res.Problem = "Test file restored. Rescan the test folder to update sync."
		}
	}
	return res, nil
}

func (s *service) starlitReviewHandler() http.HandlerFunc {
	reviews := starlitgit.Service{Data: locations.GetBaseDir(locations.DataBaseDir), Config: s.cfg, History: s.history, Ready: s.starlitReady}
	return localGitHandler(s, reviews.Run, func(q starlitgit.Request) bool {
		// Serialize board writes across GUI handler restarts, folder restores
		// and edits to ignore rules, including approval and revert creation.
		return q.Action != "list" && q.Action != "compare" && q.Action != "preview"
	})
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
			if !s.starlitWrites.TryLock() {
				http.Error(w, "Another review operation is running. Retry shortly.", http.StatusConflict)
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
