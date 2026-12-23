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

func wait4Translated(pid int, status *_C_int, options int, rusage *Rusage) (int, error) {
	return wait4Host(pid, status, waitFlagsToHost(options), rusage)
}
