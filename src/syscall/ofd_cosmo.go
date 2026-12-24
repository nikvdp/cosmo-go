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

const (
	cosmoOFDGetlk  = 36
	cosmoOFDSetlk  = 37
	cosmoOFDSetlkw = 38
)

// Darwin's OFD commands take its native flock, not libcosmo's public layout.
// The SDK fcntl wrapper only converts the three POSIX locking commands.
//
//go:cgo_import_static __sys_fcntl
func libc___sys_fcntl_trampoline()

type cosmoDarwinFlock struct {
	Start  int64
	Len    int64
	Pid    int32
	Type   int16
	Whence int16
}

//go:nosplit
func cosmoCallOFD(fd, cmd, arg uintptr) (r1, r2 uintptr, err Errno) {
	if socketHostIsLinux() {
		return rawSyscall(abi.FuncPCABI0(libc_fcntl_trampoline), fd, cmd, arg)
	}
	if arg == 0 {
		return ^uintptr(0), 0, EFAULT
	}
	lk := (*Flock_t)(unsafe.Pointer(arg))
	if lk.Pid != 0 || lk.Type != F_RDLCK && lk.Type != F_WRLCK && (cmd == cosmoOFDGetlk || lk.Type != F_UNLCK) {
		return ^uintptr(0), 0, EINVAL
	}
	if socketHostOS&hostXNU == 0 {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	native, hostcmd := cosmoDarwinOFD(lk, cmd)
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc___sys_fcntl_trampoline), fd, hostcmd, uintptr(unsafe.Pointer(&native)))
	if err == EACCES {
		// Linux specifies EAGAIN for conflicting OFD locks.
		err = EAGAIN
	}
	if err == 0 && cmd == cosmoOFDGetlk {
		lk.Start, lk.Len, lk.Pid, lk.Whence = native.Start, native.Len, native.Pid, native.Whence
		lk.Type = cosmoDarwinLockType(native.Type)
	}
	runtime.KeepAlive(&native)
	return
}

//go:nosplit
func cosmoDarwinOFD(lk *Flock_t, cmd uintptr) (cosmoDarwinFlock, uintptr) {
	native := cosmoDarwinFlock{Start: lk.Start, Len: lk.Len, Whence: lk.Whence, Type: lk.Type}
	switch lk.Type {
	case F_RDLCK:
		native.Type = 1
	case F_WRLCK:
		native.Type = 3
	}
	hostcmd := uintptr(90) // F_OFD_SETLK
	if cmd == cosmoOFDGetlk {
		hostcmd = 92 // F_OFD_GETLK
	} else if cmd == cosmoOFDSetlkw {
		hostcmd = 91 // F_OFD_SETLKW
	}
	return native, hostcmd
}

//go:nosplit
func cosmoDarwinLockType(typ int16) int16 {
	switch typ {
	case 1:
		return F_RDLCK
	case 3:
		return F_WRLCK
	}
	return typ
}
