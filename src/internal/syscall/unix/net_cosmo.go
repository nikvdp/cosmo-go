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

const (
	AI_PASSIVE     = 0x1
	AI_CANONNAME   = 0x2
	AI_NUMERICHOST = 0x4
	AI_V4MAPPED    = 0x8
	AI_ALL         = 0x10
	EAI_ADDRFAMILY = -9
	EAI_AGAIN      = -3
	EAI_NODATA     = -5
	EAI_NONAME     = -2
	EAI_SERVICE    = -8
	EAI_SYSTEM     = -11
	EAI_OVERFLOW   = -12
	NI_NAMEREQD    = 8
)

type Addrinfo struct {
	Flags     int32
	Family    int32
	Socktype  int32
	Protocol  int32
	Addrlen   uint32
	Addr      *syscall.RawSockaddr
	Canonname *byte
	Next      *Addrinfo
}

//go:cgo_import_static getaddrinfo
func libc_getaddrinfo_trampoline()

//go:cgo_import_static freeaddrinfo
func libc_freeaddrinfo_trampoline()

//go:cgo_import_static getnameinfo
func libc_getnameinfo_trampoline()

//go:cgo_import_static gai_strerror
func libc_gai_strerror_trampoline()

//go:cgo_import_static res_search
func libc_res_search_trampoline()

func Getaddrinfo(hostname, servname *byte, hints *Addrinfo, res **Addrinfo) (int, error) {
	r, _, errno := syscall_syscall6(abi.FuncPCABI0(libc_getaddrinfo_trampoline), uintptr(unsafe.Pointer(hostname)), uintptr(unsafe.Pointer(servname)), uintptr(unsafe.Pointer(hints)), uintptr(unsafe.Pointer(res)), 0, 0)
	if errno != 0 {
		return int(int32(r)), errno
	}
	return int(int32(r)), nil
}
func Freeaddrinfo(ai *Addrinfo) {
	syscall_syscall(abi.FuncPCABI0(libc_freeaddrinfo_trampoline), uintptr(unsafe.Pointer(ai)), 0, 0)
}
func Getnameinfo(sa *syscall.RawSockaddr, salen int, host *byte, hostlen int, serv *byte, servlen int, flags int) (int, error) {
	r, _, errno := syscall_syscall9(abi.FuncPCABI0(libc_getnameinfo_trampoline), uintptr(unsafe.Pointer(sa)), uintptr(salen), uintptr(unsafe.Pointer(host)), uintptr(hostlen), uintptr(unsafe.Pointer(serv)), uintptr(servlen), uintptr(flags), 0, 0)
	if errno != 0 {
		return int(int32(r)), errno
	}
	return int(int32(r)), nil
}
func GaiStrerror(ecode int) string {
	r, _, _ := syscall_syscall(abi.FuncPCABI0(libc_gai_strerror_trampoline), uintptr(ecode), 0, 0)
	return GoString((*byte)(unsafe.Pointer(r)))
}
func ResSearch(name *byte, class, typ int, ans *byte, anslen int) (int, error) {
	r, _, errno := syscall_syscall6X(abi.FuncPCABI0(libc_res_search_trampoline), uintptr(unsafe.Pointer(name)), uintptr(class), uintptr(typ), uintptr(unsafe.Pointer(ans)), uintptr(anslen), 0)
	if errno != 0 {
		return 0, errno
	}
	return int(int32(r)), nil
}
func GoString(p *byte) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

//go:linkname syscall_syscall syscall.syscall
func syscall_syscall(fn, a1, a2, a3 uintptr) (uintptr, uintptr, syscall.Errno)

//go:linkname syscall_syscall6 syscall.syscall6
func syscall_syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, syscall.Errno)

//go:linkname syscall_syscall6X syscall.syscall6X
func syscall_syscall6X(fn, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, syscall.Errno)

//go:linkname syscall_syscall9 syscall.syscall9
func syscall_syscall9(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) (uintptr, uintptr, syscall.Errno)
