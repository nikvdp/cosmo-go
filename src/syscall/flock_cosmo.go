// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import "unsafe"

func FcntlFlock(fd uintptr, cmd int, lk *Flock_t) error {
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
