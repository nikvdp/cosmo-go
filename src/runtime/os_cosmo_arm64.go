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

func osArchInit() {
	var hwcap [2]uint
	libcCall(unsafe.Pointer(abi.FuncPCABI0(hwcap_trampoline)), unsafe.Pointer(&hwcap))
	cpu.HWCap = hwcap[0]
	cpu.HWCap2 = hwcap[1]
}
func hwcap_trampoline()

//go:nosplit
func cputicks() int64 {
	// runtime·cputicks() on arm64 is not a real cycle counter.
	return nanotime()
}

// libcosmo does not support OpenBSD hosts on arm64, so stack memory
// needs no special treatment. See os_cosmo_amd64.go.

func osStackAlloc(s *mspan) {
}

func osStackFree(s *mspan) {
}
