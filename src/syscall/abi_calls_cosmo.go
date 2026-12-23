// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"runtime"
	"unsafe"
)

// These helpers adapt Linux's public syscall ABI to Cosmopolitan libc without
// exposing libc's private layouts. Syscall and Syscall6 run them between
// entersyscall and exitsyscall, and RawSyscall may run them anywhere, so they
// and everything they call must be nosplit and must not enter the scheduler.

//go:nosplit
func cosmoCallOpenat(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_openat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(openFlagsToHost(int(a3))), a4, 0, 0)

}

//go:nosplit
func cosmoCallFstatat(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStat
	r1, r2, err = rawSyscall6(abi.FuncPCABI0(libc_fstatat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(unsafe.Pointer(&host)), uintptr(atFlagsToHost(int(a4))), 0, 0)
	if err == 0 && a3 != 0 {
		statFromLibc((*Stat_t)(unsafe.Pointer(a3)), &host)
	}
	return

}

//go:nosplit
func cosmoCallFstat(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStat
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_fstat_trampoline), a1, uintptr(unsafe.Pointer(&host)), 0)
	if err == 0 && a2 != 0 {
		statFromLibc((*Stat_t)(unsafe.Pointer(a2)), &host)
	}
	return

}

//go:nosplit
func cosmoCallStat(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStat
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_stat_trampoline), a1, uintptr(unsafe.Pointer(&host)), 0)
	if err == 0 && a2 != 0 {
		statFromLibc((*Stat_t)(unsafe.Pointer(a2)), &host)
	}
	return

}

//go:nosplit
func cosmoCallLstat(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStat
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_lstat_trampoline), a1, uintptr(unsafe.Pointer(&host)), 0)
	if err == 0 && a2 != 0 {
		statFromLibc((*Stat_t)(unsafe.Pointer(a2)), &host)
	}
	return

}

//go:nosplit
func cosmoCallMmap(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6X(abi.FuncPCABI0(libc_mmap_trampoline), a1, a2, a3, uintptr(mmapFlagsToHost(int(a4))), a5, a6)

}

//go:nosplit
func cosmoCallFcntl(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	cmd := int(a2)
	arg := a3
	var host Flock_t
	if (cmd == F_GETLK || cmd == F_SETLK || cmd == F_SETLKW) && a3 != 0 {
		host = flockToHost((*Flock_t)(unsafe.Pointer(a3)))
		arg = uintptr(unsafe.Pointer(&host))
	}
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_fcntl_trampoline), a1, uintptr(fcntlCmdToHost(cmd)), arg)
	if err == 0 && cmd == F_GETLK && a3 != 0 {
		flockFromHost(&host)
		*(*Flock_t)(unsafe.Pointer(a3)) = host
	}
	runtime.KeepAlive(&host)
	return
}

//go:nosplit
func cosmoCallWait4(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_wait4_trampoline), a1, a2, uintptr(waitFlagsToHost(int(a3))), a4, 0, 0)

}

//go:nosplit
func cosmoCallUname(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	// libcUtsname is larger than the whole nosplit stack budget.
	const size = unsafe.Sizeof(libcUtsname{})
	host, _, err := rawSyscall6X(abi.FuncPCABI0(libc_mmap_trampoline), 0, size, PROT_READ|PROT_WRITE, uintptr(mmapFlagsToHost(MAP_PRIVATE|MAP_ANON)), ^uintptr(0), 0)
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_uname_trampoline), host, 0, 0)
	if err == 0 && a1 != 0 {
		unameFromLibc((*Utsname)(unsafe.Pointer(a1)), (*libcUtsname)(unsafe.Pointer(host)))
	}
	rawSyscall(abi.FuncPCABI0(libc_munmap_trampoline), host, size, 0)
	return
}

//go:nosplit
func cosmoCallGettimeofday(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_gettimeofday_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallGetrlimit(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_getrlimit_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallSetrlimit(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_setrlimit_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallGetrusage(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_getrusage_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallNanosleep(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_nanosleep_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallClockGettime(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_clock_gettime_trampoline), uintptr(clockToHost(int(a1))), a2, 0)

}

//go:nosplit
func cosmoCallClockGetres(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_clock_getres_trampoline), uintptr(clockToHost(int(a1))), a2, 0)

}

//go:nosplit
func cosmoCallPoll(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_poll_trampoline), a1, a2, a3)

}

//go:nosplit
func cosmoCallReadv(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_readv_trampoline), a1, a2, a3)

}

//go:nosplit
func cosmoCallWritev(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_writev_trampoline), a1, a2, a3)

}

//go:nosplit
func cosmoCallDup3(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_dup3_trampoline), a1, a2, a3)

}

//go:nosplit
func cosmoCallStatfs(a1, a2 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStatfs
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_statfs_trampoline), a1, uintptr(unsafe.Pointer(&host)), 0)
	if err == 0 && a2 != 0 {
		statfsFromLibc((*Statfs_t)(unsafe.Pointer(a2)), &host)
	}
	return
}

//go:nosplit
func cosmoCallFstatfs(a1, a2 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStatfs
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_fstatfs_trampoline), a1, uintptr(unsafe.Pointer(&host)), 0)
	if err == 0 && a2 != 0 {
		statfsFromLibc((*Statfs_t)(unsafe.Pointer(a2)), &host)
	}
	return
}

// cosmoCallGetpriority returns 20-nice, as Linux's system call does. libc
// returns the nice value itself, so -1 is a failure only if errno was set by
// this call. The errno reported with -1 may be stale: set it to a value that
// getpriority never produces, then ask again.
//
//go:nosplit
func cosmoCallGetpriority(a1, a2 uintptr) (r1, r2 uintptr, err Errno) {
	r1, _, err = rawSyscall(abi.FuncPCABI0(libc_getpriority_trampoline), a1, a2, 0)
	if err != 0 {
		rawSyscall(abi.FuncPCABI0(libc_close_trampoline), ^uintptr(0), 0, 0) // EBADF
		r1, _, err = rawSyscall(abi.FuncPCABI0(libc_getpriority_trampoline), a1, a2, 0)
		if err != 0 && err != EBADF {
			return ^uintptr(0), 0, err
		}
	}
	return uintptr(20 - int(int32(r1))), 0, 0
}
