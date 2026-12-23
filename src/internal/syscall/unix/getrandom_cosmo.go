// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import (
	"internal/abi"
	"syscall"
	"unsafe"
)

type GetRandomFlag uintptr

//go:cgo_import_static getrandom
func libc_getrandom_trampoline()

func GetRandom(p []byte, flags GetRandomFlag) (int, error) {
	var b unsafe.Pointer
	if len(p) != 0 {
		b = unsafe.Pointer(&p[0])
	}
	r1, _, errno := syscall_syscall6X(abi.FuncPCABI0(libc_getrandom_trampoline), uintptr(b), uintptr(len(p)), uintptr(flags), 0, 0, 0)
	if errno != 0 {
		return 0, errno
	}
	return int(r1), nil
}

