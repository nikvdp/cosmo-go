// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This program can be used as go_cosmo_GOARCH_exec by the Go tool.
// It runs Cosmopolitan executables directly when the host supports APE.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

const externalRunnerEnv = "GO_COSMO_EXEC"

func main() {
	code, err := runMain(os.Args, os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "go_cosmo_exec: %v\n", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func runMain(args []string, getenv func(string) string) (int, error) {
	if len(args) < 2 {
		return 1, errors.New("usage: go_cosmo_GOARCH_exec a.out [arguments...]")
	}

	target := args[1:]
	if runner := getenv(externalRunnerEnv); runner != "" {
		return run(append([]string{runner}, target...))
	}

	code, err := run(target)
	if !errors.Is(err, syscall.ENOEXEC) {
		return code, err
	}

	// APE's normal POSIX fallback is its shell bootstrap. Some kernels
	// return ENOEXEC instead of recognizing the APE header directly.
	return run(append([]string{"sh"}, target...))
}

func run(args []string) (int, error) {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}
