// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package license

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cmd/internal/cosmonotices"
)

func TestLicense(t *testing.T) {
	for _, tc := range []struct {
		name    string
		entries []string
		text    string
		wantErr string
	}{
		{"valid", []string{cosmonotices.Path}, "license text\n", ""},
		{"legacy", []string{".symtab.amd64"}, "symbols", "no embedded license notices"},
		{"duplicate", []string{cosmonotices.Path, cosmonotices.Path}, "license", "duplicate"},
		{"empty", []string{cosmonotices.Path}, "", "size"},
		{"nontext", []string{cosmonotices.Path}, "\xff", "text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "app.exe")
			var file bytes.Buffer
			file.WriteString("not an executable; reading must not launch it\n")
			w := zip.NewWriter(&file)
			w.SetOffset(int64(file.Len()))
			for _, entry := range tc.entries {
				f, err := w.Create(entry)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := f.Write([]byte(tc.text)); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, file.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			err := Run([]string{name}, &out)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want %s", err, tc.wantErr)
				}
				if out.Len() != 0 {
					t.Fatalf("invalid archive printed %q", out.String())
				}
			} else if err != nil || out.String() != tc.text {
				t.Fatalf("Run = %q, %v", out.String(), err)
			}
			got, err := os.ReadFile(name)
			if err != nil || !bytes.Equal(got, file.Bytes()) {
				t.Fatalf("input changed: %v", err)
			}
		})
	}
	if err := Run([]string{"one", "two"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("argument error = %v", err)
	}
	name := filepath.Join(t.TempDir(), "malformed")
	if err := os.WriteFile(name, []byte("not an archive"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{name}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "archive") {
		t.Fatalf("archive error = %v", err)
	}
}

func TestLicenseWriteError(t *testing.T) {
	name := filepath.Join(t.TempDir(), "app")
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	entry, err := w.Create(cosmonotices.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("notices")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{name}, badWriter{}); !errors.Is(err, errWrite) {
		t.Fatalf("write error = %v", err)
	}
}

var errWrite = errors.New("test write failure")

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { return 0, errWrite }
