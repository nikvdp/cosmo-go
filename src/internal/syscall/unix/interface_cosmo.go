// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import (
	"internal/abi"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	HostLinux   = 1
	HostWindows = 4
	HostXNU     = 8
	HostOpenBSD = 16
	HostFreeBSD = 32
	HostNetBSD  = 64
)

//go:cgo_import_static __hostos
//go:linkname hostOS __hostos
var hostOS int32

//go:cgo_import_static AF_INET6
//go:linkname hostAFINET6 AF_INET6
var hostAFINET6 int64

//go:cgo_import_static sysctl
func libc_sysctl_trampoline()

//go:cgo_import_static GetAdaptersAddresses
func libc_GetAdaptersAddresses_trampoline()

func HostOS() int32 { return hostOS }

func HostAFINET6() uint16 { return uint16(hostAFINET6) }

// RouteRIB returns the host BSD routing interface list.
func RouteRIB() ([]byte, error) {
	var afRoute, ifList int32 = 17, 3
	if hostOS&HostNetBSD != 0 {
		afRoute, ifList = 34, 5
	}
	mib := [...]int32{4, afRoute, 0, 0, ifList, 0}
	for range 3 {
		var n uintptr
		_, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_sysctl_trampoline),
			uintptr(unsafe.Pointer(&mib[0])), uintptr(len(mib)), 0,
			uintptr(unsafe.Pointer(&n)), 0, 0)
		if errno != 0 {
			return nil, errno
		}
		if n == 0 {
			return nil, nil
		}
		buf := make([]byte, n)
		_, _, errno = syscall_syscall6(abi.FuncPCABI0(libc_sysctl_trampoline),
			uintptr(unsafe.Pointer(&mib[0])), uintptr(len(mib)),
			uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0, 0)
		runtime.KeepAlive(buf)
		if errno == 0 {
			return buf[:n], nil
		}
		if errno != syscall.ENOMEM {
			return nil, errno
		}
	}
	return nil, syscall.ENOMEM
}

// WindowsAdapterAddresses returns GetAdaptersAddresses' native buffer.
func WindowsAdapterAddresses() ([]byte, error) {
	const (
		initialSize         = 15000
		errorBufferOverflow = 111
		includePrefix       = 0x10
	)
	n := uint32(initialSize)
	for {
		buf := make([]byte, n)
		r, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_GetAdaptersAddresses_trampoline),
			uintptr(syscall.AF_UNSPEC), includePrefix, 0,
			uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0)
		runtime.KeepAlive(buf)
		if errno != 0 {
			return nil, errno
		}
		code := uint32(r)
		if code == 0 {
			return buf, nil
		}
		if code != errorBufferOverflow || n <= uint32(len(buf)) {
			return nil, syscall.Errno(code)
		}
	}
}
