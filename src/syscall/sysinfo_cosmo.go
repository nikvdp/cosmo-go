// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

//go:cgo_import_static sysinfo
func libc_sysinfo_trampoline()

func Fdatasync(fd int) error { return fdatasyncLibc(fd) }

func Sysinfo(info *Sysinfo_t) error {
	if info == nil {
		return EFAULT
	}
	if socketHostOS&(hostLinux|hostWindows) == 0 {
		return ENOTSUP
	}
	_, _, errno := rawSyscall(abi.FuncPCABI0(libc_sysinfo_trampoline), uintptr(unsafe.Pointer(info)), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

//go:nosplit
func cosmoCallSysinfo(a1 uintptr) (uintptr, uintptr, Errno) {
	if a1 == 0 {
		return ^uintptr(0), 0, EFAULT
	}
	if socketHostOS&(hostLinux|hostWindows) == 0 {
		return ^uintptr(0), 0, ENOTSUP
	}
	return rawSyscall(abi.FuncPCABI0(libc_sysinfo_trampoline), a1, 0, 0)
}
