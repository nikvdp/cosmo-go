// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

//go:cgo_import_static fcntl
//go:linkname libc_fcntl fcntl
var libc_fcntl byte

//go:nosplit
func fcntl(fd, cmd, arg int32) (ret int32, errno int32) {
	r, _, err := syscall_rawSyscall(uintptr(unsafe.Pointer(&libc_fcntl)), uintptr(fd), uintptr(cmd), uintptr(arg))
	return int32(r), int32(err)
}
