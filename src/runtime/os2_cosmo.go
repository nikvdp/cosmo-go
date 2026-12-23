// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

// This file contains thread parking, sleeping and clocks for Cosmopolitan.

package runtime

import (
	"internal/abi"
	"unsafe"
)

const _CLOCK_REALTIME = 0

//go:cgo_import_static clock_gettime
//go:cgo_import_static usleep
//go:cgo_import_static sched_yield
//go:cgo_import_static pthread_mutex_init
//go:cgo_import_static pthread_mutex_lock
//go:cgo_import_static pthread_mutex_unlock
//go:cgo_import_static pthread_condattr_init
//go:cgo_import_static pthread_condattr_setclock
//go:cgo_import_static pthread_cond_init
//go:cgo_import_static pthread_cond_timedwait
//go:cgo_import_static pthread_cond_signal

// CLOCK_MONOTONIC depends on the host. libcosmo sets it before calling main.
//
//go:cgo_import_static CLOCK_MONOTONIC
//go:linkname libc_CLOCK_MONOTONIC CLOCK_MONOTONIC
var libc_CLOCK_MONOTONIC int32

type timespec struct {
	tv_sec  int64
	tv_nsec int64
}

//go:nosplit
func (ts *timespec) setNsec(ns int64) {
	ts.tv_sec = ns / 1e9
	ts.tv_nsec = ns % 1e9
}

// The sizes and alignments of these types match libcosmo's pthread_mutex_t,
// pthread_cond_t and pthread_condattr_t.
type pthreadmutex struct {
	opaque [8]uint64
}

type pthreadcond struct {
	opaque [4]uint64
}

type pthreadcondattr struct {
	opaque [2]byte
}

// Threads park on a pthread condition variable rather than on libcosmo's
// futex, because on NetBSD hosts waiting on the futex is a busy loop.

//go:nosplit
func semacreate(mp *m) {
	if mp.initialized {
		return
	}
	mp.initialized = true
	if err := pthread_mutex_init(&mp.mutex, nil); err != 0 {
		throw("pthread_mutex_init")
	}
	var attr pthreadcondattr
	if err := pthread_condattr_init(&attr); err != 0 {
		throw("pthread_condattr_init")
	}
	if err := pthread_condattr_setclock(&attr, libc_CLOCK_MONOTONIC); err != 0 {
		throw("pthread_condattr_setclock")
	}
	if err := pthread_cond_init(&mp.cond, &attr); err != 0 {
		throw("pthread_cond_init")
	}
}

//go:nosplit
func semasleep(ns int64) int32 {
	gp := getg()
	mp := gp.m
	if gp == mp.gsignal {
		// sema sleep/wakeup are implemented with pthreads, which are not async-signal-safe.
		throw("semasleep on signal stack")
	}
	var deadline *timespec
	var ts timespec
	if ns >= 0 {
		ts.setNsec(nanotime() + ns)
		deadline = &ts
	}
	pthread_mutex_lock(&mp.mutex)
	for mp.count == 0 {
		if pthread_cond_timedwait(&mp.cond, &mp.mutex, deadline) == _ETIMEDOUT && mp.count == 0 {
			pthread_mutex_unlock(&mp.mutex)
			return -1
		}
	}
	mp.count--
	pthread_mutex_unlock(&mp.mutex)
	return 0
}

//go:nosplit
func semawakeup(mp *m) {
	if gp := getg(); gp == gp.m.gsignal {
		throw("semawakeup on signal stack")
	}
	pthread_mutex_lock(&mp.mutex)
	mp.count++
	pthread_cond_signal(&mp.cond)
	pthread_mutex_unlock(&mp.mutex)
}

// The read and write file descriptors used by the sigNote functions.
var sigNoteRead, sigNoteWrite int32

// sigNoteSetup initializes a single, there-can-only-be-one, async-signal-safe note.
//
// Notes are not async-signal-safe on cosmo because semawakeup uses pthreads.
// As on Darwin, the signal handler wakes up signal_recv through a pipe instead.
// See sigNoteSetup in os_darwin.go.
func sigNoteSetup(*note) {
	if sigNoteRead != 0 || sigNoteWrite != 0 {
		throw("duplicate sigNoteSetup")
	}
	// The read end must block until sigsend requests a wakeup. Only the
	// signal-handler write end is non-blocking.
	var errno int32
	sigNoteRead, sigNoteWrite, errno = pipe2(_O_CLOEXEC)
	if errno != 0 {
		throw("pipe failed")
	}
	flags, errno := fcntl(sigNoteWrite, _F_GETFL, 0)
	if errno != 0 || flags == -1 {
		throw("fcntl failed")
	}
	if _, errno = fcntl(sigNoteWrite, _F_SETFL, flags|_O_NONBLOCK); errno != 0 {
		throw("fcntl failed")
	}
}

