// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Signal handling for AMD64, Cosmopolitan.
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

// Bit from libcosmo's __hostos.
#define HOSTWINDOWS 4

TEXT runtime·sigfwd(SB),NOSPLIT,$0-32
	MOVQ	fn+0(FP),    AX
	MOVL	sig+8(FP),   DI
	MOVQ	info+16(FP), SI
	MOVQ	ctx+24(FP),  DX
	MOVQ	SP, BX		// callee-saved
	ANDQ	$~15, SP	// alignment for x86_64 ABI
	CALL	AX
	MOVQ	BX, SP
	RET

// Called using C ABI.
TEXT runtime·sigtramp(SB),NOSPLIT|TOPFRAME|NOFRAME,$0
	// Transition from C ABI to Go ABI.
	PUSH_REGS_HOST_TO_ABI0()

	// Set up ABIInternal environment: g in R14, cleared X15.
	get_tls(R12)
	MOVQ	g(R12), R14
	PXOR	X15, X15
#ifndef GOAMD64_v3
#ifndef GOAMD64_v4
	CMPB	internal∕cpu·X86+const_offsetX86HasAVX(SB), $1
	JNE	2(PC)
#endif
#endif
	VXORPS	X15, X15, X15

	// Windows can enter on the interrupted stack. Switch only when SP is
	// outside gsignal: resetting SP on the alternate stack would overwrite
	// libcosmo's live signal frame and the registers it must restore.
	XORQ	R12, R12
	MOVL	__hostos(SB), R13
	TESTL	$HOSTWINDOWS, R13
	JZ	windowsStackDone
	TESTQ	R14, R14
	JZ	windowsStackDone
	MOVQ	g_m(R14), R13
	TESTQ	R13, R13
	JZ	windowsStackDone
	MOVQ	m_gsignal(R13), R13
	MOVQ	(g_stack+stack_lo)(R13), R11
	CMPQ	SP, R11
	JCS	windowsStackSwitch
	MOVQ	(g_stack+stack_hi)(R13), R11
	CMPQ	SP, R11
	JHS	windowsStackSwitch
	JMP	windowsStackDone
windowsStackSwitch:
	MOVQ	SP, R12
	MOVQ	(g_stack+stack_hi)(R13), SP
	ANDQ	$~15, SP
windowsStackDone:
	// R12 is caller-clobbered by ABIInternal, so keep the original stack
	// pointer in a stack-resident marker on both paths.
	SUBQ	$16, SP
	MOVQ	R12, 0(SP)

	// Reserve space for spill slots.
	NOP	SP		// disable vet stack checking
	ADJSP	$24

	// Call into the Go signal handler.
	MOVQ	DI, AX	// sig
	MOVQ	SI, BX	// info
	MOVQ	DX, CX	// ctx
	CALL	·sigtrampgo<ABIInternal>(SB)

	ADJSP	$-24
	MOVQ	0(SP), R12
	TESTQ	R12, R12
	JNZ	windowsStackRestore
	ADDQ	$16, SP
	JMP	windowsStackRestored
windowsStackRestore:
	MOVQ	R12, SP
windowsStackRestored:

	POP_REGS_HOST_TO_ABI0()
	RET

//
// These trampolines help convert from Go calling convention to C calling convention.
// They should be called with asmcgocall.
// A pointer to the arguments is passed in DI.
TEXT runtime·sigaction_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 new
	MOVQ	16(DI), DX		// arg 3 old
	MOVL	0(DI), DI		// arg 1 sig
	CALL	sigaction(SB)
	TESTL	AX, AX
	JEQ	2(PC)
	MOVL	$0xf1, 0xf1  // crash
	RET

TEXT runtime·sigprocmask_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 new
	MOVQ	16(DI), DX		// arg 3 old
	MOVL	0(DI), DI		// arg 1 how
	CALL	pthread_sigmask(SB)
	TESTL	AX, AX
	JEQ	2(PC)
	MOVL	$0xf1, 0xf1  // crash
	RET

TEXT runtime·sigaltstack_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 old
	MOVQ	0(DI), DI		// arg 1 new
	CALL	sigaltstack(SB)
	TESTL	AX, AX
	JEQ	2(PC)
	MOVL	$0xf1, 0xf1  // crash
	RET

TEXT runtime·pthread_kill_trampoline(SB),NOSPLIT,$0
	MOVL	8(DI), SI		// arg 2 sig
	MOVQ	0(DI), DI		// arg 1 thread
	CALL	pthread_kill(SB)
	RET

TEXT runtime·raise_trampoline(SB),NOSPLIT,$0
	MOVL	0(DI), DI		// arg 1 sig
	CALL	raise(SB)
	RET

TEXT runtime·raiseproc_trampoline(SB),NOSPLIT,$0
	MOVL	0(DI), BX		// signal
	CALL	getpid(SB)
	MOVL	AX, DI			// arg 1 pid
	MOVL	BX, SI			// arg 2 signal
	CALL	kill(SB)
	RET

TEXT runtime·setitimer_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 new
	MOVQ	16(DI), DX		// arg 3 old
	MOVL	0(DI), DI		// arg 1 which
	CALL	setitimer(SB)
	RET
