// Command cosmopack appends native Go payloads to a Cosmopolitan launcher.
package main

import (
	"archive/zip"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var payloads = [...]string{
	"linux-amd64",
	"linux-arm64",
	"darwin-amd64",
	"darwin-arm64",
	"windows-amd64",
	"windows-arm64",
	"freebsd-amd64",
	"freebsd-arm64",
	"openbsd-amd64",
	"openbsd-arm64",
	"netbsd-amd64",
	"netbsd-arm64",
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "cosmopack:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("cosmopack", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	output := flags.String("o", "", "output executable")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("usage: cosmopack -o OUTPUT DIR: %w", err)
	}
	if *output == "" || flags.NArg() != 1 {
		return errors.New("usage: cosmopack -o OUTPUT DIR")
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find cosmopack executable: %w", err)
	}
	launcherPath := filepath.Join(filepath.Dir(executable), "launcher.com")
	inputDir := flags.Arg(0)

	launcher, launcherInfo, err := openRegular(launcherPath)
	if err != nil {
		return fmt.Errorf("open launcher: %w", err)
	}
	defer launcher.Close()
	if launcherInfo.Mode().Perm()&0111 == 0 {
		return fmt.Errorf("launcher %q is not executable", launcherPath)
	}
	if zr, err := zip.NewReader(launcher, launcherInfo.Size()); err == nil {
		return fmt.Errorf("launcher %q already contains a ZIP archive with %d entries", launcherPath, len(zr.File))
	} else if !errors.Is(err, zip.ErrFormat) {
		return fmt.Errorf("inspect launcher: %w", err)
	}
	if _, err := launcher.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("rewind launcher: %w", err)
	}

	dirInfo, err := os.Lstat(inputDir)
	if err != nil {
		return fmt.Errorf("inspect payload directory: %w", err)
	}
	if !dirInfo.IsDir() {
		return fmt.Errorf("payload path %q is not a directory", inputDir)
	}

	outputPath, err := filepath.Abs(*output)
	if err != nil {
		return fmt.Errorf("resolve output path: %w", err)
	}
	launcherAbs, err := filepath.Abs(launcherPath)
	if err != nil {
		return fmt.Errorf("resolve launcher path: %w", err)
	}
	if outputPath == launcherAbs {
		return errors.New("output would overwrite launcher.com")
	}

	inputs := make([]*os.File, 0, len(payloads))
	defer func() {
		for _, input := range inputs {
			input.Close()
		}
	}()
	for _, name := range payloads {
		path := filepath.Join(inputDir, name)
		input, _, err := openRegular(path)
		if err != nil {
			return fmt.Errorf("open payload %s: %w", name, err)
		}
		inputAbs, err := filepath.Abs(path)
		if err != nil {
			input.Close()
			return fmt.Errorf("resolve payload %s: %w", name, err)
		}
		if outputPath == inputAbs {
			input.Close()
			return fmt.Errorf("output would overwrite payload %s", name)
		}
		inputs = append(inputs, input)
	}

	outputDir := filepath.Dir(outputPath)
	tmp, err := os.CreateTemp(outputDir, ".cosmopack-*")
	if err != nil {
		return fmt.Errorf("create temporary output: %w", err)
	}
	tmpPath := tmp.Name()
	keep := false
	defer func() {
		tmp.Close()
		if !keep {
			os.Remove(tmpPath)
		}
	}()

	written, err := io.Copy(tmp, launcher)
	if err != nil {
		return fmt.Errorf("copy launcher: %w", err)
	}
	if written != launcherInfo.Size() {
		return fmt.Errorf("launcher changed while being copied: read %d bytes, expected %d", written, launcherInfo.Size())
	}
	zw := zip.NewWriter(tmp)
	zw.SetOffset(launcherInfo.Size())
	for i, name := range payloads {
		destination, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		if err != nil {
			return fmt.Errorf("create ZIP entry %s: %w", name, err)
		}
		if _, err := io.Copy(destination, inputs[i]); err != nil {
			return fmt.Errorf("write ZIP entry %s: %w", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("finish ZIP archive: %w", err)
	}
	if err := tmp.Chmod(launcherInfo.Mode().Perm()); err != nil {
		return fmt.Errorf("set output mode: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("sync output: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close output: %w", err)
	}
	if err := os.Rename(tmpPath, outputPath); err != nil {
		return fmt.Errorf("install output: %w", err)
	}
	keep = true
	return nil
}

func openRegular(path string) (*os.File, os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%q is not a regular file", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return file, info, nil
}
