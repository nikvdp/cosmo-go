// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime

import (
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

// Cosmopolitan programs always link runtime/cgo, which creates all threads.
// See newm1 and libInit.

//go:nowritebarrierrec
func newosproc(mp *m) {
	throw("newosproc")
}

func newosproc0(stacksize uintptr, fn unsafe.Pointer) {
	throw("newosproc0")
}

func exitThread(wait *atomic.Uint32) {
	throw("exitThread")
}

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
