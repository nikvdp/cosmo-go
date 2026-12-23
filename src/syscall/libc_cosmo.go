// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

//go:cgo_import_static fdopendir
func libc_fdopendir_trampoline()
func fdopendir(fd int) (uintptr, string, error) {
	r1, _, errno := syscallPtr(abi.FuncPCABI0(libc_fdopendir_trampoline), uintptr(fd), 0, 0)
	if errno != 0 {
		return 0, "fdopendir", errno
	}
	return r1, "fdopendir", nil
}

//go:cgo_import_static readdir_r
func libc_readdir_r_trampoline()
func readdir_r(dir uintptr, entry *Dirent, result **Dirent) Errno {
	r1, _, _ := syscall(abi.FuncPCABI0(libc_readdir_r_trampoline), dir, uintptr(unsafe.Pointer(entry)), uintptr(unsafe.Pointer(result)))
	return Errno(r1)
}

//go:cgo_import_static closedir
func libc_closedir_trampoline()
func closedir(dir uintptr) error {
	_, _, errno := syscall(abi.FuncPCABI0(libc_closedir_trampoline), dir, 0, 0)
	return errnoErr(errno)
}

//go:cgo_import_static gethostname
func libc_gethostname_trampoline()
func gethostname(buf []byte) error {
	var p unsafe.Pointer
	if len(buf) != 0 {
		p = unsafe.Pointer(&buf[0])
	}
	_, _, errno := syscall(abi.FuncPCABI0(libc_gethostname_trampoline), uintptr(p), uintptr(len(buf)), 0)
	return errnoErr(errno)
}

//go:cgo_import_static GetProgramExecutableName
func libc_GetProgramExecutableName_trampoline()
func getProgramExecutableName() string {
	r1, _, _ := syscallPtr(abi.FuncPCABI0(libc_GetProgramExecutableName_trampoline), 0, 0, 0)
	if r1 == 0 {
		return ""
	}
	p := (*byte)(unsafe.Pointer(r1))
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

//go:cgo_import_static writev
func libc_writev_trampoline()
func writev(fd int, iovecs []Iovec) (uintptr, error) {
	var p unsafe.Pointer
	if len(iovecs) != 0 {
		p = unsafe.Pointer(&iovecs[0])
	}
	r1, _, errno := syscallX(abi.FuncPCABI0(libc_writev_trampoline), uintptr(fd), uintptr(p), uintptr(len(iovecs)))
	if errno != 0 {
		return 0, errno
	}
	return r1, nil
}
