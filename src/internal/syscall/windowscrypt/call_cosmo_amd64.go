// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package windowscrypt

import (
	"internal/abi"
	"syscall"
	"unsafe"
)

const windowsABIAvailable = true

// nativeCall runs on the system stack. fn 0 and 1 use libcosmo's safe
// LoadLibraryEx/GetProcAddress wrappers; all other values are Microsoft x64
// function pointers. Pointer arguments escape and stay live through the call.
//
//go:uintptrescapes
func nativeCall(fn, a1, a2, a3, a4, a5, a6, a7, a8 uintptr) (uintptr, uint32) {
	frame := [...]uintptr{fn, a1, a2, a3, a4, a5, a6, a7, a8, 0, 0}
	windowsSyscall(abi.FuncPCABI0(libc_windowscrypt_trampoline), uintptr(unsafe.Pointer(&frame)), 0, 0)
	return frame[9], uint32(frame[10])
}

//go:linkname windowsSyscall syscall.syscallX
//go:uintptrescapes
func windowsSyscall(fn, a1, a2, a3 uintptr) (uintptr, uintptr, syscall.Errno)

//go:cgo_import_static LoadLibraryEx
//go:cgo_import_static GetProcAddress
//go:cgo_import_static GetLastError
//go:cgo_import_static __sig_win32_enter
//go:cgo_import_static __sig_win32_leave
//go:cgo_import_static __sig_win32_stack_enter
//go:cgo_import_static __sig_win32_stack_leave
func libc_windowscrypt_trampoline()
