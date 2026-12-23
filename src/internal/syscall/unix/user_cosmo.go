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

type Passwd struct {
	Name, Passwd      *byte
	UID, GID          uint32
	Gecos, Dir, Shell *byte
}
type Group struct {
	Name, Passwd *byte
	GID          uint32
	_            uint32
	Mem          **byte
}

//go:cgo_import_static getpwnam_r
func libc_getpwnam_r_trampoline()

//go:cgo_import_static getpwuid_r
func libc_getpwuid_r_trampoline()

//go:cgo_import_static getgrnam_r
func libc_getgrnam_r_trampoline()

//go:cgo_import_static getgrgid_r
func libc_getgrgid_r_trampoline()

//go:cgo_import_static sysconf
func libc_sysconf_trampoline()

//go:cgo_import_static getgrouplist
func libc_getgrouplist_trampoline()

func GetpwnamR(name *byte, pwd *Passwd, buf *byte, size uintptr, result **Passwd) syscall.Errno {
	r, _, _ := syscall_syscall6(abi.FuncPCABI0(libc_getpwnam_r_trampoline), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(pwd)), uintptr(unsafe.Pointer(buf)), size, uintptr(unsafe.Pointer(result)), 0)
	return syscall.Errno(uint32(r))
}
func GetpwuidR(uid uint32, pwd *Passwd, buf *byte, size uintptr, result **Passwd) syscall.Errno {
	r, _, _ := syscall_syscall6(abi.FuncPCABI0(libc_getpwuid_r_trampoline), uintptr(uid), uintptr(unsafe.Pointer(pwd)), uintptr(unsafe.Pointer(buf)), size, uintptr(unsafe.Pointer(result)), 0)
	return syscall.Errno(uint32(r))
}
func GetgrnamR(name *byte, grp *Group, buf *byte, size uintptr, result **Group) syscall.Errno {
	r, _, _ := syscall_syscall6(abi.FuncPCABI0(libc_getgrnam_r_trampoline), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(grp)), uintptr(unsafe.Pointer(buf)), size, uintptr(unsafe.Pointer(result)), 0)
	return syscall.Errno(uint32(r))
}
func GetgrgidR(gid uint32, grp *Group, buf *byte, size uintptr, result **Group) syscall.Errno {
	r, _, _ := syscall_syscall6(abi.FuncPCABI0(libc_getgrgid_r_trampoline), uintptr(gid), uintptr(unsafe.Pointer(grp)), uintptr(unsafe.Pointer(buf)), size, uintptr(unsafe.Pointer(result)), 0)
	return syscall.Errno(uint32(r))
}
func Sysconf(key int32) int64 {
	r, _, _ := syscall_syscallX(abi.FuncPCABI0(libc_sysconf_trampoline), uintptr(key), 0, 0)
	return int64(r)
}
func Getgrouplist(name *byte, gid uint32, groups *uint32, n *int32) int32 {
	r, _, _ := syscall_syscall6(abi.FuncPCABI0(libc_getgrouplist_trampoline), uintptr(unsafe.Pointer(name)), uintptr(gid), uintptr(unsafe.Pointer(groups)), uintptr(unsafe.Pointer(n)), 0, 0)
	return int32(r)
}

//go:linkname syscall_syscallX syscall.syscallX
func syscall_syscallX(fn, a1, a2, a3 uintptr) (uintptr, uintptr, syscall.Errno)
