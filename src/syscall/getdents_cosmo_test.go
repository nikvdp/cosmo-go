// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import "testing"

func TestCosmoTranslateGetdents64OpenBSD(t *testing.T) {
	buf := make([]byte, 64)
	putOpenBSDDirent(buf, 0, 32, 9, 77, 8, "obs")
	putOpenBSDDirent(buf, 32, 32, 10, 88, 4, "two")

	n, errno := cosmoTranslateGetdents64(buf, 64)
	if errno != 0 || n != 48 {
		t.Fatalf("translate = %d, %v; want 48, 0", n, errno)
	}
	if got := cosmoUint64(buf[:8]); got != 9 {
		t.Fatalf("first inode = %d, want 9", got)
	}
	if got := int64(cosmoUint64(buf[8:16])); got != 77 {
		t.Fatalf("first offset = %d, want 77", got)
	}
	if got := string(buf[19:22]); got != "obs" {
		t.Fatalf("first name = %q, want obs", got)
	}
	if got := cosmoUint64(buf[24:32]); got != 10 {
		t.Fatalf("second inode = %d, want 10", got)
	}
	if got := int64(cosmoUint64(buf[32:40])); got != 88 {
		t.Fatalf("second offset = %d, want 88", got)
	}
	if got := string(buf[43:46]); got != "two" {
		t.Fatalf("second name = %q, want two", got)
	}
}

func TestCosmoTranslateGetdents64RejectsMalformedRecord(t *testing.T) {
	buf := make([]byte, 32)
	buf[16] = 23 // shorter than the native OpenBSD header
	buf[19] = 3
	if _, errno := cosmoTranslateGetdents64(buf, len(buf)); errno != EIO {
		t.Fatalf("malformed record errno = %v, want EIO", errno)
	}
}

func TestCosmoTranslateGetdents64EOF(t *testing.T) {
	buf := make([]byte, 64)
	if n, errno := cosmoTranslateGetdents64(buf, 0); n != 0 || errno != 0 {
		t.Fatalf("EOF = %d, %v; want 0, 0", n, errno)
	}
}

func TestCosmoCallGetdents64RejectsShortBuffer(t *testing.T) {
	if _, _, errno := cosmoCallGetdents64(0, 0, 0, 0, 0, 0); errno != EINVAL {
		t.Fatalf("zero-length buffer errno = %v, want EINVAL", errno)
	}
}

func putOpenBSDDirent(buf []byte, pos int, reclen uint16, ino uint64, off int64, typ byte, name string) {
	putCosmoUint64(buf[pos:pos+8], ino)
	putCosmoUint64(buf[pos+8:pos+16], uint64(off))
	buf[pos+16] = byte(reclen)
	buf[pos+17] = byte(reclen >> 8)
	buf[pos+18] = typ
	buf[pos+19] = byte(len(name))
	copy(buf[pos+24:], name)
}
