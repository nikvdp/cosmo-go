// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	_ "unsafe" // for go:linkname
)

// libcosmo presents signals the way Linux does on every host: it translates
// signal numbers, signal sets, siginfo and ucontext on the way in, and copies
// changes to the ucontext back to the host's signal frame on the way out.
// It does not translate flags, sigprocmask operations or si_code values.
// Those are variables that libcosmo sets for the current host before main.

const (
	_SIGHUP    = 0x1
	_SIGINT    = 0x2
	_SIGQUIT   = 0x3
	_SIGILL    = 0x4
	_SIGTRAP   = 0x5
	_SIGABRT   = 0x6
	_SIGBUS    = 0x7
	_SIGFPE    = 0x8
	_SIGKILL   = 0x9
	_SIGUSR1   = 0xa
	_SIGSEGV   = 0xb
	_SIGUSR2   = 0xc
	_SIGPIPE   = 0xd
	_SIGALRM   = 0xe
	_SIGTERM   = 0xf
	_SIGCHLD   = 0x11
	_SIGCONT   = 0x12
	_SIGSTOP   = 0x13
	_SIGTSTP   = 0x14
	_SIGTTIN   = 0x15
	_SIGTTOU   = 0x16
	_SIGURG    = 0x17
	_SIGXCPU   = 0x18
	_SIGXFSZ   = 0x19
	_SIGVTALRM = 0x1a
	_SIGPROF   = 0x1b
	_SIGWINCH  = 0x1c
	_SIGIO     = 0x1d
	_SIGSYS    = 0x1f

	// Some hosts have no signals above 32.
	_NSIG = 33

	// These have the same value on all hosts.
	_BUS_ADRERR  = 0x2
	_SEGV_MAPERR = 0x1
	_SEGV_ACCERR = 0x2

	_ITIMER_PROF = 0x2

	_HOSTXNU = 8
)

//go:cgo_import_static SIG_BLOCK
//go:cgo_import_static SIG_UNBLOCK
//go:cgo_import_static SIG_SETMASK
//go:cgo_import_static SA_SIGINFO
//go:cgo_import_static SA_ONSTACK
//go:cgo_import_static SA_RESTART
//go:cgo_import_static SS_DISABLE
//go:cgo_import_static SI_USER
//go:cgo_import_static SI_TKILL
//go:cgo_import_static FPE_INTDIV
//go:cgo_import_static FPE_INTOVF

//go:linkname _SIG_BLOCK SIG_BLOCK
//go:linkname _SIG_UNBLOCK SIG_UNBLOCK
//go:linkname _SIG_SETMASK SIG_SETMASK
//go:linkname _SA_SIGINFO SA_SIGINFO
//go:linkname _SA_ONSTACK SA_ONSTACK
//go:linkname _SA_RESTART SA_RESTART
//go:linkname _SS_DISABLE SS_DISABLE
//go:linkname _SI_USER SI_USER
//go:linkname _SI_TKILL SI_TKILL
//go:linkname _FPE_INTDIV FPE_INTDIV
//go:linkname _FPE_INTOVF FPE_INTOVF

var (
	_SIG_BLOCK   int32
	_SIG_UNBLOCK int32
	_SIG_SETMASK int32

	_SA_SIGINFO uint32
	_SA_ONSTACK uint32
	_SA_RESTART uint32

	_SS_DISABLE int32

	_SI_USER  int32
	_SI_TKILL int32

	_FPE_INTDIV uintptr
	_FPE_INTOVF uintptr
)

type sigset uint64

var sigset_all = ^sigset(0)

type sigactiont struct {
	sa_handler  uintptr
	sa_flags    uint32
	pad_cgo_0   [4]byte
	sa_restorer uintptr
	sa_mask     sigset
}

type siginfo struct {
	si_signo  int32
	si_errno  int32
	si_code   int32
	pad_cgo_0 [4]byte
	// below here is a union; si_addr is the only field we use
	si_addr uint64
	_       [104]byte
}

type stackt struct {
	ss_sp     uintptr
	ss_flags  int32
	pad_cgo_0 [4]byte
	ss_size   uintptr
}

type timeval struct {
	tv_sec  int64
	tv_usec int64
}

func (tv *timeval) set_usec(x int32) {
	tv.tv_usec = int64(x)
}

type itimerval struct {
	it_interval timeval
	it_value    timeval
}

