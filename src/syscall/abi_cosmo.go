// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import "unsafe"

var (
	_ [int(unsafe.Sizeof(libcStat{})) - 144]byte
	_ [144 - int(unsafe.Sizeof(libcStat{}))]byte
	_ [int(unsafe.Offsetof(libcStat{}.Flags)) - 36]byte
	_ [36 - int(unsafe.Offsetof(libcStat{}.Flags))]byte
	_ [int(unsafe.Offsetof(libcStat{}.Birthtim)) - 120]byte
	_ [120 - int(unsafe.Offsetof(libcStat{}.Birthtim))]byte
	_ [int(unsafe.Offsetof(libcStat{}.Gen)) - 136]byte
	_ [136 - int(unsafe.Offsetof(libcStat{}.Gen))]byte
)

//go:nosplit
func statFromLibc(dst *Stat_t, src *libcStat) {
	*dst = Stat_t{}
	dst.Dev, dst.Ino, dst.Mode = src.Dev, src.Ino, src.Mode
	dst.Uid, dst.Gid, dst.Rdev = src.Uid, src.Gid, src.Rdev
	dst.Size, dst.Blocks = src.Size, src.Blocks
	dst.Atim, dst.Mtim, dst.Ctim = src.Atim, src.Mtim, src.Ctim
	statArchFromLibc(dst, src)
}

//go:nosplit
func statfsFromLibc(dst *Statfs_t, src *libcStatfs) {
	*dst = Statfs_t{
		Type: src.Type, Bsize: src.Bsize,
		Blocks: uint64(src.Blocks), Bfree: uint64(src.Bfree), Bavail: uint64(src.Bavail),
		Files: uint64(src.Files), Ffree: uint64(src.Ffree), Fsid: src.Fsid,
		Namelen: src.Namelen, Frsize: src.Frsize, Flags: src.Flags, Spare: src.Spare,
	}
}

//go:nosplit
func unameFromLibc(dst *Utsname, src *libcUtsname) {
	copyInt8(dst.Sysname[:], src.Sysname[:])
	copyInt8(dst.Nodename[:], src.Nodename[:])
	copyInt8(dst.Release[:], src.Release[:])
	copyInt8(dst.Version[:], src.Version[:])
	copyInt8(dst.Machine[:], src.Machine[:])
	copyInt8(dst.Domainname[:], src.Domainname[:])
}

//go:nosplit
func copyInt8(dst, src []int8) {
	for i := range dst {
		if i >= len(src) {
			break
		}
		dst[i] = src[i]
		if src[i] == 0 {
			break
		}
	}
}

//go:nosplit
func termiosFromLibc(dst *Termios, src *libcTermios) {
	*dst = Termios{Iflag: src.Iflag, Oflag: src.Oflag, Cflag: src.Cflag, Lflag: src.Lflag, Ispeed: src.Ispeed, Ospeed: src.Ospeed}
	copy(dst.Cc[:], src.Cc[:])
}

//go:nosplit
func termiosToLibc(dst *libcTermios, src *Termios) {
	*dst = libcTermios{Iflag: src.Iflag, Oflag: src.Oflag, Cflag: src.Cflag, Lflag: src.Lflag, Ispeed: src.Ispeed, Ospeed: src.Ospeed}
	copy(dst.Cc[:], src.Cc[:])
}
