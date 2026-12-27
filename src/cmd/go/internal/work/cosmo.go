// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package work

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"cmd/go/internal/base"
	"cmd/go/internal/cfg"
	"cmd/go/internal/load"
)

// Two-architecture cosmo executables
//
// With GOOS=cosmo and no GOARCH chosen by the user, go build, go install,
// and go test -c write executables that contain both amd64 and arm64 code.
//
// The target architecture is global to a go command: it affects which files
// and packages are loaded, build tags, tool flags, and action IDs. So rather
// than building for two architectures at once, the go command first runs itself
// with the same arguments and GOARCH=arm64. That command writes nothing but an
// ELF file for each executable, into a temporary directory. The original
// command then builds for amd64 as usual, and its link step (link -apeadd)
// adds the arm64 ELF file to the executable that it writes.

// PrepareCosmoFat arranges for the executables with the given import paths
// to contain both cosmo architectures, by building their arm64 halves.
// It must be called after loading packages and before running b's actions.
// The caller must set Internal.CosmoFat in the corresponding packages.
// If an arm64 half cannot be built, the go command exits before writing
// any executables.
func (b *Builder) PrepareCosmoFat(importPaths []string) {
	if len(importPaths) == 0 {
		return
	}
	if cfg.Goarch != "amd64" {
		// The amd64 command writes the executable, whatever the host is.
		cmd := cosmoCommand("amd64", "amd64")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		base.SetExitStatus(runCosmoCommand(cmd))
		if err := b.Close(); err != nil {
			base.Error(err)
		}
		base.Exit()
	}

	dir := b.cosmoArm64Dir()
	if !cfg.BuildN {
		if err := os.Mkdir(dir, 0777); err != nil {
			base.Fatal(err)
		}
	}
	// This command repeats what the arm64 one prints to standard output,
	// such as "no test files", so show that only if we are going to stop.
	var stdout bytes.Buffer
	cmd := cosmoCommand("arm64", dir)
	cmd.Stdout = &stdout
	if status := runCosmoCommand(cmd); status != 0 {
		os.Stdout.Write(stdout.Bytes())
		base.SetExitStatus(status)
		base.Errorf("go: building for cosmo/arm64 failed; to build for one architecture, set GOARCH")
		base.Exit()
	}
	if cfg.BuildN {
		return
	}
	for _, path := range importPaths {
		if _, err := os.Stat(cosmoELF(dir, path)); err != nil {
			base.Errorf("go: %s is an executable for cosmo/amd64 but not for cosmo/arm64; to build for one architecture, set GOARCH", path)
		}
	}
	base.ExitIfErrors()
}

// prepareCosmoFat calls PrepareCosmoFat for the main packages in pkgs.
func (b *Builder) prepareCosmoFat(pkgs []*load.Package) {
	if !cfg.CosmoFat {
		return
	}
	var paths []string
	for _, p := range pkgs {
		if p.Name == "main" {
			p.Internal.CosmoFat = true
			paths = append(paths, p.ImportPath)
		}
	}
	b.PrepareCosmoFat(paths)
}

// cosmoCommand returns a command that repeats this go command for goarch.
// Any -C flag has already been applied and removed from os.Args.
func cosmoCommand(goarch, internal string) *exec.Cmd {
	exe, err := os.Executable()
	if err != nil {
		base.Fatal(err)
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	// Use the original environment, not one with settings such as CC
	// that this command filled in for its own architecture.
	cmd.Env = cfg.ToolEnv(append(slices.Clip(cfg.OrigEnv), "GOARCH="+goarch, cfg.CosmoEnv+"="+internal))
	cmd.Stderr = os.Stderr
	return cmd
}

// runCosmoCommand runs cmd and returns its exit status.
func runCosmoCommand(cmd *exec.Cmd) int {
	base.StartSigHandlers() // on interrupt, wait for cmd and clean up
	err := cmd.Run()
	if err == nil {
		return 0
	}
	if ee, ok := errors.AsType[*exec.ExitError](err); ok && ee.ExitCode() > 0 {
		return ee.ExitCode()
	}
	base.Errorf("go: building for cosmo: %v", err)
	return 1
}

// cosmoArm64Dir returns the directory for the arm64 ELF files that b links.
func (b *Builder) cosmoArm64Dir() string {
	return filepath.Join(b.WorkDir, "cosmo-arm64")
}

// cosmoELF returns the name in dir of the arm64 ELF file
// for the executable with the given import path.
func cosmoELF(dir, importPath string) string {
	return filepath.Join(dir, fmt.Sprintf("%x.elf", sha256.Sum256([]byte(importPath))))
}
