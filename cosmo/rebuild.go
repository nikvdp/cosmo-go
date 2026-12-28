// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Rebuild the Go commands in a single-file distribution, keeping its SDK
// and dependency manifest. Run with go.exe run /zip/cosmo/rebuild.go go.exe new.exe.
package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: go.exe run /zip/cosmo/rebuild.go GO_EXE NEW_OUTPUT")
	}
	if err := rebuild(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func rebuild(seed, output string) error {
	seed, err := filepath.Abs(seed)
	if err != nil {
		return err
	}
	src, err := zip.OpenReader(seed)
	if err != nil {
		return err
	}
	defer src.Close()
	for _, name := range []string{"licenses/THIRD_PARTY_NOTICES.txt", "licenses/SOURCE_MANIFEST.json"} {
		f, err := src.Open(name)
		if err != nil {
			return fmt.Errorf("rebuild requires %s in seed: %w", name, err)
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	dir, err := os.MkdirTemp(filepath.Dir(output), ".rebuild-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	build := func(name string) error {
		fmt.Println("Building cmd/" + name)
		// Resolve the replacement objects in the target-specific library
		// directory. Ordinary application links do not use these objects.
		cmd := exec.Command(seed, "build", "-trimpath", "-ldflags=-s -w -extldflags=-l:zipos.o", "-o", filepath.Join(dir, name), "cmd/"+name)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Run()
	}
	if err := build("go"); err != nil {
		return err
	}
	// Keep the new driver's symbol tables, but the seed's compiler notices.
	driver := filepath.Join(dir, "go")
	fresh, err := zip.OpenReader(driver)
	if err != nil {
		return err
	}
	defer fresh.Close()
	file, err := os.OpenFile(driver, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	offset, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	w := zip.NewWriter(file)
	w.SetOffset(offset)
	seen := make(map[string]bool)
	for _, entry := range fresh.File {
		if entry.Name == "licenses/THIRD_PARTY_NOTICES.txt" {
			continue
		}
		if err := w.Copy(entry); err != nil {
			return err
		}
		seen[entry.Name] = true
	}
	for _, entry := range src.File {
		if seen[entry.Name] {
			continue
		}
		if entry.Name == "goroot/bin/gofmt" || strings.HasPrefix(entry.Name, "goroot/pkg/tool/ape/") && !entry.FileInfo().IsDir() {
			name := filepath.Base(entry.Name)
			if err := build(name); err != nil {
				return err
			}
			if err := replace(w, entry.FileHeader, filepath.Join(dir, name)); err != nil {
				return err
			}
		} else if err := w.Copy(entry); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Link(driver, output)
}

// ZIPOS reads sizes from local headers, not trailing data descriptors.
func replace(w *zip.Writer, h zip.FileHeader, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var buf bytes.Buffer
	z, err := flate.NewWriter(&buf, flate.BestCompression)
	if err != nil {
		return err
	}
	sum := crc32.NewIEEE()
	n, err := io.Copy(io.MultiWriter(z, sum), f)
	if err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	h.Method, h.CRC32 = zip.Deflate, sum.Sum32()
	h.CompressedSize64, h.UncompressedSize64 = uint64(buf.Len()), uint64(n)
	dst, err := w.CreateRaw(&h)
	if err != nil {
		return err
	}
	_, err = buf.WriteTo(dst)
	return err
}
