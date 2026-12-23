// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

// These helpers adapt Linux's public syscall ABI to Cosmopolitan libc without
// exposing libc's private layouts. raw selects the no-scheduler-transition path.

//go:nosplit
func cosmoCall3(raw bool, fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	if raw {
		return rawSyscall(fn, a1, a2, a3)
	}
	return syscall(fn, a1, a2, a3)
}

//go:nosplit
func cosmoCall6(raw bool, fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	if raw {
		return rawSyscall6(fn, a1, a2, a3, a4, a5, a6)
	}
	return syscall6(fn, a1, a2, a3, a4, a5, a6)
}

//go:nosplit
func cosmoCall6X(raw bool, fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	if raw {
		return rawSyscall6X(fn, a1, a2, a3, a4, a5, a6)
	}
	return syscall6X(fn, a1, a2, a3, a4, a5, a6)
}

//go:nosplit
func cosmoCallOpenat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_openat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(openFlagsToHost(int(a3))), a4, 0, 0)
}

//go:nosplit
func cosmoCallFstatat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStat
	r1, r2, err = cosmoCall6(raw, abi.FuncPCABI0(libc_fstatat_trampoline), uintptr(dirfdToHost(int(a1))), a2, uintptr(unsafe.Pointer(&host)), uintptr(atFlagsToHost(int(a4))), 0, 0)
	if err == 0 && a3 != 0 {
		statFromLibc((*Stat_t)(unsafe.Pointer(a3)), &host)
	}
	return
}

//go:nosplit
func cosmoCallFstat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStat
	r1, r2, err = cosmoCall3(raw, abi.FuncPCABI0(libc_fstat_trampoline), a1, uintptr(unsafe.Pointer(&host)), 0)
	if err == 0 && a2 != 0 {
		statFromLibc((*Stat_t)(unsafe.Pointer(a2)), &host)
	}
	return
}

//go:nosplit
func cosmoCallStat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStat
	r1, r2, err = cosmoCall3(raw, abi.FuncPCABI0(libc_stat_trampoline), a1, uintptr(unsafe.Pointer(&host)), 0)
	if err == 0 && a2 != 0 {
		statFromLibc((*Stat_t)(unsafe.Pointer(a2)), &host)
	}
	return
}

//go:nosplit
func cosmoCallLstat(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcStat
	r1, r2, err = cosmoCall3(raw, abi.FuncPCABI0(libc_lstat_trampoline), a1, uintptr(unsafe.Pointer(&host)), 0)
	if err == 0 && a2 != 0 {
		statFromLibc((*Stat_t)(unsafe.Pointer(a2)), &host)
	}
	return
}

//go:nosplit
func cosmoCallMmap(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6X(raw, abi.FuncPCABI0(libc_mmap_trampoline), a1, a2, a3, uintptr(mmapFlagsToHost(int(a4))), a5, a6)
}

//go:nosplit
func cosmoCallFcntl(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	cmd := int(a2)
	arg := a3
	var host Flock_t
	if (cmd == F_GETLK || cmd == F_SETLK || cmd == F_SETLKW) && a3 != 0 {
		host = flockToHost((*Flock_t)(unsafe.Pointer(a3)))
		arg = uintptr(unsafe.Pointer(&host))
	}
	r1, r2, err = cosmoCall3(raw, abi.FuncPCABI0(libc_fcntl_trampoline), a1, uintptr(fcntlCmdToHost(cmd)), arg)
	if err == 0 && cmd == F_GETLK && a3 != 0 {
		flockFromHost(&host)
		*(*Flock_t)(unsafe.Pointer(a3)) = host
	}
	return
}

//go:nosplit
func cosmoCallWait4(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall6(raw, abi.FuncPCABI0(libc_wait4_trampoline), a1, a2, uintptr(waitFlagsToHost(int(a3))), a4, 0, 0)
}

//go:nosplit
func cosmoCallUname(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	var host libcUtsname
	r1, r2, err = cosmoCall3(raw, abi.FuncPCABI0(libc_uname_trampoline), uintptr(unsafe.Pointer(&host)), 0, 0)
	if err == 0 && a1 != 0 {
		unameFromLibc((*Utsname)(unsafe.Pointer(a1)), &host)
	}
	return
}

//go:nosplit
func cosmoCallGettimeofday(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_gettimeofday_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallGetrlimit(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_getrlimit_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallSetrlimit(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_setrlimit_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallGetrusage(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_getrusage_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallNanosleep(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_nanosleep_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallClockGettime(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_clock_gettime_trampoline), uintptr(clockToHost(int(a1))), a2, 0)
}

//go:nosplit
func cosmoCallClockGetres(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_clock_getres_trampoline), uintptr(clockToHost(int(a1))), a2, 0)
}

//go:nosplit
func cosmoCallPoll(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_poll_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallReadv(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_readv_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallWritev(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_writev_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallDup3(raw bool, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return cosmoCall3(raw, abi.FuncPCABI0(libc_dup3_trampoline), a1, a2, a3)
}
