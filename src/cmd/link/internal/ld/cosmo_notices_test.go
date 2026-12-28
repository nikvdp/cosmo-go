// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"testing"

	"cmd/internal/cosmonotices"
)

func TestCosmoNotices(t *testing.T) {
	for _, hasZip := range []bool{false, true} {
		t.Run(map[bool]string{false: "stripped", true: "assets"}[hasZip], func(t *testing.T) {
			var original bytes.Buffer
			original.WriteString("MZqFpD='synthetic executable prefix with both CPU images'\n")
			prefix := append([]byte(nil), original.Bytes()...)
			if hasZip {
				w := zip.NewWriter(&original)
				w.SetOffset(int64(original.Len()))
				for _, name := range []string{".symtab.amd64", ".symtab.arm64", ".cosmo", "user/asset"} {
					f, err := w.Create(name)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := io.WriteString(f, "contents:"+name); err != nil {
						t.Fatal(err)
					}
				}
				if err := w.Close(); err != nil {
					t.Fatal(err)
				}
			}
			var result []byte
			for i := 0; i < 2; i++ {
				name := filepath.Join(t.TempDir(), "app")
				if err := os.WriteFile(name, original.Bytes(), 0755); err != nil {
					t.Fatal(err)
				}
				if err := addCosmoNotices(name); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(data[:len(prefix)], prefix) {
					t.Fatal("executable prefix changed")
				}
				if i == 0 {
					result = data
				} else if !bytes.Equal(result, data) {
					t.Fatal("nondeterministic notices")
				}
				r, err := zip.OpenReader(name)
				if err != nil {
					t.Fatal(err)
				}
				want := 1
				if hasZip {
					want = 5
				}
				if len(r.File) != want {
					t.Fatalf("entry count %d, want %d", len(r.File), want)
				}
				for _, entry := range r.File {
					f, err := entry.Open()
					if err != nil {
						t.Fatal(err)
					}
					contents, err := io.ReadAll(f)
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
					if entry.Name == cosmonotices.Path {
						if !bytes.Equal(contents, cosmonotices.Runtime) {
							t.Fatal("wrong notices")
						}
						offset, err := entry.DataOffset()
						if err != nil {
							t.Fatal(err)
						}
						header := offset - int64(30+len(entry.Name)+len(entry.Extra))
						if binary.LittleEndian.Uint16(data[header+6:])&8 != 0 {
							t.Fatal("data descriptor not supported by ZIPOS")
						}
						if uint64(binary.LittleEndian.Uint32(data[header+18:])) != entry.CompressedSize64 {
							t.Fatal("local size missing")
						}
					} else if string(contents) != "contents:"+entry.Name {
						t.Fatalf("asset %s changed", entry.Name)
					}
				}
				r.Close()
				if err := addCosmoNotices(name); err == nil {
					t.Fatal("silently replaced existing notice path")
				}
			}
		})
	}
}
