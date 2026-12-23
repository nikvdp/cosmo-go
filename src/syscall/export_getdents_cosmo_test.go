// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

func TranslateGetdents64ForTest(buf []byte, rawlen int) (int, Errno) {
	return cosmoTranslateGetdents64(buf, rawlen)
}

func CallGetdents64ForTest(fd, p, n uintptr) (uintptr, uintptr, Errno) {
	return cosmoCallGetdents64(fd, p, n, 0, 0, 0)
}

func CosmoUint64ForTest(buf []byte) uint64 { return cosmoUint64(buf) }

func PutOpenBSDDirentForTest(buf []byte, pos int, reclen uint16, ino uint64, off int64, typ byte, name string) {
	putCosmoUint64(buf[pos:pos+8], ino)
	putCosmoUint64(buf[pos+8:pos+16], uint64(off))
	buf[pos+16] = byte(reclen)
	buf[pos+17] = byte(reclen >> 8)
	buf[pos+18] = typ
	buf[pos+19] = byte(len(name))
	copy(buf[pos+24:], name)
}
