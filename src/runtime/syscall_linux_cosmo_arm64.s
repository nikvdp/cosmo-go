// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "funcdata.h"
#include "textflag.h"

// cosmoLinuxSyscall mediates Linux arm64 SVC #0 without entering the host
// kernel. R8 is the trap number and R0..R5 are the arguments. R0 receives the
// raw result (negative errno on failure); R1 is preserved.
TEXT runtime·cosmoLinuxSyscall(SB),NOSPLIT,$400-0
	NO_LOCAL_POINTERS

	// Save the original register state before BL overwrites LR.
	STP	(R0, R1), 32(RSP)
	STP	(R2, R3), 48(RSP)
	STP	(R4, R5), 64(RSP)
	STP	(R6, R7), 80(RSP)
	STP	(R8, R9), 96(RSP)
	STP	(R10, R11), 112(RSP)
	STP	(R12, R13), 128(RSP)
	STP	(R14, R15), 144(RSP)
	STP	(R16, R17), 160(RSP)
	STP	(R19, R20), 176(RSP)
	STP	(R21, R22), 192(RSP)
	STP	(R23, R24), 208(RSP)
	STP	(R25, R26), 224(RSP)
	STP	(R27, g), 240(RSP)
	STP	(R29, R30), 256(RSP)
	MOVD	NZCV, R0
	MOVD	R0, 272(RSP)

	// Argument/result block: trap, a1..a6, r1, r2.
	MOVD	96(RSP), R0
	MOVD	R0, 304(RSP)
	MOVD	32(RSP), R0
	MOVD	R0, 312(RSP)
	MOVD	40(RSP), R0
	MOVD	R0, 320(RSP)
	MOVD	48(RSP), R0
	MOVD	R0, 328(RSP)
	MOVD	56(RSP), R0
	MOVD	R0, 336(RSP)
	MOVD	64(RSP), R0
	MOVD	R0, 344(RSP)
	MOVD	72(RSP), R0
	MOVD	R0, 352(RSP)
	MOVD	$0, R0
	MOVD	R0, 360(RSP)
	MOVD	40(RSP), R0
	MOVD	R0, 368(RSP)

	// ABI0 arm64 reserves 0(RSP) for the saved link register. Outgoing
	// arguments begin at 8(RSP); placing fn at 0(RSP) makes asmcgocall load the
	// argument block as a code pointer after its own frame setup.
	MOVD	$runtime·cosmoLinuxSyscallTrampoline(SB), R0
	MOVD	R0, 8(RSP)
	ADD	$304, RSP, R0
	MOVD	R0, 16(RSP)
	BL	runtime·asmcgocall(SB)

	// Restore general and condition state, retaining only R0/R1 results.
	MOVD	272(RSP), R0
	MOVD	R0, NZCV
	LDP	240(RSP), (R27, g)
	LDP	224(RSP), (R25, R26)
	LDP	208(RSP), (R23, R24)
	LDP	192(RSP), (R21, R22)
	LDP	176(RSP), (R19, R20)
	LDP	160(RSP), (R16, R17)
	LDP	144(RSP), (R14, R15)
	LDP	128(RSP), (R12, R13)
	LDP	112(RSP), (R10, R11)
	LDP	96(RSP), (R8, R9)
	LDP	80(RSP), (R6, R7)
	LDP	64(RSP), (R4, R5)
	LDP	48(RSP), (R2, R3)
	LDP	256(RSP), (R29, R30)
	MOVD	360(RSP), R0
	MOVD	368(RSP), R1
	RET

// Called by asmcgocall using the Cosmopolitan C ABI. R0 points to:
// trap, a1..a6, r1, r2.
TEXT runtime·cosmoLinuxSyscallTrampoline(SB),NOSPLIT,$16
	MOVD	R0, R19
	MOVD	0(R19), R8
	CMP	$81, R8
	BEQ	sync_call
	CMP	$93, R8
	BEQ	unsupported	// Per-thread exit is unsafe without runtime teardown.
	CMP	$94, R8
	BEQ	exit_group_call
	CMP	$148, R8
	BEQ	getresuid_call
	CMP	$150, R8
	BEQ	getresgid_call
	CMP	$166, R8
	BEQ	umask_call
	CMP	$172, R8
	BEQ	getpid_call
	CMP	$173, R8
	BEQ	getppid_call
	CMP	$174, R8
	BEQ	getuid_call
	CMP	$175, R8
	BEQ	geteuid_call
	CMP	$176, R8
	BEQ	getgid_call
	CMP	$177, R8
	BEQ	getegid_call
	CMP	$178, R8
	BEQ	gettid_call
	MOVD	$-38, R0	// -ENOSYS
	JMP	store_result

getpid_call:
	BL	getpid(SB)
	MOVW	R0, R0
	JMP	store_result
getppid_call:
	BL	getppid(SB)
	MOVW	R0, R0
	JMP	store_result
gettid_call:
	BL	gettid(SB)
	MOVW	R0, R0
	JMP	store_result
getuid_call:
	BL	getuid(SB)
	MOVWU	R0, R0
	JMP	store_result
geteuid_call:
	BL	geteuid(SB)
	MOVWU	R0, R0
	JMP	store_result
getgid_call:
	BL	getgid(SB)
	MOVWU	R0, R0
	JMP	store_result
getegid_call:
	BL	getegid(SB)
	MOVWU	R0, R0
	JMP	store_result
umask_call:
	MOVW	8(R19), R0
	BL	umask(SB)
	MOVWU	R0, R0
	JMP	store_result
getresuid_call:
	MOVD	8(R19), R0
	MOVD	16(R19), R1
	MOVD	24(R19), R2
	BL	getresuid(SB)
	JMP	check_errno
getresgid_call:
	MOVD	8(R19), R0
	MOVD	16(R19), R1
	MOVD	24(R19), R2
	BL	getresgid(SB)
check_errno:
	CMPW	$-1, R0
	BNE	store_int_result
	BL	__errno_location(SB)
	MOVWU	(R0), R0
	NEG	R0, R0
	JMP	store_result
store_int_result:
	MOVW	R0, R0
	JMP	store_result
sync_call:
	BL	sync(SB)
	MOVD	$0, R0
	JMP	store_result
exit_group_call:
	MOVW	8(R19), R0
	BL	_Exit(SB)
	MOVD	$0, R1
	MOVD	R1, (R1)	// _Exit must not return.
unsupported:
	MOVD	$-38, R0
	JMP	store_result
store_result:
	MOVD	R0, 56(R19)
	RET
