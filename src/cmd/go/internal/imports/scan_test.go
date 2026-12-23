// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package imports

import (
	"bytes"
	"cmd/go/internal/cfg"
	"internal/testenv"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func TestScan(t *testing.T) {
	testenv.MustHaveGoBuild(t)

	imports, testImports, err := ScanDir(filepath.Join(testenv.GOROOT(t), "src/cmd/go/internal/imports/testdata/test"), Tags())
	if err != nil {
		t.Fatal(err)
	}
	foundFmt := false
	for _, p := range imports {
		if p == "fmt" {
			foundFmt = true // test package imports fmt directly
		}
		if p == "encoding/binary" {
			// A dependency but not an import
			t.Errorf("testdata/test reported as importing encoding/binary but does not")
		}
		if p == "net/http" {
			// A test import but not an import
			t.Errorf("testdata/test reported as importing net/http but does not")
		}
	}
	if !foundFmt {
		t.Errorf("testdata/test missing import fmt (%q)", imports)
	}

	foundHTTP := false
	for _, p := range testImports {
		if p == "net/http" {
			foundHTTP = true
		}
		if p == "fmt" {
			// A package import but not a test import
			t.Errorf("testdata/test reported as test-importing fmt  but does not")
		}
	}
	if !foundHTTP {
		t.Errorf("testdata/test missing test import net/http (%q)", testImports)
	}
}
func TestScanDir(t *testing.T) {
	testenv.MustHaveGoBuild(t)

	dirs, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		if !dir.IsDir() || strings.HasPrefix(dir.Name(), ".") {
			continue
		}
		t.Run(dir.Name(), func(t *testing.T) {
			tagsData, err := os.ReadFile(filepath.Join("testdata", dir.Name(), "tags.txt"))
			if err != nil {
				t.Fatalf("error reading tags: %v", err)
			}
			tags := make(map[string]bool)
			for _, t := range strings.Fields(string(tagsData)) {
				tags[t] = true
			}

			wantData, err := os.ReadFile(filepath.Join("testdata", dir.Name(), "want.txt"))
			if err != nil {
				t.Fatalf("error reading want: %v", err)
			}
			want := string(bytes.TrimSpace(wantData))

			imports, _, err := ScanDir(path.Join("testdata", dir.Name()), tags)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(imports, "\n")
			if got != want {
				t.Errorf("ScanDir: got imports:\n%s\n\nwant:\n%s", got, want)
			}
		})
	}
}

func TestCosmoLinuxCompatibility(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"x_cosmo.go": "//go:build cosmo\n\npackage p\nimport _ \"cosmo\"\n",
		"x_linux.go": "//go:build linux\n\npackage p\nimport _ \"linux\"\n",
		"x_other.go": "//go:build !linux\n\npackage p\nimport _ \"other\"\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tags := map[string]bool{"cosmo": true, "amd64": true, "gc": true}
	got, _, err := ScanDir(dir, tags)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cosmo", "linux"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("imports = %v, want %v", got, want)
	}

	oldGOROOT := cfg.GOROOT
	cfg.GOROOT = t.TempDir()
	t.Cleanup(func() { cfg.GOROOT = oldGOROOT })
	gorootDir := filepath.Join(cfg.GOROOT, "src", "vendor", "example")
	if err := os.MkdirAll(gorootDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gorootDir, "x_linux.go"), []byte("//go:build linux\n\npackage p\nimport _ \"linux\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ScanDir(gorootDir, tags); err != ErrNoGo {
		t.Fatalf("GOROOT scan error = %v, want %v", err, ErrNoGo)
	}
}
