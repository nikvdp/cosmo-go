// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

import (
	"internal/abi"
	"unsafe"
)

//go:cgo_import_static TerminateThisProcess
//go:cgo_import_static TellOpenbsdThisIsStackMemory

func osArchInit() {}

// osStackAlloc marks s as stack memory on OpenBSD hosts, which kill a process
// whose stack pointer is outside memory mapped with MAP_STACK. It does nothing
// on other hosts.
func osStackAlloc(s *mspan) {
	if !openbsdStackAlloc(s.base(), s.npages*pageSize) {
		throw("remapping stack memory failed")
	}
}

// osStackFree leaves the memory marked, since it is still ordinary
// readable and writable memory.
func osStackFree(s *mspan) {
}

//go:nosplit
//go:cgo_unsafe_args
func openbsdStackAlloc(addr, size uintptr) bool {
	return libcCall(unsafe.Pointer(abi.FuncPCABI0(openbsdStackAlloc_trampoline)), unsafe.Pointer(&addr)) != 0
}
func openbsdStackAlloc_trampoline()
