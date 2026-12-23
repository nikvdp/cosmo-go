// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "funcdata.h"
#include "textflag.h"

// cosmoLinuxSyscall mediates a Linux amd64 SYSCALL instruction without ever
// entering the host kernel. The caller supplies the Linux register ABI:
// AX is the trap number and DI, SI, DX, R10, R8, R9 are the arguments.
// AX receives the raw result (negative errno on failure); DX is preserved.
//
// This path may run after entersyscall or without a g, so it is a static
// NOSPLIT chain through asmcgocall and a C-ABI assembly trampoline only.
// It preserves the Linux syscall-visible GP state. Assembly functions using
// x87, AVX, or mask registers are rejected by cmd/asm.
TEXT runtime·cosmoLinuxSyscall(SB),NOSPLIT,$192-0
	NO_LOCAL_POINTERS

	// Argument/result block passed to cosmoLinuxSyscallTrampoline.
	MOVQ	AX, 32(SP)
	MOVQ	DI, 40(SP)
	MOVQ	SI, 48(SP)
	MOVQ	DX, 56(SP)
	MOVQ	R10, 64(SP)
	MOVQ	R8, 72(SP)
	MOVQ	R9, 80(SP)
	MOVQ	$0, 88(SP)
	MOVQ	DX, 96(SP)

	MOVQ	BX, 104(SP)
	MOVQ	SI, 112(SP)
	MOVQ	DI, 120(SP)
	MOVQ	R8, 128(SP)
	MOVQ	R9, 136(SP)
	MOVQ	R10, 144(SP)
	MOVQ	R12, 152(SP)
	MOVQ	R13, 160(SP)
	MOVQ	R14, 168(SP)
	MOVQ	R15, 176(SP)

	MOVQ	$runtime·cosmoLinuxSyscallTrampoline(SB), AX
	MOVQ	AX, 0(SP)
	LEAQ	32(SP), AX
	MOVQ	AX, 8(SP)
	CALL	runtime·asmcgocall(SB)

	MOVQ	176(SP), R15
	MOVQ	168(SP), R14
	MOVQ	160(SP), R13
	MOVQ	152(SP), R12
	MOVQ	144(SP), R10
	MOVQ	136(SP), R9
	MOVQ	128(SP), R8
	MOVQ	120(SP), DI
	MOVQ	112(SP), SI
	MOVQ	104(SP), BX
	MOVQ	88(SP), AX
	MOVQ	96(SP), DX
	RET

// Called by asmcgocall using the Cosmopolitan C ABI. DI points to:
// trap, a1..a6, r1, r2. It writes r1 only; r2 was initialized by the bridge.
TEXT runtime·cosmoLinuxSyscallTrampoline(SB),NOSPLIT|NOFRAME,$0
	MOVQ	DI, BX
	MOVQ	0(BX), AX
	CMPQ	AX, $39
	JE	getpid_call
	CMPQ	AX, $60
	JE	exit_thread_call
	CMPQ	AX, $95
	JE	umask_call
	CMPQ	AX, $102
	JE	getuid_call
	CMPQ	AX, $104
	JE	getgid_call
	CMPQ	AX, $107
	JE	geteuid_call
	CMPQ	AX, $108
	JE	getegid_call
	CMPQ	AX, $110
	JE	getppid_call
	CMPQ	AX, $118
	JE	getresuid_call
	CMPQ	AX, $120
	JE	getresgid_call
	CMPQ	AX, $162
	JE	sync_call
	CMPQ	AX, $186
	JE	gettid_call
	CMPQ	AX, $231
	JE	exit_group_call
	MOVQ	$-38, AX	// -ENOSYS
	JMP	store_result

getpid_call:
	CALL	getpid(SB)
	MOVLQSX	AX, AX
	JMP	store_result
getppid_call:
	CALL	getppid(SB)
	MOVLQSX	AX, AX
	JMP	store_result
gettid_call:
	CALL	gettid(SB)
	MOVLQSX	AX, AX
	JMP	store_result
getuid_call:
	CALL	getuid(SB)
	MOVL	AX, AX
	JMP	store_result
geteuid_call:
	CALL	geteuid(SB)
	MOVL	AX, AX
	JMP	store_result
getgid_call:
	CALL	getgid(SB)
	MOVL	AX, AX
	JMP	store_result
getegid_call:
	CALL	getegid(SB)
	MOVL	AX, AX
	JMP	store_result
umask_call:
	MOVL	8(BX), DI
	CALL	umask(SB)
	MOVL	AX, AX
	JMP	store_result
getresuid_call:
	MOVQ	8(BX), DI
	MOVQ	16(BX), SI
	MOVQ	24(BX), DX
	CALL	getresuid(SB)
	JMP	check_errno
getresgid_call:
	MOVQ	8(BX), DI
	MOVQ	16(BX), SI
	MOVQ	24(BX), DX
	CALL	getresgid(SB)
check_errno:
	CMPL	AX, $-1
	JNE	store_int_result
	CALL	__errno_location(SB)
	MOVL	(AX), AX
	NEGQ	AX
	JMP	store_result
store_int_result:
	MOVLQSX	AX, AX
	JMP	store_result
sync_call:
	CALL	sync(SB)
	XORL	AX, AX
	JMP	store_result
exit_thread_call:
	TESTL	$1, __hostos(SB)	// _HOSTLINUX
	JZ	unsupported
	MOVL	8(BX), DI
	CALL	_Exit1(SB)
	MOVQ	$0, 0	// _Exit1 must not return.
exit_group_call:
	MOVL	8(BX), DI
	CALL	_Exit(SB)
	MOVQ	$0, 0	// _Exit must not return.
unsupported:
	MOVQ	$-38, AX
	JMP	store_result
store_result:
	MOVQ	AX, 56(BX)
	RET
