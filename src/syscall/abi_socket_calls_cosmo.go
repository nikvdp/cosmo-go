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

//go:nosplit
func cosmoCallSocket(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_socket_trampoline), uintptr(socketFamilyToHost(int(a1))), uintptr(socketTypeToHost(int(a2))), a3)

}

//go:nosplit
func cosmoCallSocketpair(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall6(abi.FuncPCABI0(libc_socketpair_trampoline), uintptr(socketFamilyToHost(int(a1))), uintptr(socketTypeToHost(int(a2))), a3, a4, 0, 0)

}

//go:nosplit
func cosmoCallBind(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	return rawSyscall(abi.FuncPCABI0(libc_bind_trampoline), a1, a2, a3)

}

//go:nosplit
func cosmoCallConnect(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	return rawSyscall(abi.FuncPCABI0(libc_connect_trampoline), a1, a2, a3)

}

//go:nosplit
func cosmoCallListen(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_listen_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallAccept4(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	return rawSyscall6(abi.FuncPCABI0(libc_accept4_trampoline), a1, a2, a3, uintptr(socketTypeToHost(int(a4))), 0, 0)

}

//go:nosplit
func cosmoCallGetsockname(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	// Like the typed Getsockname, keep the kernel's Unix address length.
	return rawSyscall(abi.FuncPCABI0(libc___sys_getsockname_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallGetpeername(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	return rawSyscall(abi.FuncPCABI0(libc___sys_getpeername_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallSendto(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	return rawSyscall6X(abi.FuncPCABI0(libc_sendto_trampoline), a1, a2, a3, uintptr(msgFlagsToHost(int(a4))), a5, a6)

}

//go:nosplit
func cosmoCallRecvfrom(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	// Linux ignores the length if there is no address, but libc stores through
	// it, even if it is nil, when the message has no source address.
	var n uint32
	if a5 == 0 {
		a6 = uintptr(unsafe.Pointer(&n))
	}
	r1, r2, err = rawSyscall6X(abi.FuncPCABI0(libc_recvfrom_trampoline), a1, a2, a3, uintptr(msgFlagsToHost(int(a4))), a5, a6)
	runtime.KeepAlive(&n)
	return
}

//go:nosplit
func cosmoCallSetsockopt(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	level, opt := sockoptToHost(int(a2), int(a3))
	return rawSyscall6(abi.FuncPCABI0(libc_setsockopt_trampoline), a1, uintptr(level), uintptr(opt), a4, a5, 0)

}

//go:nosplit
func cosmoCallGetsockopt(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	level, opt := sockoptToHost(int(a2), int(a3))
	return rawSyscall6(abi.FuncPCABI0(libc_getsockopt_trampoline), a1, uintptr(level), uintptr(opt), a4, a5, 0)

}

//go:nosplit
func cosmoCallShutdown(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_shutdown_trampoline), a1, a2, 0)

}

//go:nosplit
func cosmoCallSendmsg(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	return rawSyscall(abi.FuncPCABI0(libc_sendmsg_trampoline), a1, a2, uintptr(msgFlagsToHost(int(a3))))

}

//go:nosplit
func cosmoCallRecvmsg(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	if !socketHostIsLinux() {
		return ^uintptr(0), 0, EOPNOTSUPP
	}
	r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_recvmsg_trampoline), a1, a2, uintptr(msgFlagsToHost(int(a3))))
	if err == 0 && a2 != 0 {
		m := (*Msghdr)(unsafe.Pointer(a2))
		m.Flags = int32(msgFlagsFromHost(int(m.Flags)))
	}
	return

}
