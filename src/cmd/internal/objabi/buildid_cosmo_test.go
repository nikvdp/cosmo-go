// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objabi

import (
	"cmd/internal/buildid"
	"os"
	"testing"
)

func TestToolBuildID(t *testing.T) {
	old := buildID
	defer func() { buildID = old }()

	buildID = "injected/tool/content"
	if id, err := toolBuildID(); id != buildID || err != nil {
		t.Fatalf("injected toolBuildID() = %q, %v", id, err)
	}

	buildID = ""
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	want, err := buildid.ReadFile(exe)
	if err != nil || want == "" {
		t.Fatalf("ReadFile(%q) = %q, %v", exe, want, err)
	}
	if id, err := toolBuildID(); err != nil || id != want {
		t.Fatalf("toolBuildID() = %q, %v, want %q", id, err, want)
	}
}

func TestToolName(t *testing.T) {
	// A package test executable is not a direct cmd/<tool> main package.
	// Its caller-supplied basename must remain the fallback.
	if name := toolName("manual-tool"); name != "manual-tool" {
		t.Fatalf("toolName(manual-tool) = %q", name)
	}
}
