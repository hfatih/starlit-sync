// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package api

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/syncthing/syncthing/lib/config"
	"github.com/syncthing/syncthing/lib/fs"
)

type starlitFile struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}
type starlitDirectory struct {
	Entries   []starlitFile `json:"entries"`
	Truncated bool          `json:"truncated"`
	Windows   bool          `json:"windows"`
}

// This endpoint is registered inside the existing authenticated, CSRF-protected
// REST router. It accepts a configured folder ID, never an arbitrary root path.
func (s *service) getStarlitFiles(w http.ResponseWriter, r *http.Request) {
	folder, ok := s.cfg.Folder(r.URL.Query().Get("folder"))
	if !ok {
		http.Error(w, "Folder not found", http.StatusNotFound)
		return
	}
	if folder.FilesystemType != config.FilesystemTypeBasic || folder.Type == config.FolderTypeReceiveEncrypted {
		http.Error(w, "Local browsing is unavailable for this folder type", http.StatusBadRequest)
		return
	}
	result, err := starlitReadDirectory(folder.Filesystem().URI(), r.URL.Query().Get("prefix"), folder.MarkerName)
	if err != nil {
		http.Error(w, "Cannot list this directory inside the selected folder", http.StatusBadRequest)
		return
	}
	sendJSON(w, result)
}

func starlitReadDirectory(rootPath, prefix string, markers ...string) (starlitDirectory, error) {
	result := starlitDirectory{Entries: []starlitFile{}, Windows: runtime.GOOS == "windows"}
	internal := func(name string) bool {
		if fs.IsInternal(name) || fs.IsTemporary(fs.UnicodeLowercaseNormalized(name)) {
			return true
		}
		for _, marker := range markers {
			if marker != "" && strings.EqualFold(name, marker) {
				return true
			}
		}
		return false
	}
	if prefix == "" {
		prefix = "."
	}
	if !filepath.IsLocal(prefix) || strings.Contains(prefix, `\`) {
		return result, errors.New("invalid relative path")
	}
	for _, part := range strings.Split(prefix, "/") {
		if part == ".." || part == "" || (part == "." && prefix != ".") || internal(part) {
			return result, errors.New("invalid path component")
		}
	}
	// os.Root enforces containment even if a symlink changes during the request.
	root, err := os.OpenRoot(rootPath + string(os.PathSeparator))
	if err != nil {
		return result, err
	}
	defer root.Close()
	// OpenRoot checks the type after opening on Unix and can block on a FIFO.
	// O_DIRECTORY rejects non-directories atomically; os.Root still confines links.
	dir, err := root.OpenFile(prefix, os.O_RDONLY|starlitDirectoryFlags, 0)
	if err != nil {
		return result, err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return result, err
	}
	if !info.IsDir() {
		return result, errors.New("not a directory")
	}
	// Bound both memory use and response size; do not recurse or read contents.
	const limit = 1000
	for !result.Truncated {
		entries, err := dir.ReadDir(limit + 1 - len(result.Entries))
		if err != nil && !errors.Is(err, io.EOF) {
			return result, err
		}
		if len(entries) == 0 {
			break
		}
		for _, entry := range entries {
			if internal(entry.Name()) {
				continue
			}
			if len(result.Entries) == limit {
				result.Truncated = true
				break
			}
			kind := "file"
			if entry.IsDir() {
				kind = "directory"
			}
			if entry.Type()&os.ModeSymlink != 0 {
				kind = "symlink"
			}
			item := starlitFile{Name: entry.Name(), Type: kind}
			if kind == "file" {
				if info, err := entry.Info(); err == nil {
					item.Size = info.Size()
				}
			}
			result.Entries = append(result.Entries, item)
		}
	}
	slices.SortFunc(result.Entries, func(a, b starlitFile) int {
		if (a.Type == "directory") != (b.Type == "directory") {
			if a.Type == "directory" {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return result, nil
}
