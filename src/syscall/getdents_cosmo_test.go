// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import "testing"

func TestCosmoTranslateGetdents64BSD(t *testing.T) {
	buf := make([]byte, 128)
	rawoff := 64
	putNativeBSDDirent(buf[rawoff:], 7, 12, 4, "one")
	putNativeBSDDirent(buf[rawoff+12:], 8, 12, 8, "two")

	n, errno := cosmoTranslateGetdents64(buf, rawoff, 24, cosmoDirentBSD, 100)
	if errno != 0 || n != 48 {
		t.Fatalf("translate = %d, %v; want 48, 0", n, errno)
	}
	if got := cosmoUint64(buf[:8]); got != 7 {
		t.Fatalf("first inode = %d, want 7", got)
	}
	if got := int64(cosmoUint64(buf[8:16])); got != 112 {
		t.Fatalf("first offset = %d, want 112", got)
	}
	if got := string(buf[19:22]); got != "one" {
		t.Fatalf("first name = %q, want one", got)
	}
	if got := cosmoUint64(buf[24:32]); got != 8 {
		t.Fatalf("second inode = %d, want 8", got)
	}
	if got := int64(cosmoUint64(buf[32:40])); got != 124 {
		t.Fatalf("second offset = %d, want 124", got)
	}
	if got := string(buf[43:46]); got != "two" {
		t.Fatalf("second name = %q, want two", got)
	}
}

func TestCosmoTranslateGetdents64RejectsMalformedRecord(t *testing.T) {
	buf := make([]byte, 64)
	rawoff := 32
	buf[rawoff+4] = 7 // shorter than the native BSD header and name
	buf[rawoff+7] = 3
	if _, errno := cosmoTranslateGetdents64(buf, rawoff, 8, cosmoDirentBSD, 0); errno != EIO {
		t.Fatalf("malformed record errno = %v, want EIO", errno)
	}
}

func TestCosmoTranslateGetdents64OpenBSD(t *testing.T) {
	buf := make([]byte, 80)
	putCosmoUint64(buf[0:8], 9)
	putCosmoUint64(buf[8:16], 77)
	buf[16], buf[19] = 32, 3
	buf[18] = 8
	copy(buf[24:], "obs")
	n, errno := cosmoTranslateGetdents64(buf, 0, 32, cosmoDirentOpenBSD, 0)
	if errno != 0 || n != 24 || string(buf[19:22]) != "obs" || int64(cosmoUint64(buf[8:16])) != 77 {
		t.Fatalf("OpenBSD translate = %d, %v, %q, %d", n, errno, buf[19:22], cosmoUint64(buf[8:16]))
	}
}

func TestCosmoTranslateGetdents64NetBSD(t *testing.T) {
	buf := make([]byte, 80)
	rawoff := 40
	putCosmoUint64(buf[rawoff:rawoff+8], 10)
	buf[rawoff+8], buf[rawoff+10], buf[rawoff+12] = 24, 3, 4
	copy(buf[rawoff+13:], "net")
	n, errno := cosmoTranslateGetdents64(buf, rawoff, 24, cosmoDirentNetBSD, 200)
	if errno != 0 || n != 24 || string(buf[19:22]) != "net" || int64(cosmoUint64(buf[8:16])) != 224 {
		t.Fatalf("NetBSD translate = %d, %v, %q, %d", n, errno, buf[19:22], cosmoUint64(buf[8:16]))
	}
}

func TestCosmoTranslateGetdents64EOF(t *testing.T) {
	buf := make([]byte, 64)
	if n, errno := cosmoTranslateGetdents64(buf, len(buf), 0, cosmoDirentBSD, 0); n != 0 || errno != 0 {
		t.Fatalf("EOF = %d, %v; want 0, 0", n, errno)
	}
}

func TestCosmoCallGetdents64RejectsShortBuffer(t *testing.T) {
	if _, _, errno := cosmoCallGetdents64(0, 0, 0, 0, 0, 0); errno != EINVAL {
		t.Fatalf("zero-length buffer errno = %v, want EINVAL", errno)
	}
}

func putNativeBSDDirent(buf []byte, ino uint32, reclen uint16, typ byte, name string) {
	buf[0] = byte(ino)
	buf[1] = byte(ino >> 8)
	buf[2] = byte(ino >> 16)
	buf[3] = byte(ino >> 24)
	buf[4] = byte(reclen)
	buf[5] = byte(reclen >> 8)
	buf[6] = typ
	buf[7] = byte(len(name))
	copy(buf[8:], name)
}
