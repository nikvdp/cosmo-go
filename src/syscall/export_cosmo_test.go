// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

var CosmoSyscallNumber = func(trap uintptr) uint8 { return uint8(cosmoSyscallNumber(trap)) }

const (
	CosmoSyscallUnsupported = uint8(cosmoSyscallUnsupported)
	CosmoSyscallRead        = uint8(cosmoSyscallRead)
	CosmoSyscallWrite       = uint8(cosmoSyscallWrite)
	CosmoSyscallOpen        = uint8(cosmoSyscallOpen)
	CosmoSyscallOpenat      = uint8(cosmoSyscallOpenat)
	CosmoSyscallMmap        = uint8(cosmoSyscallMmap)
	CosmoSyscallGetpid      = uint8(cosmoSyscallGetpid)
	CosmoSyscallSocket      = uint8(cosmoSyscallSocket)
	CosmoSyscallAccept4     = uint8(cosmoSyscallAccept4)
	CosmoSyscallWait4       = uint8(cosmoSyscallWait4)
	CosmoSyscallDup         = uint8(cosmoSyscallDup)
)

const CosmoControlMax = cosmoControlMax

func CosmoHostSOLSocket() int32 { return int32(hostSOLSocket) }

type HostCmsghdr = hostCmsghdr

var (
	CosmoHostIsLinux      = socketHostIsLinux
	CosmoHostIsWindows    = hostIsWindows
	CosmoCmsgToBSD        = cosmoCmsgToBSD
	CosmoCmsgFromBSD      = cosmoCmsgFromBSD
	CosmoSockaddrToHost   = cosmoSockaddrToHost
	CosmoPortableSendto   = cosmoPortableSendto
	CosmoPortableRecvfrom = cosmoPortableRecvfrom
	CosmoPortableSendmsg  = cosmoPortableSendmsg
	CosmoPortableRecvmsg  = cosmoPortableRecvmsg
)

var CosmoDarwinOFD = cosmoDarwinOFD
var CosmoDarwinLockType = cosmoDarwinLockType

type CosmoDarwinFlock = cosmoDarwinFlock

func CosmoPortableBind(fd uintptr, sa unsafe.Pointer, n uintptr) Errno {
	_, _, errno := cosmoPortableSetName(abi.FuncPCABI0(libc_bind_trampoline), fd, uintptr(sa), n)
	return errno
}

func CosmoPortableGetsockname(fd uintptr, sa unsafe.Pointer, n *uint32) Errno {
	_, _, errno := cosmoPortableGetName(abi.FuncPCABI0(libc_getsockname_trampoline), fd, uintptr(sa), uintptr(unsafe.Pointer(n)), 0)
	return errno
}
