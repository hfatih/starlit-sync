//go:build unix

// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package api

import "syscall"

const starlitDirectoryFlags = syscall.O_DIRECTORY | syscall.O_NONBLOCK
