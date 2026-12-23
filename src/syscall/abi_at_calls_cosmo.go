// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import "internal/abi"

//go:nosplit
func cosmoCallFaccessat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_faccessat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, uintptr(atFlagsToHost(int(a4))), 0, 0)
}

//go:nosplit
func cosmoCallFchmodat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_fchmodat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, uintptr(atFlagsToHost(int(a4))), 0, 0)
}

//go:nosplit
func cosmoCallFchownat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_fchownat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, a4, uintptr(atFlagsToHost(int(a5))), 0)
}

//go:nosplit
func cosmoCallMkdirat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_mkdirat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3)
}

//go:nosplit
func cosmoCallMknodat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_sys_mknodat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, a4, 0, 0)
}

//go:nosplit
func cosmoCallUnlinkat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_unlinkat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(atFlagsToHost(int(a3))))
}

//go:nosplit
func cosmoCallRenameat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_renameat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(dirfdToHost(int(a3))), a4, 0, 0)
}

//go:nosplit
func cosmoCallLinkat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_linkat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(dirfdToHost(int(a3))), a4, uintptr(atFlagsToHost(int(a5))), 0)
}

//go:nosplit
func cosmoCallSymlinkat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_symlinkat_trampoline), a1, uintptr(dirfdToHost(int(a2))), a3)
}

//go:nosplit
func cosmoCallReadlinkat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6X(raw, abi.FuncPCABI0(libc_readlinkat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, a4, 0, 0)
}

//go:nosplit
func cosmoCallUtimensat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_utimensat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, uintptr(atFlagsToHost(int(a4))), 0, 0)
}

//go:nosplit
func cosmoCallPipe2(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_pipe2_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallFtruncate(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_ftruncate_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallTruncate(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_truncate_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallFlock(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_flock_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallMprotect(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_mprotect_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallMunmap(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_munmap_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallMsync(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_msync_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallMadvise(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_madvise_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallMlock(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_mlock_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallMunlock(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_munlock_trampoline), a1, a2, 0)
}
