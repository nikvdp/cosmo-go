// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package objabi

import (
	"cmd/internal/buildid"
	"fmt"
	"os"
	"runtime/debug"
	"strings"
)

func toolBuildID() (string, error) {
	if buildID != "" {
		return buildID, nil
	}
	// Mandatory external linking leaves the Go build ID in the executable's
	// note instead of injecting this variable. Read the tool that actually ran,
	// not the nominal path that a -toolexec wrapper might have replaced.
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	id, err := buildid.ReadFile(exe)
	if err != nil {
		return "", err
	}
	if id == "" {
		return "", fmt.Errorf("no Go build ID in %s", exe)
	}
	return id, nil
}

// ZIP-backed execution may expose a descriptor path as argv[0]. Use the
// executed tool's linked package identity, not a name supplied by its caller.
func toolName(fallback string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return fallback
	}
	name, ok := strings.CutPrefix(info.Path, "cmd/")
	if !ok || name == "" || strings.Contains(name, "/") {
		return fallback
	}
	return name
}
