// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import "internal/abi"

//go:cgo_import_static sys_setxattr
//go:cgo_import_static sys_lsetxattr
//go:cgo_import_static sys_fsetxattr
//go:cgo_import_static sys_getxattr
//go:cgo_import_static sys_lgetxattr
//go:cgo_import_static sys_fgetxattr
//go:cgo_import_static sys_listxattr
//go:cgo_import_static sys_llistxattr
//go:cgo_import_static sys_flistxattr
//go:cgo_import_static sys_removexattr
//go:cgo_import_static sys_lremovexattr
//go:cgo_import_static sys_fremovexattr

func libc_sys_setxattr_trampoline()
func libc_sys_lsetxattr_trampoline()
func libc_sys_fsetxattr_trampoline()
func libc_sys_getxattr_trampoline()
func libc_sys_lgetxattr_trampoline()
func libc_sys_fgetxattr_trampoline()
func libc_sys_listxattr_trampoline()
func libc_sys_llistxattr_trampoline()
func libc_sys_flistxattr_trampoline()
func libc_sys_removexattr_trampoline()
func libc_sys_lremovexattr_trampoline()
func libc_sys_fremovexattr_trampoline()

// Linux and NetBSD have matching xattr argument layouts. In particular,
// XNU's extra position and options arguments are not Linux flags.
//
//go:nosplit
func cosmoCallXattr(trap, a1, a2, a3, a4, a5 uintptr) (uintptr, uintptr, Errno) {
	if socketHostOS&(hostLinux|hostNetBSD) == 0 {
		return ^uintptr(0), 0, ENOTSUP
	}
	var fn uintptr
	switch trap {
	case SYS_SETXATTR:
		fn = abi.FuncPCABI0(libc_sys_setxattr_trampoline)
	case SYS_LSETXATTR:
		fn = abi.FuncPCABI0(libc_sys_lsetxattr_trampoline)
	case SYS_FSETXATTR:
		fn = abi.FuncPCABI0(libc_sys_fsetxattr_trampoline)
	case SYS_GETXATTR:
		fn = abi.FuncPCABI0(libc_sys_getxattr_trampoline)
	case SYS_LGETXATTR:
		fn = abi.FuncPCABI0(libc_sys_lgetxattr_trampoline)
	case SYS_FGETXATTR:
		fn = abi.FuncPCABI0(libc_sys_fgetxattr_trampoline)
	case SYS_LISTXATTR:
		fn = abi.FuncPCABI0(libc_sys_listxattr_trampoline)
	case SYS_LLISTXATTR:
		fn = abi.FuncPCABI0(libc_sys_llistxattr_trampoline)
	case SYS_FLISTXATTR:
		fn = abi.FuncPCABI0(libc_sys_flistxattr_trampoline)
	case SYS_REMOVEXATTR:
		fn = abi.FuncPCABI0(libc_sys_removexattr_trampoline)
	case SYS_LREMOVEXATTR:
		fn = abi.FuncPCABI0(libc_sys_lremovexattr_trampoline)
	case SYS_FREMOVEXATTR:
		fn = abi.FuncPCABI0(libc_sys_fremovexattr_trampoline)
	default:
		return ^uintptr(0), 0, ENOSYS
	}
	return rawSyscall6(fn, a1, a2, a3, a4, a5, 0)
}
