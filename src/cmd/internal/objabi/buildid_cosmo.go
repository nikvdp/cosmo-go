// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objabi

import (
	"cmd/internal/buildid"
	"fmt"
	"os"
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
