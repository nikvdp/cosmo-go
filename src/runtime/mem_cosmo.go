// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import (
	"internal/abi"
	"unsafe"
)

// Values from Cosmopolitan Libc's headers, which are the same on every host.
const (
	_PROT_NONE  = 0x0
	_PROT_READ  = 0x1
	_PROT_WRITE = 0x2

	_MAP_PRIVATE = 0x2
	_MAP_FIXED   = 0x10

	_MADV_DONTNEED = 0x4
)

//go:cgo_import_static mmap
//go:cgo_import_static munmap
//go:cgo_import_static mprotect
//go:cgo_import_static madvise

// MAP_ANONYMOUS depends on the host. libcosmo sets it before calling main.
//
//go:cgo_import_static MAP_ANONYMOUS
//go:linkname libc_MAP_ANONYMOUS MAP_ANONYMOUS
var libc_MAP_ANONYMOUS int32

// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func sysAllocOS(n uintptr, _ string) unsafe.Pointer {
	v, err := mmap(nil, n, _PROT_READ|_PROT_WRITE, libc_MAP_ANONYMOUS|_MAP_PRIVATE, -1, 0)
	if err != 0 {
		return nil
	}
	return v
}

func sysUnusedOS(v unsafe.Pointer, n uintptr) {
	// This is only a hint. Linux frees the pages, but other hosts may
	// keep them, and Windows hosts ignore it.
	madvise(v, n, _MADV_DONTNEED)
}

func sysUsedOS(v unsafe.Pointer, n uintptr) {
}

func sysHugePageOS(v unsafe.Pointer, n uintptr) {
}

func sysNoHugePageOS(v unsafe.Pointer, n uintptr) {
}

func sysHugePageCollapseOS(v unsafe.Pointer, n uintptr) {
}

// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func sysFreeOS(v unsafe.Pointer, n uintptr) {
	munmap(v, n)
}

func sysFaultOS(v unsafe.Pointer, n uintptr) {
	// Unlike remapping, mprotect works on subranges of allocations on a
	// Windows host. The memory remains reserved and can be made usable
	// again by sysMapOS.
	if err := mprotect(v, n, _PROT_NONE); err != 0 {
		throw("runtime: cannot disable permissions in address space")
	}
}

func sysReserveOS(v unsafe.Pointer, n uintptr, _ string) unsafe.Pointer {
	p, err := mmap(v, n, _PROT_NONE, libc_MAP_ANONYMOUS|_MAP_PRIVATE, -1, 0)
	if err != 0 {
		return nil
	}
	return p
}

func sysMapOS(v unsafe.Pointer, n uintptr, _ string) {
	// Windows hosts can't map over part of an existing mapping.
	// sysMap is only called on Reserved memory, which is already mapped,
	// so changing its protection is enough.
	err := mprotect(v, n, _PROT_READ|_PROT_WRITE)
	if err == _ENOMEM {
		throw("runtime: out of memory")
	}
	if err != 0 {
		print("runtime: mprotect(", v, ", ", n, ") returned ", err, "\n")
		throw("runtime: cannot map pages in arena address space")
	}
}

func sysMapHeapOS(v unsafe.Pointer, n uintptr, vmaName string) {
	if libc_hostos&16 == 0 { // _HOSTOPENBSD
		sysMapOS(v, n, vmaName)
		return
	}
	// Linux-facing packages can use ordinary Go heap objects as foreign
	// stacks. OpenBSD requires these pages to be explicitly stack-eligible.
	// Only replace fresh Reserved ranges: remapping live data would erase it.
	// MAP_STACK adds no execute permission and leaves all other mappings alone.
	const mapStackOpenBSD = 0x4000
	p, err := mmap(v, n, _PROT_READ|_PROT_WRITE, libc_MAP_ANONYMOUS|_MAP_PRIVATE|_MAP_FIXED|mapStackOpenBSD, -1, 0)
	if err == _ENOMEM {
		throw("runtime: out of memory")
	}
	if err != 0 || p != v {
		print("runtime: mmap heap(", v, ", ", n, ") returned ", p, ", ", err, "\n")
		throw("runtime: cannot map heap pages in arena address space")
	}
}

func needZeroAfterSysUnusedOS() bool {
	return true
}

// mmap returns the C errno value as its second result.
//
//go:nosplit
func mmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (unsafe.Pointer, int) {
	args := struct {
		addr            unsafe.Pointer
		n               uintptr
		prot, flags, fd int32
		off             uint32
		ret1            unsafe.Pointer
		ret2            int
	}{addr, n, prot, flags, fd, off, nil, 0}
	libcCall(unsafe.Pointer(abi.FuncPCABI0(mmap_trampoline)), unsafe.Pointer(&args))
	KeepAlive(addr) // Just for consistency. Hopefully addr is not a Go address.
	return args.ret1, args.ret2
}
func mmap_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func munmap(addr unsafe.Pointer, n uintptr) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(munmap_trampoline)), unsafe.Pointer(&addr))
	KeepAlive(addr) // Just for consistency. Hopefully addr is not a Go address.
}
func munmap_trampoline()

// mprotect returns 0 or the C errno value.
//
//go:nosplit
//go:cgo_unsafe_args
func mprotect(addr unsafe.Pointer, n uintptr, prot int32) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(mprotect_trampoline)), unsafe.Pointer(&addr))
	KeepAlive(addr) // Just for consistency. Hopefully addr is not a Go address.
	return ret
}
func mprotect_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func madvise(addr unsafe.Pointer, n uintptr, advice int32) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(madvise_trampoline)), unsafe.Pointer(&addr))
	KeepAlive(addr) // Just for consistency. Hopefully addr is not a Go address.
}
func madvise_trampoline()
