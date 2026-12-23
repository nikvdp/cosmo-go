// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"errors"
	_ "unsafe" // for linkname
)

func executable() (string, error) {
	// libc returns an empty name when it cannot trust the
	// information it has, such as in a set-user-ID program.
	// Its last resort is a copy of argv[0], which may be relative.
	path := getProgramExecutableName()
	if path == "" || path[0] != '/' {
		return "", errors.New("cannot determine executable path")
	}
	return path, nil
}

// Implemented in package syscall.
//
//go:linkname getProgramExecutableName syscall.getProgramExecutableName
func getProgramExecutableName() string
