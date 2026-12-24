// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import "unsafe"

func CosmoFaccessat(dirfd int, path string, mode uint32, flags int) error {
	return faccessatHost(dirfdToHost(dirfd), path, mode, accessFlagsToHost(flags))
}
func CosmoUnlinkat(dirfd int, path string, flags int) error {
	host, err := unlinkFlagsToHost(flags)
	if err != 0 {
		return err
	}
	return unlinkatHost(dirfdToHost(dirfd), path, host)
}
func CosmoOpenat(dirfd int, path string, flags int, perm uint32) (int, error) {
	return openatHost(dirfdToHost(dirfd), path, openFlagsToHost(flags), perm)
}
func CosmoFstatat(dirfd int, path string, stat *Stat_t, flags int) error {
	return fstatatHost(dirfdToHost(dirfd), path, stat, atFlagsToHost(flags))
}
func CosmoFchmodat(dirfd int, path string, mode uint32) error {
	return fchmodatHost(dirfdToHost(dirfd), path, mode, 0)
}
func CosmoFchownat(dirfd int, path string, uid, gid, flags int) error {
	if hostIsWindows() {
		p, err := BytePtrFromString(path)
		if err != nil {
			return err
		}
		_, _, errno := Syscall6(SYS_FCHOWNAT, uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(uid), uintptr(gid), uintptr(flags), 0)
		if errno != 0 {
			return errnoErr(errno)
		}
		return nil
	}
	return fchownatHost(dirfdToHost(dirfd), path, uid, gid, atFlagsToHost(flags))
}

func Fchown(fd, uid, gid int) error {
	if !hostIsWindows() {
		return fchownHost(fd, uid, gid)
	}
	_, _, errno := Syscall(SYS_FCHOWN, uintptr(fd), uintptr(uid), uintptr(gid))
	if errno != 0 {
		return errnoErr(errno)
	}
	return nil
}

func CosmoLinkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
	return linkatHost(dirfdToHost(olddirfd), oldpath, dirfdToHost(newdirfd), newpath, atFlagsToHost(flags))
}
func CosmoMkdirat(dirfd int, path string, mode uint32) error {
	return mkdiratHost(dirfdToHost(dirfd), path, mode)
}
func CosmoReadlinkat(dirfd int, path string, buf []byte) (int, error) {
	return readlinkatHost(dirfdToHost(dirfd), path, buf)
}
func CosmoRenameat(olddirfd int, oldpath string, newdirfd int, newpath string) error {
	return renameatHost(dirfdToHost(olddirfd), oldpath, dirfdToHost(newdirfd), newpath)
}
func CosmoSymlinkat(oldpath string, newdirfd int, newpath string) error {
	return symlinkatHost(oldpath, dirfdToHost(newdirfd), newpath)
}
