// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"internal/cpu"
	"unsafe"
)

//go:cgo_import_static __tls_index
//go:cgo_import_static __tls_foreign
//go:cgo_import_static __tls_read_tpidrro
//go:cgo_import_static __tls_xnu_key
//go:cgo_import_static getauxval
//go:cgo_import_static AT_HWCAP
//go:cgo_import_static AT_HWCAP2

// External packages use Linux auxiliary vector tags even when the host
// uses different keys. Keep storage static: osArchInit runs before malloc.
var cosmoAuxv [6]uintptr

func osArchInit() {
	var hwcap [2]uint
	libcCall(unsafe.Pointer(abi.FuncPCABI0(hwcap_trampoline)), unsafe.Pointer(&hwcap))
	cpu.HWCap = hwcap[0]
	cpu.HWCap2 = hwcap[1]
	const (
		atPagesz = 6
		atHwcap  = 16
		atHwcap2 = 26
	)
	cosmoAuxv = [6]uintptr{atPagesz, physPageSize, atHwcap, uintptr(cpu.HWCap), atHwcap2, uintptr(cpu.HWCap2)}
	auxv = cosmoAuxv[:]
}
func hwcap_trampoline()

//go:nosplit
func cputicks() int64 {
	// runtime·cputicks() on arm64 is not a real cycle counter.
	return nanotime()
}

// libcosmo does not support OpenBSD hosts on arm64. Heap mappings need
// no special stack classification on the supported hosts.

func osStackAlloc(s *mspan) {
}

func osStackFree(s *mspan) {
}
