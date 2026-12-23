// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && !osusergo

package user

import (
	"internal/abi"
	"unsafe"
)

//go:cgo_import_static getgrouplist
func libc_getgrouplist_trampoline()

func getGroupList(name *_C_char, userGID _C_gid_t, gids *_C_gid_t, n *_C_int) _C_int {
	r1, _, _ := syscall6(abi.FuncPCABI0(libc_getgrouplist_trampoline), uintptr(unsafe.Pointer(name)), uintptr(userGID), uintptr(unsafe.Pointer(gids)), uintptr(unsafe.Pointer(n)), 0, 0)
	return _C_int(r1)
}
