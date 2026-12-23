// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"internal/runtime/atomic"
	"unsafe"
)

type mOS struct {
	initialized bool
	mutex       pthreadmutex
	cond        pthreadcond
	count       int

	// signalLock serializes signalM with the exit of the target thread.
	signalLock atomic.Uint32
}

//go:cgo_import_static pthread_create
//go:cgo_import_static pthread_attr_init
//go:cgo_import_static pthread_attr_setdetachstate
//go:cgo_import_static pthread_attr_setstacksize
//go:cgo_import_static pthread_attr_destroy

func getCPUCount() int32 {
	if n := sysconf(__SC_NPROCESSORS_ONLN); n > 0 {
		return n
	}
	return 1
}

func osinit() {
	numCPUStartup = getCPUCount()
	physPageSize = uintptr(getpagesize())
	osArchInit()
}

//go:nosplit
func readRandom(r []byte) int {
	arc4random_buf(unsafe.Pointer(&r[0]), uintptr(len(r)))
	return len(r)
}

// goenvs reads the C environ variable rather than using goenvs_unix,
// because on Windows hosts envp does not immediately follow argv.
func goenvs() {
	envp := libcEnviron()
	n := int32(0)
	for argv_index(envp, n) != nil {
		n++
	}

	envs = make([]string, n)
	for i := int32(0); i < n; i++ {
		envs[i] = gostring(argv_index(envp, i))
	}
}

const (
	_PTHREAD_CREATE_DETACHED = 1
	cosmoThreadStackSize     = 512 << 10
)

type pthreadattr struct {
	opaque [9]uintptr
}

// newosproc is the fallback for configurations where runtime/cgo's pure-Go
// thread hook is unavailable. Normal cosmo executables take that hook in
// newm1, but both paths use the same libcosmo pthread ABI and system stack.
//
// May run with m.p==nil, so write barriers are not allowed.
//
//go:nowritebarrierrec
func newosproc(mp *m) {
	var attr pthreadattr
	var thread pthread
	var oset sigset

	if pthread_attr_init(&attr) != 0 ||
		pthread_attr_setdetachstate(&attr, _PTHREAD_CREATE_DETACHED) != 0 ||
		pthread_attr_setstacksize(&attr, cosmoThreadStackSize) != 0 {
		writeErrStr(failthreadcreate)
		exit(1)
	}
	mp.g0.stack.hi = cosmoThreadStackSize

	sigprocmask(_SIG_SETMASK, &sigset_all, &oset)
	err := retryOnEAGAIN(func() int32 {
		return pthread_create(&thread, &attr, abi.FuncPCABI0(mstart_stub), unsafe.Pointer(mp))
	})
	sigprocmask(_SIG_SETMASK, &oset, nil)
	pthread_attr_destroy(&attr)
	if err != 0 {
		print("runtime: failed to create new OS thread (have ", mcount(), " already; errno=", err, ")\n")
		if err == _EAGAIN {
			println("runtime: may need to increase max user processes (ulimit -u)")
		}
		throw("newosproc")
	}
}

// newosproc0 is used during C archive/shared-library startup when no
// runtime/cgo thread hook is installed yet.
//
//go:nosplit
//go:nowritebarrierrec
func newosproc0(stacksize uintptr, fn unsafe.Pointer) {
	var attr pthreadattr
	var thread pthread

	if stacksize < cosmoThreadStackSize {
		stacksize = cosmoThreadStackSize
	}
	if pthread_attr_init(&attr) != 0 ||
		pthread_attr_setdetachstate(&attr, _PTHREAD_CREATE_DETACHED) != 0 ||
		pthread_attr_setstacksize(&attr, stacksize) != 0 {
		writeErrStr(failthreadcreate)
		exit(1)
	}
	err := pthread_create(&thread, &attr, uintptr(fn), nil)
	pthread_attr_destroy(&attr)
	if err != 0 {
		writeErrStr(failthreadcreate)
		exit(1)
	}
}

// Cosmo threads are always pthread-created on system-owned stacks, so mstart
// returns to pthread_create's entry wrapper and never calls exitThread.
func exitThread(wait *atomic.Uint32) {
	throw("exitThread reached on system-allocated cosmo stack")
}

// mstart_stub is the C ABI entry point for newosproc.
func mstart_stub()

//go:nosplit
//go:cgo_unsafe_args
func pthread_attr_init(attr *pthreadattr) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_attr_init_trampoline)), unsafe.Pointer(&attr))
	KeepAlive(attr)
	return ret
}
func pthread_attr_init_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_attr_setdetachstate(attr *pthreadattr, state int32) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_attr_setdetachstate_trampoline)), unsafe.Pointer(&attr))
	KeepAlive(attr)
	return ret
}
func pthread_attr_setdetachstate_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_attr_setstacksize(attr *pthreadattr, size uintptr) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_attr_setstacksize_trampoline)), unsafe.Pointer(&attr))
	KeepAlive(attr)
	return ret
}
func pthread_attr_setstacksize_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_attr_destroy(attr *pthreadattr) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_attr_destroy_trampoline)), unsafe.Pointer(&attr))
	KeepAlive(attr)
	return ret
}
func pthread_attr_destroy_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_create(thread *pthread, attr *pthreadattr, start uintptr, arg unsafe.Pointer) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_create_trampoline)), unsafe.Pointer(&thread))
	KeepAlive(thread)
	KeepAlive(attr)
	KeepAlive(arg)
	return ret
}
func pthread_create_trampoline()

//go:nosplit
func libpreinit() {
}

// Called to initialize a new m (including the bootstrap m).
// Called on the parent thread (main thread in case of bootstrap), can allocate memory.
func mpreinit(mp *m) {
	// libcosmo rejects signal stacks smaller than 32 KB, and uses part of
	// the stack itself to translate the host's signal frame.
	mp.gsignal = malg(64 * 1024)
	mp.gsignal.m = mp
}

// Called to initialize a new m (including the bootstrap m).
// Called on the new thread, can not allocate memory.
func minit() {
	getg().m.procid = uint64(pthread_self())
	minitSignals()
}

// Called from dropm to undo the effect of an minit.
//
//go:nosplit
func unminit() {
	unminitSignals()
	unminitSignalTarget(getg().m)
}

// Called from mexit, but not from dropm, to undo the effect of thread-owned
// resources in minit, semacreate, or elsewhere. Do not take locks after calling this.
//
// This always runs without a P, so //go:nowritebarrierrec is required.
//
//go:nowritebarrierrec
func mdestroy(mp *m) {
}
