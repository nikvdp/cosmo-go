// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"unsafe"
)

// The *_trampoline functions convert from the Go calling convention to the C calling convention
// and then call the underlying libc function. These are defined in sys_cosmo_$ARCH.s.

//go:cgo_import_static pthread_self
//go:cgo_import_static _Exit
//go:cgo_import_static open
//go:cgo_import_static close
//go:cgo_import_static issetugid
//go:cgo_import_static sysconf
//go:cgo_import_static getpagesize
//go:cgo_import_static arc4random_buf
//go:cgo_import_static environ
// Direct Linux syscall instructions in selected source are mediated through
// these typed libc entry points instead of entering the host kernel.
//go:cgo_import_static getpid
//go:cgo_import_static getppid
//go:cgo_import_static gettid
//go:cgo_import_static getuid
//go:cgo_import_static geteuid
//go:cgo_import_static getgid
//go:cgo_import_static getegid
//go:cgo_import_static getresuid
//go:cgo_import_static getresgid
//go:cgo_import_static umask
//go:cgo_import_static sync

//go:linknamestd cosmoLinuxSyscall
func cosmoLinuxSyscall()
func cosmoLinuxSyscallTrampoline()

type pthread uintptr

//go:nosplit
//go:cgo_unsafe_args
func pthread_self() (t pthread) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_self_trampoline)), unsafe.Pointer(&t))
	return
}
func pthread_self_trampoline()

// exit does not run atexit handlers, so it is safe to call from a signal handler.
//
// This is exported via linkname to assembly in runtime/cgo.
//
//go:linkname exit
//go:nosplit
//go:cgo_unsafe_args
func exit(code int32) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(exit_trampoline)), unsafe.Pointer(&code))
}
func exit_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func open(name *byte, mode, perm int32) (ret int32) {
	ret = libcCall(unsafe.Pointer(abi.FuncPCABI0(open_trampoline)), unsafe.Pointer(&name))
	KeepAlive(name)
	return
}
func open_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func closefd(fd int32) int32 {
	return libcCall(unsafe.Pointer(abi.FuncPCABI0(close_trampoline)), unsafe.Pointer(&fd))
}
func close_trampoline()

//go:nosplit
func issetugid() int32 {
	return libcCall(unsafe.Pointer(abi.FuncPCABI0(issetugid_trampoline)), nil)
}
func issetugid_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func sysconf(name int32) int32 {
	return libcCall(unsafe.Pointer(abi.FuncPCABI0(sysconf_trampoline)), unsafe.Pointer(&name))
}
func sysconf_trampoline()

//go:nosplit
func getpagesize() int32 {
	return libcCall(unsafe.Pointer(abi.FuncPCABI0(getpagesize_trampoline)), nil)
}
func getpagesize_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func arc4random_buf(p unsafe.Pointer, n uintptr) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(arc4random_buf_trampoline)), unsafe.Pointer(&p))
	KeepAlive(p)
}
func arc4random_buf_trampoline()

// libcEnviron returns the value of the C environ variable.
//
//go:nosplit
//go:cgo_unsafe_args
func libcEnviron() (envp **byte) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(environ_trampoline)), unsafe.Pointer(&envp))
	return
}
func environ_trampoline()
