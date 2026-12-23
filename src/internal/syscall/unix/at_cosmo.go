// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import (
	"syscall"
	_ "unsafe"
)

const (
	AT_FDCWD            = -100
	AT_EACCESS          = 0x200
	AT_REMOVEDIR        = 0x200
	AT_SYMLINK_NOFOLLOW = 0x100
	UTIME_OMIT          = 0x3ffffffe
)

func Unlinkat(dirfd int, path string, flags int) error { return unlinkat(dirfd, path, flags) }
func Openat(dirfd int, path string, flags int, perm uint32) (int, error) {
	return openat(dirfd, path, flags, perm)
}
func Fstatat(dirfd int, path string, stat *syscall.Stat_t, flags int) error {
	return fstatat(dirfd, path, stat, flags)
}
func Fchmodat(dirfd int, path string, mode uint32, flags int) error {
	if flags != 0 {
		return syscall.EOPNOTSUPP
	}
	return fchmodat(dirfd, path, mode)
}
func Fchownat(dirfd int, path string, uid, gid int, flags int) error {
	return fchownat(dirfd, path, uid, gid, flags)
}
func Linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
	return linkat(olddirfd, oldpath, newdirfd, newpath, flags)
}
func Mkdirat(dirfd int, path string, mode uint32) error          { return mkdirat(dirfd, path, mode) }
func Readlinkat(dirfd int, path string, buf []byte) (int, error) { return readlinkat(dirfd, path, buf) }
func Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) error {
	return renameat(olddirfd, oldpath, newdirfd, newpath)
}
func Symlinkat(oldpath string, newdirfd int, newpath string) error {
	return symlinkat(oldpath, newdirfd, newpath)
}
func UnlinkatRaw(dirfd int, path string, flags int) error { return unlinkat(dirfd, path, flags) }

//go:linkname unlinkat syscall.CosmoUnlinkat
func unlinkat(dirfd int, path string, flags int) error

//go:linkname openat syscall.CosmoOpenat
func openat(dirfd int, path string, flags int, perm uint32) (int, error)

//go:linkname fstatat syscall.CosmoFstatat
func fstatat(dirfd int, path string, stat *syscall.Stat_t, flags int) error

//go:linkname fchmodat syscall.CosmoFchmodat
func fchmodat(dirfd int, path string, mode uint32) error

//go:linkname fchownat syscall.CosmoFchownat
func fchownat(dirfd int, path string, uid, gid int, flags int) error

//go:linkname linkat syscall.CosmoLinkat
func linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error

//go:linkname mkdirat syscall.CosmoMkdirat
func mkdirat(dirfd int, path string, mode uint32) error

//go:linkname readlinkat syscall.CosmoReadlinkat
func readlinkat(dirfd int, path string, buf []byte) (int, error)

//go:linkname renameat syscall.CosmoRenameat
func renameat(olddirfd int, oldpath string, newdirfd int, newpath string) error

//go:linkname symlinkat syscall.CosmoSymlinkat
func symlinkat(oldpath string, newdirfd int, newpath string) error
