// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

//go:cgo_import_static sys_getdents
func libc_sys_getdents_trampoline()

const (
	cosmoDirentBSD = iota
	cosmoDirentOpenBSD
	cosmoDirentNetBSD
)

// cosmoCallGetdents64 translates the native Unix directory ABI into Linux's
// linux_dirent64 layout. Windows has no allocation-free raw directory syscall;
// ordinary os.ReadDir uses Cosmopolitan's scheduled libc directory stream path.
//
//go:nosplit
func cosmoCallGetdents64(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if a3 < 24 || a3 > uintptr(^uint(0)>>1) {
		return ^uintptr(0), 0, EINVAL
	}
	if a2 == 0 {
		return ^uintptr(0), 0, EFAULT
	}
	if socketHostOS&hostWindows != 0 {
		return ^uintptr(0), 0, ENOSYS
	}

	buf := unsafe.Slice((*byte)(unsafe.Pointer(a2)), int(a3))
	if socketHostOS&hostLinux != 0 {
		r1, r2, err := rawSyscall6(abi.FuncPCABI0(libc_sys_getdents_trampoline), a1, a2, a3, 0, 0, 0)
		return r1, r2, err
	}

	format := cosmoDirentBSD
	rawlen := a3 / 2
	if socketHostOS&hostOpenBSD != 0 {
		format = cosmoDirentOpenBSD
		rawlen = a3
	} else if socketHostOS&hostNetBSD != 0 {
		format = cosmoDirentNetBSD
	} else if socketHostOS&hostXNU == 0 && socketHostOS&hostFreeBSD == 0 {
		return ^uintptr(0), 0, ENOSYS
	}
	rawoff := a3 - rawlen

	var base int64
	r1, _, err := rawSyscall6(abi.FuncPCABI0(libc_sys_getdents_trampoline), a1, a2+rawoff, rawlen, uintptr(unsafe.Pointer(&base)), 0, 0)
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	if r1 == 0 {
		return 0, 0, 0
	}
	if r1 > rawlen {
		return ^uintptr(0), 0, EIO
	}
	n, err := cosmoTranslateGetdents64(buf, int(rawoff), int(r1), format, base)
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	return uintptr(n), 0, 0
}

//go:nosplit
func cosmoTranslateGetdents64(buf []byte, rawoff, rawlen, format int, base int64) (int, Errno) {
	src, dst, end := rawoff, 0, rawoff+rawlen
	for src < end {
		reclen, namelen, nameoff, ino, off, typ, ok := cosmoNativeDirent(buf, src, end, format, base)
		if !ok {
			return 0, EIO
		}
		outreclen := (20 + namelen + 7) &^ 7
		if dst+outreclen > len(buf) || dst+outreclen > src+reclen {
			return 0, EINVAL
		}
		cosmoPutLinuxDirent(buf, dst, outreclen, buf[src+nameoff:src+nameoff+namelen], ino, off, typ)
		src += reclen
		dst += outreclen
	}
	return dst, 0
}

//go:nosplit
func cosmoNativeDirent(buf []byte, pos, end, format int, base int64) (reclen, namelen, nameoff int, ino uint64, off int64, typ byte, ok bool) {
	switch format {
	case cosmoDirentBSD:
		if end-pos < 8 {
			return
		}
		nameoff = 8
		reclen = int(cosmoUint16(buf[pos+4:]))
		namelen = int(buf[pos+7])
		ino = uint64(cosmoUint32(buf[pos:]))
		typ = buf[pos+6]
		off = base + int64(pos+reclen)
		ok = reclen >= 8+namelen+1 && pos+reclen <= end
	case cosmoDirentOpenBSD:
		if end-pos < 24 {
			return
		}
		nameoff = 24
		reclen = int(cosmoUint16(buf[pos+16:]))
		namelen = int(buf[pos+19])
		ino = cosmoUint64(buf[pos:])
		off = int64(cosmoUint64(buf[pos+8:]))
		typ = buf[pos+18]
		ok = reclen >= 24+namelen+1 && pos+reclen <= end
	case cosmoDirentNetBSD:
		if end-pos < 13 {
			return
		}
		nameoff = 13
		reclen = int(cosmoUint16(buf[pos+8:]))
		namelen = int(cosmoUint16(buf[pos+10:]))
		ino = cosmoUint64(buf[pos:])
		typ = buf[pos+12]
		off = base + int64(pos+reclen)
		ok = reclen >= 13+namelen+1 && pos+reclen <= end
	}
	return
}

//go:nosplit
func cosmoPutLinuxDirent(buf []byte, pos, reclen int, name []byte, ino uint64, off int64, typ byte) {
	copy(buf[pos+19:pos+19+len(name)], name)
	for i := pos + 19 + len(name); i < pos+reclen; i++ {
		buf[i] = 0
	}
	putCosmoUint64(buf[pos:pos+8], ino)
	putCosmoUint64(buf[pos+8:pos+16], uint64(off))
	buf[pos+16] = byte(reclen)
	buf[pos+17] = byte(reclen >> 8)
	buf[pos+18] = typ
}

//go:nosplit
func cosmoUint16(b []byte) uint16 { return uint16(b[0]) | uint16(b[1])<<8 }

//go:nosplit
func cosmoUint32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

//go:nosplit
func cosmoUint64(b []byte) uint64 {
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}
