// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

//go:nosplit
func cosmoCallFaccessat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_faccessat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, uintptr(accessFlagsToHost(int(a4))), 0, 0)

}

//go:nosplit
func cosmoCallFchmodat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_fchmodat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, uintptr(atFlagsToHost(int(a4))), 0, 0)

}

//go:nosplit
func cosmoCallFchownat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if hostIsWindows() {
		return cosmoCheckOwner(a1, a2, a3, a4, a5, false)
	}
	return rawSyscall6(abi.FuncPCABI0(libc_fchownat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, a4, uintptr(atFlagsToHost(int(a5))), 0)

}

// Windows reports synthetic Unix IDs through libcosmo. They can be
// preserved but not changed. Check the actual file, including for -1.
//
//go:nosplit
func cosmoCheckOwner(fd, path, uid, gid, flags uintptr, byFD bool) (uintptr, uintptr, Errno) {
	var st libcStat
	var err Errno
	if byFD {
		_, _, err = rawSyscall(abi.FuncPCABI0(libc_fstat_trampoline), fd, uintptr(unsafe.Pointer(&st)), 0)
	} else {
		_, _, err = rawSyscall6(abi.FuncPCABI0(libc_fstatat_trampoline), uintptr(dirfdToHost(int(fd))), path, uintptr(unsafe.Pointer(&st)), uintptr(atFlagsToHost(int(flags))), 0, 0)
	}
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	if uint32(uid) != ^uint32(0) && uint32(uid) != st.Uid || uint32(gid) != ^uint32(0) && uint32(gid) != st.Gid {
		return ^uintptr(0), 0, ENOTSUP
	}
	return 0, 0, 0
}

//go:nosplit
func cosmoCallMkdirat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_mkdirat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3)

}

//go:nosplit
func cosmoCallMknodat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_sys_mknodat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, a4, 0, 0)

}

//go:nosplit
func cosmoCallUnlinkat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	flags, err := unlinkFlagsToHost(int(a3))
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	return rawSyscall(abi.FuncPCABI0(libc_unlinkat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(flags))
}

//go:nosplit
func cosmoCallRenameat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_renameat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(dirfdToHost(int(a3))), a4, 0, 0)

}

//go:nosplit
func cosmoCallLinkat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_linkat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(dirfdToHost(int(a3))), a4, uintptr(atFlagsToHost(int(a5))), 0)

}

//go:nosplit
func cosmoCallSymlinkat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_symlinkat_trampoline), a1, uintptr(dirfdToHost(int(a2))), a3)

}

//go:nosplit
func cosmoCallReadlinkat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6X(abi.FuncPCABI0(libc_readlinkat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, a4, 0, 0)

}

//go:nosplit
func cosmoCallUtimensat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_utimensat_trampoline), uintptr(dirfdToHost(int(a1))), a2, a3, uintptr(atFlagsToHost(int(a4))), 0, 0)

}

//go:nosplit
func cosmoCallPipe2(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_pipe2_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallFtruncate(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_ftruncate_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallTruncate(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_truncate_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallFlock(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if hostIsWindows() {
		flags, e := flockWindowsFlags(int(a2))
		if e != 0 {
			return ^uintptr(0), 0, e
		}
		return rawSyscall(abi.FuncPCABI0(libc_flock_windows_trampoline), a1, flags, 0)
	}
	return rawSyscall(abi.FuncPCABI0(libc_flock_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallMprotect(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_mprotect_trampoline), a1, a2, a3)

}

//go:nosplit
func cosmoCallMunmap(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_munmap_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallMsync(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_msync_trampoline), a1, a2, uintptr(msyncFlagsToHost(int(a3))))
}

//go:nosplit
func cosmoCallMadvise(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_madvise_trampoline), a1, a2, a3)

}

//go:nosplit
func cosmoCallMlock(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_mlock_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallMunlock(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_munlock_trampoline), a1, a2, 0)

}
