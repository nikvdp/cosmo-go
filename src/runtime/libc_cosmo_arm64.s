// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Calls from Go into Cosmopolitan libc.
// Except for cosmoTLSBase, all of these must be called on the g0 stack
// with the C calling convention (use libcCall).

#include "textflag.h"

// cosmoTLSBase returns libcosmo's thread pointer in R0.
// It clobbers only R0, R27 and LR.
//
// libcosmo initially keeps its thread pointer in TPIDR_EL0, except on macOS,
// where startup switches it to a pthread key. cosmo_dlopen may also hand
// TPIDR_EL0 to the host libc. In either foreign mode, libcosmo's getter finds
// its thread pointer without relying on R28, which Go uses for g.
TEXT runtime·cosmoTLSBase(SB),NOSPLIT,$0
	MOVD	$__tls_foreign(SB), R0
	LDARB	(R0), R0
	CBNZ	R0, foreign
	// The Cosmopolitan toolchain rewrites MRS TPIDR_EL0 instructions
	// to read R28, except in this libcosmo function.
	BL	__tls_read_tpidr(SB)
	RET
foreign:
	BL	__get_tls_x0(SB)
	RET

TEXT runtime·read_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 buf
	MOVW	16(R0), R2		// arg 3 count
	MOVW	0(R0), R0		// arg 1 fd
	BL	read(SB)
	CMPW	$0, R0
	BGE	noerr
	BL	__errno_location(SB)
	MOVW	(R0), R0
	NEG	R0, R0			// caller expects negative errno value
noerr:
	RET

TEXT runtime·write_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 buf
	MOVW	16(R0), R2		// arg 3 count
	MOVW	0(R0), R0		// arg 1 fd
	BL	write(SB)
	CMPW	$0, R0
	BGE	noerr
	BL	__errno_location(SB)
	MOVW	(R0), R0
	NEG	R0, R0			// caller expects negative errno value
noerr:
	RET

TEXT runtime·pipe2_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1		// arg 2 flags
	MOVD	0(R0), R0		// arg 1 filedes
	BL	pipe2(SB)
	CMPW	$0, R0
	BEQ	noerr
	BL	__errno_location(SB)
	MOVW	(R0), R0
	NEG	R0, R0			// caller expects negative errno value
noerr:
	RET

