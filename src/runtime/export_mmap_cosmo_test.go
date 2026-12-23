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