// sigtramp is the callback from libcosmo when a signal is received.
// It is called with the C calling convention.
func sigtramp()

//go:nosplit
//go:nowritebarrierrec
func setsig(i uint32, fn uintptr) {
	var sa sigactiont
	sa.sa_flags = _SA_ONSTACK | _SA_RESTART
	// SA_SIGINFO should not be set when assigning SIG_DFL or SIG_IGN
	if fn != _SIG_DFL && fn != _SIG_IGN {
		sa.sa_flags |= _SA_SIGINFO
	}
	sa.sa_mask = sigset_all
	if fn == abi.FuncPCABIInternal(sighandler) {
		fn = abi.FuncPCABI0(sigtramp)
	}
	sa.sa_handler = fn
	sigaction(i, &sa, nil)
}

//go:nosplit
//go:nowritebarrierrec
func setsigstack(i uint32) {
	var sa sigactiont
	sigaction(i, nil, &sa)
	if sa.sa_flags&_SA_ONSTACK != 0 {
		return
	}
	sa.sa_flags |= _SA_ONSTACK
	sigaction(i, &sa, nil)
}

//go:nosplit
//go:nowritebarrierrec
func getsig(i uint32) uintptr {
	var sa sigactiont
	sigaction(i, nil, &sa)
	return sa.sa_handler
}

// setSignalstackSP sets the ss_sp field of a stackt.
//
//go:nosplit
func setSignalstackSP(s *stackt, sp uintptr) {
	s.ss_sp = sp
}

//go:nosplit
//go:nowritebarrierrec
func sigaddset(mask *sigset, i int) {
	*mask |= 1 << (uint32(i) - 1)
}

func sigdelset(mask *sigset, i int) {
	*mask &^= 1 << (uint32(i) - 1)
}

// sigFromUser reports whether the signal was sent because of a call
// to kill, pthread_kill or raise.
//
//go:nosplit
func (c *sigctxt) sigFromUser() bool {
	code := int32(c.sigcode())
	if code == _SI_USER || code == _SI_TKILL {
		return true
	}
	// macOS uses 0, not the SI_USER value in its headers.
	return code == 0 && libc_hostos&_HOSTXNU != 0
}

// sigFromSeccomp reports whether the signal was sent from seccomp.
//
//go:nosplit
func (c *sigctxt) sigFromSeccomp() bool {
	return false
}

func setProcessCPUProfiler(hz int32) {
	setProcessCPUProfilerTimer(hz)
}

func setThreadCPUProfiler(hz int32) {
	setThreadCPUProfilerHz(hz)
}

//go:nosplit
func validSIGPROF(mp *m, c *sigctxt) bool {
	return true
}

// signalM sends sig to mp. It does nothing if mp has no thread.
//
// libcosmo's pthread_kill uses memory that is freed when the thread exits,
// so signalLock keeps the thread from leaving unminit during the call.
func signalM(mp *m, sig int) {
	lockSignalTarget(mp)
	if sig == sigPreempt && hostIsWindows() {
		// Cosmopolitan 5.1 delivers a signal raised by the target thread on
		// that thread's current stack even when the handler uses SA_ONSTACK.
		// Keep the cooperative stack-guard request, but don't send an unsafe
		// asynchronous preemption signal on Windows.
		if mp.signalPending.CompareAndSwap(1, 0) {
			pendingPreemptSignals.Add(-1)
		}
	} else if mp.procid != 0 {
		pthread_kill(pthread(mp.procid), uint32(sig))
	} else if sig == sigPreempt && mp.signalPending.CompareAndSwap(1, 0) {
		// The signal that preemptM counted will never arrive.
		pendingPreemptSignals.Add(-1)
	}
	mp.signalLock.Store(0)
}

// unminitSignalTarget clears mp.procid, after which signalM no longer
// signals the current thread.
//
//go:nosplit
func unminitSignalTarget(mp *m) {
	lockSignalTarget(mp)
	mp.procid = 0
	mp.signalLock.Store(0)
}

//go:nosplit
func lockSignalTarget(mp *m) {
	for !mp.signalLock.CompareAndSwap(0, 1) {
		osyield_no_g()
	}
}

// sigPerThreadSyscall is only used on linux, so we assign a bogus signal
// number.
const sigPerThreadSyscall = 1 << 31

//go:nosplit
func runPerThreadSyscall() {
	throw("runPerThreadSyscall only valid on linux")
}
