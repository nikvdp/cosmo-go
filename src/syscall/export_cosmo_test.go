// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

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
