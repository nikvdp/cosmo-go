// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package work

import (
	"bytes"
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unicode/utf8"
)

func TestIsObjectAPE(t *testing.T) {
	valid := make([]byte, 512)
	copy(valid, "MZqFpD='")
	off := 64
	copy(valid[off:], "\x7fELF")
	valid[off+4] = byte(2)                                    // ELFCLASS64
	valid[off+5] = byte(1)                                    // ELFDATA2LSB
	binary.LittleEndian.PutUint16(valid[off+16:], uint16(2))  // ET_EXEC
	binary.LittleEndian.PutUint16(valid[off+18:], uint16(62)) // EM_X86_64
	binary.LittleEndian.PutUint64(valid[off+32:], 64)
	binary.LittleEndian.PutUint16(valid[off+54:], 56)
	binary.LittleEndian.PutUint16(valid[off+56:], 1)
	note := 256
	binary.LittleEndian.PutUint32(valid[note:], 4)
	binary.LittleEndian.PutUint32(valid[note+4:], 7)
	binary.LittleEndian.PutUint32(valid[note+8:], 4)
	copy(valid[note+12:], "Go\x00\x00buildid")

	path := filepath.Join(t.TempDir(), "a.com")
	if err := os.WriteFile(path, valid, 0666); err != nil {
		t.Fatal(err)
	}
	if !isObject(path) {
		t.Fatal("valid Go APE was not recognized")
	}

	copy(valid, "MZqFpD='")
	clear(valid[off:])
	if err := os.WriteFile(path, valid, 0666); err != nil {
		t.Fatal(err)
	}
	if isObject(path) {
		t.Fatal("APE header without a Go build ID was accepted")
	}
}

func TestEncodeArgs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		arg, want string
	}{
		{"", `""`},
		{"hello", "hello"},
		{"hello\n", "\"hello\n\""},
		{"hello\\", `"hello\\"`},
		{"hello\nthere", "\"hello\nthere\""},
		{"\\\n", "\"\\\\\n\""},
		{"hello world", `"hello world"`},
		{"hello\tthere", "\"hello\tthere\""},
		{`hello"there`, `"hello\"there"`},
		{"hello$there", `"hello\$there"`},
		{"hello`there", "\"hello\\`there\""},
		{"simple", "simple"},
	}
	for _, test := range tests {
		if got := encodeArg(test.arg); got != test.want {
			t.Errorf("encodeArg(%q) = %q, want %q", test.arg, got, test.want)
		}
	}
}

func TestEncodeDecode(t *testing.T) {
	t.Parallel()
	tests := []string{
		"",
		"hello",
		"hello\\there",
		"hello\nthere",
		"hello 中国",
		"hello \n中\\国",
		"hello$world",
		"hello`world",
		`hello"world`,
	}
	for _, arg := range tests {
		encoded := encodeArg(arg)
		args := objabi.ParseArgs([]byte(encoded))
		if len(args) != 1 || args[0] != arg {
			t.Errorf("ParseArgs(encodeArg(%q)) = %q (encoded: %q)", arg, args, encoded)
		}
	}
}

func TestEncodeDecodeFuzz(t *testing.T) {
	if testing.Short() {
		t.Skip("fuzz test is slow")
	}
	t.Parallel()

	nRunes := sys.ExecArgLengthLimit + 100
	rBuffer := make([]rune, nRunes)
	buf := bytes.NewBuffer([]byte(string(rBuffer)))

	seed := time.Now().UnixNano()
	t.Logf("rand seed: %v", seed)
	rng := rand.New(rand.NewSource(seed))

	for i := 0; i < 50; i++ {
		// Generate a random string of runes.
		buf.Reset()
		for buf.Len() < sys.ExecArgLengthLimit+1 {
			var r rune
			for {
				r = rune(rng.Intn(utf8.MaxRune + 1))
				if utf8.ValidRune(r) {
					break
				}
			}
			fmt.Fprintf(buf, "%c", r)
		}
		arg := buf.String()

		encoded := encodeArg(arg)
		args := objabi.ParseArgs([]byte(encoded))
		if len(args) != 1 || args[0] != arg {
			t.Errorf("[%d] ParseArgs(encodeArg(%q)) = %q [seed: %v]", i, arg, args, seed)
		}
	}
}
