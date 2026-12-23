// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

// Trampolines for the functions in mem_cosmo.go and os2_cosmo.go.
// See sys_cosmo_amd64.s for the calling convention.

#include "textflag.h"

TEXT runtime·mmap_trampoline(SB),NOSPLIT,$0
	MOVQ	DI, BX			// BX is callee-save
	MOVQ	0(BX), DI		// arg 1 - addr
	MOVQ	8(BX), SI		// arg 2 - len
	MOVL	16(BX), DX		// arg 3 - prot
	MOVL	20(BX), CX		// arg 4 - flags
	MOVL	24(BX), R8		// arg 5 - fd
	MOVL	28(BX), R9		// arg 6 - offset
	CALL	mmap(SB)
	XORL	DX, DX
	CMPQ	AX, $-1
	JNE	ok
	CALL	__errno_location(SB)
	MOVLQSX	(AX), DX		// errno
	XORL	AX, AX
ok:
	MOVQ	AX, 32(BX)
	MOVQ	DX, 40(BX)
	RET

TEXT runtime·munmap_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 - len
	MOVQ	0(DI), DI		// arg 1 - addr
	CALL	munmap(SB)
	TESTL	AX, AX
	JEQ	2(PC)
	MOVL	$0xf1, 0xf1  // crash
	RET

TEXT runtime·mprotect_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 - len
	MOVL	16(DI), DX		// arg 3 - prot
	MOVQ	0(DI), DI		// arg 1 - addr
	CALL	mprotect(SB)
	TESTL	AX, AX
	JEQ	ok
	CALL	__errno_location(SB)
	MOVL	(AX), AX		// errno
ok:
	RET

TEXT runtime·madvise_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 - len
	MOVL	16(DI), DX		// arg 3 - advice
	MOVQ	0(DI), DI		// arg 1 - addr
	CALL	madvise(SB)
	// ignore failure - maybe pages are locked
	RET

TEXT runtime·clock_gettime_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 - tp
	MOVL	0(DI), DI		// arg 1 - clock_id
	CALL	clock_gettime(SB)
	TESTL	AX, AX
	JEQ	2(PC)
	MOVL	$0xf1, 0xf1  // crash
	RET

TEXT runtime·usleep_trampoline(SB),NOSPLIT,$0
	MOVL	0(DI), DI		// arg 1 - usec (64 bits, zero-extended)
	CALL	usleep(SB)
	RET

TEXT runtime·sched_yield_trampoline(SB),NOSPLIT,$0
	CALL	sched_yield(SB)
	RET

TEXT runtime·pthread_mutex_init_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 - attr
	MOVQ	0(DI), DI		// arg 1 - mutex
	CALL	pthread_mutex_init(SB)
	RET

TEXT runtime·pthread_mutex_lock_trampoline(SB),NOSPLIT,$0
	MOVQ	0(DI), DI		// arg 1 - mutex
	CALL	pthread_mutex_lock(SB)
	RET

TEXT runtime·pthread_mutex_unlock_trampoline(SB),NOSPLIT,$0
	MOVQ	0(DI), DI		// arg 1 - mutex
	CALL	pthread_mutex_unlock(SB)
	RET

TEXT runtime·pthread_condattr_init_trampoline(SB),NOSPLIT,$0
	MOVQ	0(DI), DI		// arg 1 - attr
	CALL	pthread_condattr_init(SB)
	RET

TEXT runtime·pthread_condattr_setclock_trampoline(SB),NOSPLIT,$0
	MOVL	8(DI), SI		// arg 2 - clock_id
	MOVQ	0(DI), DI		// arg 1 - attr
	CALL	pthread_condattr_setclock(SB)
	RET

TEXT runtime·pthread_cond_init_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 - attr
	MOVQ	0(DI), DI		// arg 1 - cond
	CALL	pthread_cond_init(SB)
	RET

TEXT runtime·pthread_cond_timedwait_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 - mutex
	MOVQ	16(DI), DX		// arg 3 - abstime
	MOVQ	0(DI), DI		// arg 1 - cond
	CALL	pthread_cond_timedwait(SB)
	RET

TEXT runtime·pthread_cond_signal_trampoline(SB),NOSPLIT,$0
	MOVQ	0(DI), DI		// arg 1 - cond
	CALL	pthread_cond_signal(SB)
	RET
