// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import (
	"syscall"
	"unsafe"
)

const (
	iffUp          = 1
	iffBroadcast   = 2
	iffLoopback    = 8
	iffPointopoint = 0x10
	iffRunning     = 0x40
	iffMulticast   = 0x1000
)

//go:cgo_import_static IFF_UP
//go:linkname hostIFFUp IFF_UP
var hostIFFUp int64

//go:cgo_import_static IFF_BROADCAST
//go:linkname hostIFFBroadcast IFF_BROADCAST
var hostIFFBroadcast int64

//go:cgo_import_static IFF_LOOPBACK
//go:linkname hostIFFLoopback IFF_LOOPBACK
var hostIFFLoopback int64

//go:cgo_import_static IFF_POINTOPOINT
//go:linkname hostIFFPointopoint IFF_POINTOPOINT
var hostIFFPointopoint int64

//go:cgo_import_static IFF_RUNNING
//go:linkname hostIFFRunning IFF_RUNNING
var hostIFFRunning int64

//go:cgo_import_static IFF_MULTICAST
//go:linkname hostIFFMulticast IFF_MULTICAST
var hostIFFMulticast int64

func IfFlagsFromHost(flags uint32) uint32 {
	var out uint32
	for _, x := range [...]struct {
		goValue   uint32
		hostValue *int64
	}{
		{iffUp, &hostIFFUp}, {iffBroadcast, &hostIFFBroadcast},
		{iffLoopback, &hostIFFLoopback}, {iffPointopoint, &hostIFFPointopoint},
		{iffRunning, &hostIFFRunning}, {iffMulticast, &hostIFFMulticast},
	} {
		if v := uint32(*x.hostValue); v != ^uint32(0) && flags&v != 0 {
			out |= x.goValue
		}
	}
	return out
}

func Ioctl(fd int, cmd int, args unsafe.Pointer) error {
	return syscall.Ioctl(fd, cmd, uintptr(args))
}
