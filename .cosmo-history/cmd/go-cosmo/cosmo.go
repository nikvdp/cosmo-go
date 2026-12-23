// Copyright 2026 The cosmo-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const cosmoNativeEnv = "COSMO_GO_NATIVE"

var cosmoTargets = [][2]string{
	{"linux", "amd64"}, {"linux", "arm64"},
	{"darwin", "amd64"}, {"darwin", "arm64"},
	{"windows", "amd64"}, {"windows", "arm64"},
	{"freebsd", "amd64"}, {"freebsd", "arm64"},
	{"openbsd", "amd64"}, {"openbsd", "arm64"},
	{"netbsd", "amd64"}, {"netbsd", "arm64"},
}

func runCosmoIfRequested() bool {
	if os.Getenv(cosmoNativeEnv) == "1" || os.Getenv("GOOS") != "cosmo" {
		return false
	}

	args := os.Args[1:]
	if len(args) == 2 && args[0] == "env" && args[1] == "GOOS" {
		fmt.Println("cosmo")
		return true
	}
	if len(args) == 3 && args[0] == "env" && args[1] == "-json" && args[2] == "GOOS" {
		fmt.Println("{\n\t\"GOOS\": \"cosmo\"\n}")
		return true
	}
	if len(args) == 0 || args[0] != "build" {
		cosmoFatal(errors.New("GOOS=cosmo supports go build and go env GOOS"))
	}
	if err := runCosmoBuild(args[1:]); err != nil {
		cosmoFatal(err)
	}
	return true
}

func cosmoFatal(err error) {
	fmt.Fprintf(os.Stderr, "go: %v\n", err)
	os.Exit(1)
}

func runCosmoBuild(args []string) error {
	buildArgs, output, err := cosmoBuildOutput(args)
	if err != nil {
		return err
	}
	if output == "" {
		output, err = cosmoDefaultOutput(buildArgs)
		if err != nil {
			return err
		}
	}
	if info, statErr := os.Stat(output); statErr == nil && info.IsDir() {
		name, nameErr := cosmoDefaultOutput(buildArgs)
		if nameErr != nil {
			return nameErr
		}
		output = filepath.Join(output, name)
	} else if strings.HasSuffix(output, string(os.PathSeparator)) {
		name, nameErr := cosmoDefaultOutput(buildArgs)
		if nameErr != nil {
			return nameErr
		}
		output = filepath.Join(output, name)
	}

	stage, err := os.MkdirTemp("", "go-cosmo-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	for _, target := range cosmoTargets {
		name := target[0] + "-" + target[1]
		childArgs := []string{"build", "-tags=cosmo", "-o", filepath.Join(stage, name)}
		childArgs = append(childArgs, buildArgs...)
		if err := runCosmoChild(target[0], target[1], childArgs); err != nil {
			return err
		}
	}

	executable, err := os.Executable()
	if err != nil {
		return err
	}
	packer := filepath.Join(filepath.Dir(executable), "cosmopack")
	cmd := exec.Command(packer, "-o", output, stage)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return commandError(packer, err)
	}
	return nil
}

func cosmoBuildOutput(args []string) ([]string, string, error) {
	clean := make([]string, 0, len(args))
	var output string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-o":
			if i+1 == len(args) {
				return nil, "", errors.New("flag needs an argument: -o")
			}
			i++
			output = args[i]
		case strings.HasPrefix(arg, "-o="):
			output = strings.TrimPrefix(arg, "-o=")
		default:
			clean = append(clean, arg)
		}
	}
	return clean, output, nil
}

type cosmoPackage struct {
	Name       string
	ImportPath string
	GoFiles    []string
}

var cosmoVersionElement = regexp.MustCompile(`^v[2-9][0-9]*$`)

func cosmoDefaultOutput(args []string) (string, error) {
	listArgs := []string{"list", "-json", "-tags=cosmo"}
	listArgs = append(listArgs, args...)
	cmd := exec.Command(os.Args[0], listArgs...)
	cmd.Env = cosmoChildEnv("linux", "amd64")
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	decoder := json.NewDecoder(stdout)
	var packages []cosmoPackage
	for {
		var pkg cosmoPackage
		err := decoder.Decode(&pkg)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			_ = cmd.Wait()
			return "", err
		}
		if pkg.Name == "main" {
			packages = append(packages, pkg)
		}
	}
	if err := cmd.Wait(); err != nil {
		return "", commandError("go list", err)
	}
	if len(packages) != 1 {
		return "", fmt.Errorf("go build requires exactly one main package for GOOS=cosmo; found %d", len(packages))
	}
	pkg := packages[0]
	if pkg.ImportPath == "command-line-arguments" {
		if len(pkg.GoFiles) == 0 {
			return "", errors.New("cannot determine output name")
		}
		return strings.TrimSuffix(filepath.Base(pkg.GoFiles[0]), ".go"), nil
	}
	path := strings.TrimSuffix(pkg.ImportPath, "/")
	name := filepath.Base(path)
	if cosmoVersionElement.MatchString(name) {
		name = filepath.Base(filepath.Dir(path))
	}
	return name, nil
}

func runCosmoChild(goos, goarch string, args []string) error {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = cosmoChildEnv(goos, goarch)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return commandError(goos+"/"+goarch, err)
	}
	return nil
}

func cosmoChildEnv(goos, goarch string) []string {
	drop := map[string]bool{
		"GOOS": true, "GOARCH": true, "CGO_ENABLED": true,
		cosmoNativeEnv: true, "GOTOOLCHAIN": true,
	}
	env := make([]string, 0, len(os.Environ())+5)
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !drop[name] {
			env = append(env, entry)
		}
	}
	return append(env,
		"GOOS="+goos,
		"GOARCH="+goarch,
		"CGO_ENABLED=0",
		cosmoNativeEnv+"=1",
		"GOTOOLCHAIN=local",
	)
}

func commandError(name string, err error) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return fmt.Errorf("%s failed with exit status %d", name, exitErr.ExitCode())
	}
	return fmt.Errorf("%s: %w", name, err)
}
