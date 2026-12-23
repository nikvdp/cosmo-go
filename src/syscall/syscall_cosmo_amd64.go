// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package syscall

import (
	"internal/abi"
	"unsafe"
)

// Accessed via assembly in golang.org/x/sys/unix.
//
//go:linkname gettimeofday
func gettimeofday(tv *Timeval) (err Errno) {
	_, _, err = rawSyscall(abi.FuncPCABI0(libc_gettimeofday_trampoline), uintptr(unsafe.Pointer(tv)), 0, 0)
	return
}
