// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import "syscall"

const (
	AT_FDCWD            = -100
	AT_EACCESS          = 0x200
	AT_REMOVEDIR        = 0x200
	AT_SYMLINK_NOFOLLOW = 0x100
	UTIME_OMIT          = 0x3ffffffe
)

func Unlinkat(dirfd int, path string, flags int) error {
	return syscall.CosmoUnlinkat(dirfd, path, flags)
}
func Openat(dirfd int, path string, flags int, perm uint32) (int, error) {
	return syscall.CosmoOpenat(dirfd, path, flags, perm)
}
func Fstatat(dirfd int, path string, stat *syscall.Stat_t, flags int) error {
	return syscall.CosmoFstatat(dirfd, path, stat, flags)
}
func Fchmodat(dirfd int, path string, mode uint32, flags int) error {
	if flags != 0 { return syscall.EOPNOTSUPP }
	return syscall.CosmoFchmodat(dirfd, path, mode)
}
func Fchownat(dirfd int, path string, uid, gid int, flags int) error {
	return syscall.CosmoFchownat(dirfd, path, uid, gid, flags)
}
func Linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
	return syscall.CosmoLinkat(olddirfd, oldpath, newdirfd, newpath, flags)
}
func Mkdirat(dirfd int, path string, mode uint32) error {
	return syscall.CosmoMkdirat(dirfd, path, mode)
}
func Readlinkat(dirfd int, path string, buf []byte) (int, error) {
	return syscall.CosmoReadlinkat(dirfd, path, buf)
}
func Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) error {
	return syscall.CosmoRenameat(olddirfd, oldpath, newdirfd, newpath)
}
func Symlinkat(oldpath string, newdirfd int, newpath string) error {
	return syscall.CosmoSymlinkat(oldpath, newdirfd, newpath)
}
func UnlinkatRaw(dirfd int, path string, flags int) error {
	return syscall.CosmoUnlinkat(dirfd, path, flags)
}