// syscall calls a function in libc on behalf of the syscall package.
// syscall takes a pointer to a struct like:
// struct {
//	fn    uintptr
//	a1    uintptr
//	a2    uintptr
//	a3    uintptr
//	r1    uintptr
//	r2    uintptr
//	err   uintptr
// }
//
// syscall expects a 32-bit result and tests for 32-bit -1
// to decide there was an error.
TEXT runtime·syscall(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3

	BL	(R11)

	MOVD	R0, (4*8)(R19)		// r1
	MOVD	R1, (5*8)(R19)		// r2

	CMPW	$-1, R0
	BNE	ok

	// Get error code from libc.
	BL	__errno_location(SB)
	MOVW	(R0), R0
	MOVD	R0, (6*8)(R19)		// err

ok:
	RET

// syscallX is like syscall but expects a 64-bit result
// and tests for 64-bit -1 to decide there was an error.
TEXT runtime·syscallX(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3

	BL	(R11)

	MOVD	R0, (4*8)(R19)		// r1
	MOVD	R1, (5*8)(R19)		// r2

	CMP	$-1, R0
	BNE	ok

	// Get error code from libc.
	BL	__errno_location(SB)
	MOVW	(R0), R0
	MOVD	R0, (6*8)(R19)		// err

ok:
	RET

// syscallPtr is like syscallX except that the libc function reports an
// error by returning NULL and setting errno.
TEXT runtime·syscallPtr(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3

	BL	(R11)

	MOVD	R0, (4*8)(R19)		// r1
	MOVD	R1, (5*8)(R19)		// r2

	CBNZ	R0, ok

	// Get error code from libc.
	BL	__errno_location(SB)
	MOVW	(R0), R0
	MOVD	R0, (6*8)(R19)		// err

ok:
	RET

// syscall6 calls a function in libc on behalf of the syscall package.
// syscall6 takes a pointer to a struct like:
// struct {
//	fn    uintptr
//	a1    uintptr
//	a2    uintptr
//	a3    uintptr
//	a4    uintptr
//	a5    uintptr
//	a6    uintptr
//	r1    uintptr
//	r2    uintptr
//	err   uintptr
// }
//
// syscall6 expects a 32-bit result and tests for 32-bit -1
// to decide there was an error.
TEXT runtime·syscall6(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3
	MOVD	(4*8)(R19), R3		// a4
	MOVD	(5*8)(R19), R4		// a5
	MOVD	(6*8)(R19), R5		// a6

	BL	(R11)

	MOVD	R0, (7*8)(R19)		// r1
	MOVD	R1, (8*8)(R19)		// r2

	CMPW	$-1, R0
	BNE	ok

	// Get error code from libc.
	BL	__errno_location(SB)
	MOVW	(R0), R0
	MOVD	R0, (9*8)(R19)		// err

ok:
	RET

// syscall6X is like syscall6 but expects a 64-bit result
// and tests for 64-bit -1 to decide there was an error.
TEXT runtime·syscall6X(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args

	MOVD	(0*8)(R19), R11		// fn
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3
	MOVD	(4*8)(R19), R3		// a4
	MOVD	(5*8)(R19), R4		// a5
	MOVD	(6*8)(R19), R5		// a6

	BL	(R11)

	MOVD	R0, (7*8)(R19)		// r1
	MOVD	R1, (8*8)(R19)		// r2

	CMP	$-1, R0
	BNE	ok

	// Get error code from libc.
	BL	__errno_location(SB)
	MOVW	(R0), R0
	MOVD	R0, (9*8)(R19)		// err

ok:
	RET

// syscall9 calls a function in libc with nine arguments. The first eight are
// passed in registers and a9 is passed on the stack per the AArch64 C ABI.
TEXT runtime·syscall9(SB),NOSPLIT,$16
	MOVD	R0, R19			// pointer to args
	MOVD	(0*8)(R19), R11		// fn
	MOVD	(9*8)(R19), R12		// a9
	MOVD	R12, (RSP)
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3
	MOVD	(4*8)(R19), R3		// a4
	MOVD	(5*8)(R19), R4		// a5
	MOVD	(6*8)(R19), R5		// a6
	MOVD	(7*8)(R19), R6		// a7
	MOVD	(8*8)(R19), R7		// a8
	BL	(R11)
	MOVD	R0, (10*8)(R19)
	MOVD	R1, (11*8)(R19)
	CMPW	$-1, R0
	BNE	ok
	BL	__errno_location(SB)
	MOVW	(R0), R0
	MOVD	R0, (12*8)(R19)
ok:
	RET

// syscall9X is like syscall9 but checks a 64-bit result for -1.
TEXT runtime·syscall9X(SB),NOSPLIT,$16
	MOVD	R0, R19			// pointer to args
	MOVD	(0*8)(R19), R11		// fn
	MOVD	(9*8)(R19), R12		// a9
	MOVD	R12, (RSP)
	MOVD	(1*8)(R19), R0		// a1
	MOVD	(2*8)(R19), R1		// a2
	MOVD	(3*8)(R19), R2		// a3
	MOVD	(4*8)(R19), R3		// a4
	MOVD	(5*8)(R19), R4		// a5
	MOVD	(6*8)(R19), R5		// a6
	MOVD	(7*8)(R19), R6		// a7
	MOVD	(8*8)(R19), R7		// a8
	BL	(R11)
	MOVD	R0, (10*8)(R19)
	MOVD	R1, (11*8)(R19)
	CMP	$-1, R0
	BNE	ok
	BL	__errno_location(SB)
	MOVW	(R0), R0
	MOVD	R0, (12*8)(R19)
ok:
	RET
