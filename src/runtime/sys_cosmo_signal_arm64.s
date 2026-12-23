// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64
//
// Signal handling for arm64, Cosmopolitan.
//

#include "go_asm.h"
#include "go_tls.h"
#include "tls_arm64.h"
#include "textflag.h"
#include "cgo/abi_arm64.h"

TEXT runtime·sigfwd(SB),NOSPLIT,$0-32
	// libcosmo keeps its thread pointer in R28, which is g in Go code.
	MRS_TPIDR_R0
	MOVD	R0, g
	MOVW	sig+8(FP), R0
	MOVD	info+16(FP), R1
	MOVD	ctx+24(FP), R2
	MOVD	fn+0(FP), R11
	BL	(R11)
	BL	runtime·load_g(SB)
	RET

// Called using C ABI.
TEXT runtime·sigtramp(SB),NOSPLIT|TOPFRAME,$192
	// Save callee-save registers in the case of signal forwarding.
	// Please refer to https://golang.org/issue/31827 .
	SAVE_R19_TO_R28(8*4)
	SAVE_F8_TO_F15(8*14)

	// R28 is g if the signal interrupted Go code, but not if it
	// interrupted C code. Load g from TLS, which works for both.
	// Save all signal arguments because runtime·load_g is a call.
	MOVW	R0, 8(RSP)		// signum
	MOVD	R1, 16(RSP)		// siginfo
	MOVD	R2, 24(RSP)		// ucontext
	BL	runtime·load_g(SB)

	// Restore the signal arguments.
	MOVW	8(RSP), R0
	MOVD	16(RSP), R1
	MOVD	24(RSP), R2
	BL	runtime·sigtrampgo<ABIInternal>(SB)

	// Restore callee-save registers.
	RESTORE_R19_TO_R28(8*4)
	RESTORE_F8_TO_F15(8*14)

	RET

//
// These trampolines help convert from Go calling convention to C calling convention.
// They should be called with asmcgocall.
// A pointer to the arguments is passed in R0.
TEXT runtime·sigaction_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - new
	MOVD	16(R0), R2		// arg 3 - old
	MOVW	0(R0), R0		// arg 1 - sig
	BL	sigaction(SB)
	CBZW	R0, 3(PC)
	MOVD	$0, R0			// crash on failure
	MOVD	R0, (R0)
	RET

TEXT runtime·sigprocmask_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - new
	MOVD	16(R0), R2		// arg 3 - old
	MOVW	0(R0), R0		// arg 1 - how
	BL	pthread_sigmask(SB)
	CBZW	R0, 3(PC)
	MOVD	$0, R0			// crash on failure
	MOVD	R0, (R0)
	RET

TEXT runtime·sigaltstack_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - old
	MOVD	0(R0), R0		// arg 1 - new
	BL	sigaltstack(SB)
	CBZW	R0, 3(PC)
	MOVD	$0, R0			// crash on failure
	MOVD	R0, (R0)
	RET

TEXT runtime·pthread_kill_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1		// arg 2 - sig
	MOVD	0(R0), R0		// arg 1 - thread
	BL	pthread_kill(SB)
	RET

TEXT runtime·raise_trampoline(SB),NOSPLIT,$0
	MOVW	0(R0), R0		// arg 1 - sig
	BL	raise(SB)
	RET

TEXT runtime·raiseproc_trampoline(SB),NOSPLIT,$0
	MOVW	0(R0), R19		// signal, in a callee-save register
	BL	getpid(SB)		// arg 1 - pid
	MOVW	R19, R1			// arg 2 - signal
	BL	kill(SB)
	RET

TEXT runtime·setitimer_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - new
	MOVD	16(R0), R2		// arg 3 - old
	MOVW	0(R0), R0		// arg 1 - which
	BL	setitimer(SB)
	RET
