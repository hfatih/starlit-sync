// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/syncthing/syncthing/lib/fs"
)

func inverseOf(request, original *Review) bool {
	if original == nil || original.State != "published" || len(request.Files) != len(original.Files) {
		return false
	}
	for i, c := range original.Files {
		inverse := request.Files[i]
		if inverse.Path != c.Path || inverse.Before != c.After || inverse.After != c.Before ||
			inverse.OldSize != c.Size || inverse.Size != c.OldSize {
			return false
		}
	}
	return true
}

// Check on creation, reopening, approval and publication. A successful
// revert is itself a release and can be undone through its own request.
func (p *project) checkRevert(ctx context.Context, original, request *Review) error {
	if original == nil || original.State != "published" || len(original.Files) == 0 || original.Release == "" {
		return errors.New("Only published reviews can be reverted")
	}
	if !slices.Equal(original.Recipients, recipients(p.to)) {
		return errors.New("Restore the original release devices before reverting")
	}
	for _, other := range p.Items {
		if other.Undo == original.ID && other.ID != request.ID && other.State != "closed" {
			return fmt.Errorf("A revert request already exists: #%d", other.ID)
		}
	}
	if request.Undo != 0 && !inverseOf(request, original) {
		return errSnapshot
	}
	if p.Head == original.Release {
		return nil
	}
	// PR numbers describe creation order. Only the first-parent chain gives
	// publication order, even when a later release restored identical bytes.
	// Walk commit IDs once for the entire set, without loading file contents.
	if p.Head == "" {
		return errors.New("Release history and the review board do not match")
	}
	log, err := p.repo.run(ctx, nil, "rev-list", "--first-parent", "--merges", "refs/heads/live")
	if err != nil {
		return err
	}
	affected := make(map[string]bool, len(original.Files))
	for _, c := range original.Files {
		affected[fs.UnicodeLowercaseNormalized(c.Path)] = true
	}
	published := make(map[string]*Review)
	for _, item := range p.Items {
		if item.State == "published" {
			published[item.Release] = item
		}
	}
	// Walk newest first. An explicit inverse cancels only its own release.
	// Undoing that inverse makes the initial release count again.
	cancelled := make(map[int]bool)
	first := true
	for id := range strings.SplitSeq(string(log), "\n") {
		if first && id != p.Head {
			break
		}
		first = false
		if id == original.Release && len(cancelled) == 0 {
			return nil
		}
		item := published[id]
		if item == nil || id == "" || id == original.Release {
			break
		}
		if cancelled[item.ID] {
			delete(cancelled, item.ID)
			continue
		}
		for _, c := range item.Files {
			if affected[fs.UnicodeLowercaseNormalized(c.Path)] {
				if item.Undo != 0 && inverseOf(item, p.get(item.Undo)) && !cancelled[item.Undo] {
					cancelled[item.Undo] = true
					break
				}
				return fmt.Errorf("A later release changed this file: #%d · %s", item.ID, c.Path)
			}
		}
	}
	return errors.New("Release history and the review board do not match")
}
