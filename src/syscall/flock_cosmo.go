// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

func Flock(fd int, how int) (err error) {
	if !hostIsWindows() {
		return flockLibc(fd, how)
	}
	flags, e := flockWindowsFlags(how)
	if e == 0 {
		_, _, e = syscall(abi.FuncPCABI0(libc_flock_windows_trampoline), uintptr(fd), flags, 0)
	}
	if e != 0 {
		err = errnoErr(e)
	}
	return
}

// flockWindowsFlags returns the flags that libc_flock_windows_trampoline
// takes for the flock operation how.
//
//go:nosplit
func flockWindowsFlags(how int) (uintptr, Errno) {
	const (
		failImmediately = 1 // LOCKFILE_FAIL_IMMEDIATELY
		exclusiveLock   = 2 // LOCKFILE_EXCLUSIVE_LOCK
	)
	var flags uintptr
	if how&LOCK_NB != 0 {
		flags = failImmediately
	}
	switch how &^ LOCK_NB {
	case LOCK_SH:
		return flags, 0
	case LOCK_EX:
		return flags | exclusiveLock, 0
	case LOCK_UN:
		return ^uintptr(0), 0
	}
	return 0, EINVAL
}

func FcntlFlock(fd uintptr, cmd int, lk *Flock_t) error {
	if cmd >= cosmoOFDGetlk && cmd <= cosmoOFDSetlkw {
		_, _, errno := Syscall(SYS_FCNTL, fd, uintptr(cmd), uintptr(unsafe.Pointer(lk)))
		if errno != 0 {
			return errno
		}
		return nil
	}
	host := flockToHost(lk)
	_, err := fcntlHost(int(fd), fcntlCmdToHost(cmd), uintptr(unsafe.Pointer(&host)))
	if err == nil && cmd == F_GETLK {
		*lk = host
		flockFromHost(lk)
	}
	return err
}

func mmapTranslated(addr, length uintptr, prot, flags, fd int, offset int64) (uintptr, error) {
	return mmapHost(addr, length, prot, mmapFlagsToHost(flags), fd, offset)
}

func MmapPtr(fd int, offset int64, addr uintptr, length int, prot, flags int) (uintptr, error) {
	if length <= 0 {
		return 0, EINVAL
	}
	return mmapTranslated(addr, uintptr(length), prot, flags, fd, offset)
}

func MunmapPtr(addr uintptr, length int) error {
	if addr == 0 || length <= 0 {
		return EINVAL
	}
	return munmap(addr, uintptr(length))
}

func wait4Translated(pid int, status *_C_int, options int, rusage *Rusage) (int, error) {
	return wait4Host(pid, status, waitFlagsToHost(options), rusage)
}
