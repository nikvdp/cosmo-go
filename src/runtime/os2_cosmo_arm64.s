// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

// Trampolines for the functions in mem_cosmo.go and os2_cosmo.go.
// They are called with asmcgocall. A pointer to the arguments is passed
// in R0, and a single int32 result is returned in R0.

#include "textflag.h"

TEXT runtime·mmap_trampoline(SB),NOSPLIT,$0
	MOVD	R0, R19			// R19 is callee-save
	MOVD	0(R19), R0		// arg 1 - addr
	MOVD	8(R19), R1		// arg 2 - len
	MOVW	16(R19), R2		// arg 3 - prot
	MOVW	20(R19), R3		// arg 4 - flags
	MOVW	24(R19), R4		// arg 5 - fd
	MOVWU	28(R19), R5		// arg 6 - offset
	CALL	mmap(SB)
	MOVD	$0, R1
	CMP	$-1, R0
	BNE	ok
	CALL	__errno_location(SB)
	MOVW	(R0), R1		// errno
	MOVD	$0, R0
ok:
	MOVD	R0, 32(R19)
	MOVD	R1, 40(R19)
	RET

TEXT runtime·munmap_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - len
	MOVD	0(R0), R0		// arg 1 - addr
	CALL	munmap(SB)
	CMPW	$0, R0
	BEQ	3(PC)
	MOVD	$0, R0			// crash on failure
	MOVD	R0, (R0)
	RET

TEXT runtime·mprotect_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - len
	MOVW	16(R0), R2		// arg 3 - prot
	MOVD	0(R0), R0		// arg 1 - addr
	CALL	mprotect(SB)
	CMPW	$0, R0
	BEQ	ok
	CALL	__errno_location(SB)
	MOVW	(R0), R0		// errno
ok:
	RET

TEXT runtime·madvise_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - len
	MOVW	16(R0), R2		// arg 3 - advice
	MOVD	0(R0), R0		// arg 1 - addr
	CALL	madvise(SB)
	// ignore failure - maybe pages are locked
	RET

TEXT runtime·clock_gettime_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - tp
	MOVW	0(R0), R0		// arg 1 - clock_id
	CALL	clock_gettime(SB)
	CMPW	$0, R0
	BEQ	3(PC)
	MOVD	$0, R0			// crash on failure
	MOVD	R0, (R0)
	RET

TEXT runtime·usleep_trampoline(SB),NOSPLIT,$0
	MOVWU	0(R0), R0		// arg 1 - usec (64 bits, zero-extended)
	CALL	usleep(SB)
	RET

TEXT runtime·sched_yield_trampoline(SB),NOSPLIT,$0
	CALL	sched_yield(SB)
	RET

TEXT runtime·pthread_mutex_init_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - attr
	MOVD	0(R0), R0		// arg 1 - mutex
	CALL	pthread_mutex_init(SB)
	RET

TEXT runtime·pthread_mutex_lock_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0		// arg 1 - mutex
	CALL	pthread_mutex_lock(SB)
	RET

TEXT runtime·pthread_mutex_unlock_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0		// arg 1 - mutex
	CALL	pthread_mutex_unlock(SB)
	RET

TEXT runtime·pthread_condattr_init_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0		// arg 1 - attr
	CALL	pthread_condattr_init(SB)
	RET

TEXT runtime·pthread_condattr_setclock_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1		// arg 2 - clock_id
	MOVD	0(R0), R0		// arg 1 - attr
	CALL	pthread_condattr_setclock(SB)
	RET

TEXT runtime·pthread_cond_init_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - attr
	MOVD	0(R0), R0		// arg 1 - cond
	CALL	pthread_cond_init(SB)
	RET

TEXT runtime·pthread_cond_timedwait_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - mutex
	MOVD	16(R0), R2		// arg 3 - abstime
	MOVD	0(R0), R0		// arg 1 - cond
	CALL	pthread_cond_timedwait(SB)
	RET

TEXT runtime·pthread_cond_signal_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0		// arg 1 - cond
	CALL	pthread_cond_signal(SB)
	RET
