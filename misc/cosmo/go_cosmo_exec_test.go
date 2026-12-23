// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRunMainUsage(t *testing.T) {
	if code, err := runMain([]string{"go_cosmo_exec"}, func(string) string { return "" }); code != 1 || err == nil {
		t.Fatalf("runMain usage = (%d, %v), want (1, error)", code, err)
	}
}

func TestRunMainExternalRunner(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test helper is a POSIX shell script")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "args")
	helper := filepath.Join(dir, "runner")
	contents := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' \"$@\" > %q\nexit 23\n", log)
	if err := os.WriteFile(helper, []byte(contents), 0o755); err != nil {
		t.Fatal(err)
	}

	getenv := func(key string) string {
		if key == externalRunnerEnv {
			return helper
		}
		return ""
	}
	code, err := runMain([]string{"go_cosmo_exec", "test.com", "alpha", "beta"}, getenv)
	if err != nil || code != 23 {
		t.Fatalf("runMain = (%d, %v), want (23, nil)", code, err)
	}
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if want := "test.com\nalpha\nbeta\n"; string(got) != want {
		t.Fatalf("runner args = %q, want %q", got, want)
	}
}

func TestRunMainShellFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fallback requires POSIX exec semantics")
	}
	target := filepath.Join(t.TempDir(), "ape-script")
	if err := os.WriteFile(target, []byte("exit 19\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, err := runMain([]string{"go_cosmo_exec", target}, func(string) string { return "" })
	if err != nil || code != 19 {
		t.Fatalf("runMain shell fallback = (%d, %v), want (19, nil)", code, err)
	}
}
