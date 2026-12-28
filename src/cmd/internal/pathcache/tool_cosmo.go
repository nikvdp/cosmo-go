// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package pathcache

import (
	"cmd/internal/par"
	"internal/syscall/unix"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var tools par.ErrCache[string, string]
var toolDir = sync.OnceValues(func() (string, error) {
	return os.MkdirTemp("", "go-tools-")
})

// Tool returns a runnable path for an embedded command. Windows posix_spawn
// uses vfork, where Cosmopolitan cannot open a ZIP executable. Copy only the
// requested tools, once per process, keeping the names for response files.
func Tool(path string, atExit func(func())) (string, error) {
	if !unix.HostIsWindows() || !strings.HasPrefix(path, "/zip/") {
		return path, nil
	}
	return tools.Do(path, func() (string, error) {
		src, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer src.Close()
		dir, err := toolDir()
		if err != nil {
			return "", err
		}
		registerCleanup.Do(func() { atExit(func() { os.RemoveAll(dir) }) })
		name := filepath.Join(dir, filepath.Base(path)+".exe")
		dst, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
		if err != nil {
			return "", err
		}
		_, err = io.Copy(dst, src)
		if closeErr := dst.Close(); err == nil {
			err = closeErr
		}
		return name, err
	})
}

var registerCleanup sync.Once
