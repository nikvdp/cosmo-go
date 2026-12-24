// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

// Export guts for testing.

package runtime

import "unsafe"

func Mmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int, off uint32) (unsafe.Pointer, int) {
	return mmap(addr, n, int32(prot), int32(flags), int32(fd), off)
}
var Munmap = munmap

const ENOMEM = _ENOMEM
const MAP_PRIVATE = _MAP_PRIVATE
const MAP_FIXED = _MAP_FIXED

func GetPhysPageSize() uintptr {
	return physPageSize
}

func init() {
	MAP_ANON = int(libc_MAP_ANONYMOUS)
}

var MAP_ANON int

func Pipe() (r, w int32, errno int32) {
	return pipe2(0)
}

// CheckCosmoHeapMapping checks the Reserved-to-Prepared heap transition
// directly, before the allocator can zero the returned memory itself.
func CheckCosmoHeapMapping() bool {
	n := physPageSize
	v := sysReserveOS(nil, 2*n, "")
	if v == nil {
		return false
	}
	defer munmap(v, 2*n)
	sysMapHeapOS(v, n, "")
	first := unsafe.Slice((*byte)(v), n)
	for _, b := range first {
		if b != 0 {
			return false
		}
	}
	for i := range first {
		first[i] = byte(i*7 + 1)
	}
	w := unsafe.Add(v, n)
	sysMapHeapOS(w, n, "")
	for _, b := range unsafe.Slice((*byte)(w), n) {
		if b != 0 {
			return false
		}
	}
	for i, b := range first {
		if b != byte(i*7+1) {
			return false
		}
	}
	return true
}