// sigNoteWakeup wakes up a thread sleeping on a note created by sigNoteSetup.
func sigNoteWakeup(*note) {
	var b byte
	write(uintptr(sigNoteWrite), unsafe.Pointer(&b), 1)
}

// sigNoteSleep waits for a note created by sigNoteSetup to be woken.
func sigNoteSleep(*note) {
	for {
		var b byte
		entersyscallblock()
		n := read(sigNoteRead, unsafe.Pointer(&b), 1)
		exitsyscall()
		if n != -_EINTR {
			return
		}
	}
}

//go:nosplit
func nanotime1() int64 {
	var ts timespec
	clock_gettime(libc_CLOCK_MONOTONIC, &ts)
	return ts.tv_sec*1e9 + ts.tv_nsec
}

//go:nosplit
func walltime() (int64, int32) {
	var ts timespec
	clock_gettime(_CLOCK_REALTIME, &ts)
	return ts.tv_sec, int32(ts.tv_nsec)
}

// clock_gettime crashes if clock is not supported.
//
//go:nosplit
//go:cgo_unsafe_args
func clock_gettime(clock int32, ts *timespec) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(clock_gettime_trampoline)), unsafe.Pointer(&clock))
	KeepAlive(ts)
}
func clock_gettime_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func usleep(usec uint32) {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(usleep_trampoline)), unsafe.Pointer(&usec))
}
func usleep_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func usleep_no_g(usec uint32) {
	asmcgocall_no_g(unsafe.Pointer(abi.FuncPCABI0(usleep_trampoline)), unsafe.Pointer(&usec))
}

//go:nosplit
func osyield() {
	libcCall(unsafe.Pointer(abi.FuncPCABI0(sched_yield_trampoline)), nil)
}
func sched_yield_trampoline()

//go:nosplit
func osyield_no_g() {
	asmcgocall_no_g(unsafe.Pointer(abi.FuncPCABI0(sched_yield_trampoline)), nil)
}

//go:nosplit
//go:cgo_unsafe_args
func pthread_mutex_init(m *pthreadmutex, attr unsafe.Pointer) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_mutex_init_trampoline)), unsafe.Pointer(&m))
	KeepAlive(m)
	KeepAlive(attr)
	return ret
}
func pthread_mutex_init_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_mutex_lock(m *pthreadmutex) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_mutex_lock_trampoline)), unsafe.Pointer(&m))
	KeepAlive(m)
	return ret
}
func pthread_mutex_lock_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_mutex_unlock(m *pthreadmutex) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_mutex_unlock_trampoline)), unsafe.Pointer(&m))
	KeepAlive(m)
	return ret
}
func pthread_mutex_unlock_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_condattr_init(attr *pthreadcondattr) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_condattr_init_trampoline)), unsafe.Pointer(&attr))
	KeepAlive(attr)
	return ret
}
func pthread_condattr_init_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_condattr_setclock(attr *pthreadcondattr, clock int32) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_condattr_setclock_trampoline)), unsafe.Pointer(&attr))
	KeepAlive(attr)
	return ret
}
func pthread_condattr_setclock_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_cond_init(c *pthreadcond, attr *pthreadcondattr) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_cond_init_trampoline)), unsafe.Pointer(&c))
	KeepAlive(c)
	KeepAlive(attr)
	return ret
}
func pthread_cond_init_trampoline()

// pthread_cond_timedwait waits forever if deadline is nil. In libcosmo that
// is the definition of pthread_cond_wait.
//
//go:nosplit
//go:cgo_unsafe_args
func pthread_cond_timedwait(c *pthreadcond, m *pthreadmutex, deadline *timespec) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_cond_timedwait_trampoline)), unsafe.Pointer(&c))
	KeepAlive(c)
	KeepAlive(m)
	KeepAlive(deadline)
	return ret
}
func pthread_cond_timedwait_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_cond_signal(c *pthreadcond) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_cond_signal_trampoline)), unsafe.Pointer(&c))
	KeepAlive(c)
	return ret
}
func pthread_cond_signal_trampoline()
