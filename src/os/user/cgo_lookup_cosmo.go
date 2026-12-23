// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && !osusergo

package user

import (
	"internal/abi"
	"syscall"
	"unsafe"
)

type _C_char = byte
type _C_int = int32
type _C_gid_t = uint32
type _C_uid_t = uint32
type _C_size_t = uintptr
type _C_long = int64

type _C_struct_passwd struct {
	name   *_C_char
	passwd *_C_char
	uid    _C_uid_t
	gid    _C_gid_t
	gecos  *_C_char
	dir    *_C_char
	shell  *_C_char
}

type _C_struct_group struct {
	name   *_C_char
	passwd *_C_char
	gid    _C_gid_t
	_      uint32
	mem    **_C_char
}

func _C_pw_uid(p *_C_struct_passwd) _C_uid_t   { return p.uid }
func _C_pw_uidp(p *_C_struct_passwd) *_C_uid_t { return &p.uid }
func _C_pw_gid(p *_C_struct_passwd) _C_gid_t   { return p.gid }
func _C_pw_gidp(p *_C_struct_passwd) *_C_gid_t { return &p.gid }
func _C_pw_name(p *_C_struct_passwd) *_C_char  { return p.name }
func _C_pw_gecos(p *_C_struct_passwd) *_C_char { return p.gecos }
func _C_pw_dir(p *_C_struct_passwd) *_C_char   { return p.dir }
func _C_gr_gid(g *_C_struct_group) _C_gid_t    { return g.gid }
func _C_gr_name(g *_C_struct_group) *_C_char   { return g.name }

func _C_GoString(p *_C_char) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

//go:cgo_import_static getpwnam_r
func libc_getpwnam_r_trampoline()

//go:cgo_import_static getpwuid_r
func libc_getpwuid_r_trampoline()

//go:cgo_import_static getgrnam_r
func libc_getgrnam_r_trampoline()

//go:cgo_import_static getgrgid_r
func libc_getgrgid_r_trampoline()

//go:cgo_import_static sysconf
func libc_sysconf_trampoline()

func _C_getpwnam_r(name *_C_char, buf *_C_char, size _C_size_t) (pwd _C_struct_passwd, found bool, errno syscall.Errno) {
	var result *_C_struct_passwd
	r1, _, _ := syscall6(abi.FuncPCABI0(libc_getpwnam_r_trampoline), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&pwd)), uintptr(unsafe.Pointer(buf)), size, uintptr(unsafe.Pointer(&result)), 0)
	return pwd, result != nil, syscall.Errno(uint32(r1))
}

func _C_getpwuid_r(uid _C_uid_t, buf *_C_char, size _C_size_t) (pwd _C_struct_passwd, found bool, errno syscall.Errno) {
	var result *_C_struct_passwd
	r1, _, _ := syscall6(abi.FuncPCABI0(libc_getpwuid_r_trampoline), uintptr(uid), uintptr(unsafe.Pointer(&pwd)), uintptr(unsafe.Pointer(buf)), size, uintptr(unsafe.Pointer(&result)), 0)
	return pwd, result != nil, syscall.Errno(uint32(r1))
}

func _C_getgrnam_r(name *_C_char, buf *_C_char, size _C_size_t) (grp _C_struct_group, found bool, errno syscall.Errno) {
	var result *_C_struct_group
	r1, _, _ := syscall6(abi.FuncPCABI0(libc_getgrnam_r_trampoline), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&grp)), uintptr(unsafe.Pointer(buf)), size, uintptr(unsafe.Pointer(&result)), 0)
	return grp, result != nil, syscall.Errno(uint32(r1))
}

func _C_getgrgid_r(gid _C_gid_t, buf *_C_char, size _C_size_t) (grp _C_struct_group, found bool, errno syscall.Errno) {
	var result *_C_struct_group
	r1, _, _ := syscall6(abi.FuncPCABI0(libc_getgrgid_r_trampoline), uintptr(gid), uintptr(unsafe.Pointer(&grp)), uintptr(unsafe.Pointer(buf)), size, uintptr(unsafe.Pointer(&result)), 0)
	return grp, result != nil, syscall.Errno(uint32(r1))
}

const (
	_C__SC_GETGR_R_SIZE_MAX = 69
	_C__SC_GETPW_R_SIZE_MAX = 70
)

func _C_sysconf(key _C_int) _C_long {
	r1, _, _ := syscallX(abi.FuncPCABI0(libc_sysconf_trampoline), uintptr(key), 0, 0)
	return _C_long(r1)
}

//go:linkname syscall6 syscall.syscall6
func syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno)

//go:linkname syscallX syscall.syscallX
func syscallX(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err syscall.Errno)
