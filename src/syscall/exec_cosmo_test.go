// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall_test

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCosmoForkExec(t *testing.T) {
	if os.Getenv("GO_WANT_COSMO_PROCESS_HELPER") == "1" {
		if len(os.Args) == 0 || os.Args[len(os.Args)-1] != "child-argv" {
			os.Exit(1)
		}
		if os.Getenv("COSMO_CHILD_ENV") != "child-env" {
			os.Exit(2)
		}
		in, err := io.ReadAll(os.Stdin)
		if err != nil || string(in) != "child-stdin\n" {
			os.Exit(3)
		}
		os.Stdout.WriteString("child-stdout-ok\n")
		os.Stderr.WriteString("child-stderr-ok\n")
		os.Exit(23)
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestCosmoForkExec$", "--", "child-argv")
	cmd.Env = append(os.Environ(),
		"GO_WANT_COSMO_PROCESS_HELPER=1",
		"COSMO_CHILD_ENV=child-env",
	)
	cmd.Stdin = bytes.NewBufferString("child-stdin\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("child error = %v, want *exec.ExitError", err)
	}
	if code := exitErr.ExitCode(); code != 23 {
		t.Errorf("child exit code = %d, want 23", code)
	}
	if got := stdout.String(); got != "child-stdout-ok\n" {
		t.Errorf("child stdout = %q", got)
	}
	if got := stderr.String(); got != "child-stderr-ok\n" {
		t.Errorf("child stderr = %q", got)
	}

	missing := filepath.Join(t.TempDir(), "missing")
	if err := exec.Command(missing).Run(); err == nil {
		t.Errorf("starting nonexistent executable %q succeeded", missing)
	}
}
