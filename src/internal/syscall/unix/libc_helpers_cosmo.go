// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import (
	"internal/abi"
	"syscall"
	"unsafe"
)

//go:cgo_import_static fdopendir
func libc_fdopendir_trampoline()

//go:cgo_import_static readdir_r
func libc_readdir_r_trampoline()

//go:cgo_import_static closedir
func libc_closedir_trampoline()

//go:cgo_import_static gethostname
func libc_gethostname_trampoline()

//go:cgo_import_static GetProgramExecutableName
func libc_GetProgramExecutableName_trampoline()

//go:cgo_import_static writev
func libc_writev_trampoline()

func Fdopendir(fd int) (uintptr, error) {
	r, _, errno := syscall_syscallPtr(abi.FuncPCABI0(libc_fdopendir_trampoline), uintptr(fd), 0, 0)
	if errno != 0 {
		return 0, errno
	}
	return r, nil
}
func ReaddirR(dir uintptr, entry *syscall.Dirent, result **syscall.Dirent) syscall.Errno {
	r1, _, _ := syscall_syscall(abi.FuncPCABI0(libc_readdir_r_trampoline), dir, uintptr(unsafe.Pointer(entry)), uintptr(unsafe.Pointer(result)))
	return syscall.Errno(r1)
}
func Closedir(dir uintptr) error {
	_, _, errno := syscall_syscall(abi.FuncPCABI0(libc_closedir_trampoline), dir, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
func GetHostname(buf []byte) error {
	var p unsafe.Pointer
	if len(buf) != 0 {
		p = unsafe.Pointer(&buf[0])
	}
	_, _, errno := syscall_syscall(abi.FuncPCABI0(libc_gethostname_trampoline), uintptr(p), uintptr(len(buf)), 0)
	if errno != 0 {
		return errno
	}
	return nil
}
func ProgramExecutableName() string {
	r, _, _ := syscall_syscallPtr(abi.FuncPCABI0(libc_GetProgramExecutableName_trampoline), 0, 0, 0)
	return GoString((*byte)(unsafe.Pointer(r)))
}
func Writev(fd int, iovecs []syscall.Iovec) (uintptr, error) {
	var p unsafe.Pointer
	if len(iovecs) != 0 {
		p = unsafe.Pointer(&iovecs[0])
	}
	r, _, errno := syscall_syscallX(abi.FuncPCABI0(libc_writev_trampoline), uintptr(fd), uintptr(p), uintptr(len(iovecs)))
	if errno != 0 {
		return 0, errno
	}
	return r, nil
}

//go:linkname syscall_syscallPtr syscall.syscallPtr
func syscall_syscallPtr(fn, a1, a2, a3 uintptr) (uintptr, uintptr, syscall.Errno)

//go:linkname syscall_syscallX syscall.syscallX
func syscall_syscallX(fn, a1, a2, a3 uintptr) (uintptr, uintptr, syscall.Errno)
