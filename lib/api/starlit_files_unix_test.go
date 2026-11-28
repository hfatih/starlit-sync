//go:build linux || darwin

// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package api

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestStarlitLocalFilesRejectsFIFO(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "pipe")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { _, err := starlitReadDirectory(dir, "pipe"); finished <- err }()
	select {
	case err := <-finished:
		if err == nil {
			t.Fatal("accepted FIFO as directory")
		}
	case <-time.After(time.Second):
		// Release a blocked reader so a regression doesn't leak the goroutine.
		if writer, err := os.OpenFile(fifo, os.O_RDWR, 0600); err == nil {
			writer.Close()
		}
		t.Fatal("directory request blocked opening FIFO")
	}
}
