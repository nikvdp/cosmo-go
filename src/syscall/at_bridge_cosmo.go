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
	fd, err := openatHost(dirfdToHost(dirfd), path, openFlagsToHost(flags), perm)
	if err == ENOENT && path == "/proc/self/auxv" && flags&^(O_CLOEXEC|O_NONBLOCK|O_NOFOLLOW) == O_RDONLY {
		if vec := runtime_getAuxv(); len(vec) != 0 {
			return openCosmoAuxv(vec, flags)
		}
	}
	return fd, err
}

//go:linkname runtime_getAuxv runtime.getAuxv
func runtime_getAuxv() []uintptr

// Some packages probe /proc/self/auxv before their runtime accessors are
// initialized. Supply the same small snapshot as a read-only stream when
// procfs is missing. The file format includes a final AT_NULL pair.
func openCosmoAuxv(vec []uintptr, flags int) (int, error) {
	// The runtime publishes three pairs on arm64. Leave room for AT_NULL
	// and keep the write smaller than PIPE_BUF so it never needs a reader.
	var data [8]uintptr
	if len(vec)%2 != 0 || len(vec) > len(data)-2 {
		return -1, EOVERFLOW
	}
	copy(data[:], vec)
	var p [2]int
	if err := Pipe2(p[:], flags&(O_CLOEXEC|O_NONBLOCK)); err != nil {
		return -1, err
	}
	defer closeHost(p[1])
	b := unsafe.Slice((*byte)(unsafe.Pointer(&data[0])), (len(vec)+2)*int(unsafe.Sizeof(data[0])))
	n, err := Write(p[1], b)
	if err != nil || n != len(b) {
		closeHost(p[0])
		if err == nil {
			err = EIO
		}
		return -1, err
	}
	return p[0], nil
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
