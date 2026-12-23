// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// From libc/sysv/pib.h and libc/intrin/fds.h.
#define CosmoPib_fds_n	0x54
#define CosmoPib_fds_p	0x60
#define Fd__size	80
#define Fd_kind	0
#define Fd_handle	16
#define kFdFile	1

// From libc/nt/errors.h.
#define ERROR_NOT_LOCKED	158
#define ERROR_IO_PENDING	997

// The first byte that libcosmo's fcntl does not lock.
#define LOCK_OFFSET	0x7fffffff00000000

// Stack frame. It starts with a struct NtOverlapped.
#define ov_Internal	0
#define ov_InternalHigh	8
#define ov_Pointer	16
#define ov_hEvent	24
#define handle	32
#define flags	40
#define count	48
#define fd	52
#define result	56

// This runs on the system stack and follows the C calling convention.
TEXT ·libc_flock_windows_trampoline(SB),NOSPLIT,$64-0
	MOVL	DI, fd(SP)
	MOVQ	SI, flags(SP)
	CALL	__get_pib(SB)
	MOVL	fd(SP), DI
	CMPL	DI, CosmoPib_fds_n(AX)
	JCC	badfd
	MOVQ	CosmoPib_fds_p(AX), DX
	IMULQ	$Fd__size, DI
	ADDQ	DI, DX
	CMPB	Fd_kind(DX), $kFdFile
	JNE	badfd
	MOVQ	Fd_handle(DX), AX
	MOVQ	AX, handle(SP)

	CALL	CreateEventTls(SB)
	TESTQ	AX, AX
	JZ	noevent
	MOVQ	AX, ov_hEvent(SP)
	MOVQ	$0, ov_Internal(SP)
	MOVQ	$0, ov_InternalHigh(SP)
	MOVQ	$LOCK_OFFSET, AX
	MOVQ	AX, ov_Pointer(SP)

	// UnlockFileEx(handle, 0, 1, 0, &ov)
	MOVQ	handle(SP), DI
	XORL	SI, SI
	MOVL	$1, DX
	XORL	CX, CX
	LEAQ	ov_Internal(SP), R8
	CALL	UnlockFileEx(SB)
	TESTL	AX, AX
	JNZ	unlocked
	CALL	GetLastError(SB)
	CMPL	AX, $ERROR_NOT_LOCKED
	JNE	fail

unlocked:
	MOVQ	flags(SP), SI
	CMPQ	SI, $-1
	JEQ	ok

	// LockFileEx(handle, flags, 0, 1, 0, &ov)
	MOVQ	handle(SP), DI
	XORL	DX, DX
	MOVL	$1, CX
	XORL	R8, R8
	LEAQ	ov_Internal(SP), R9
	CALL	LockFileEx(SB)
	TESTL	AX, AX
	JNZ	ok
	CALL	GetLastError(SB)
	CMPL	AX, $ERROR_IO_PENDING
	JNE	fail

	// The lock is pending. Wait for it.
	// GetOverlappedResult(handle, &ov, &count, true)
	MOVQ	handle(SP), DI
	LEAQ	ov_Internal(SP), SI
	LEAQ	count(SP), DX
	MOVL	$1, CX
	CALL	GetOverlappedResult(SB)
	TESTL	AX, AX
	JZ	fail

ok:
	MOVQ	$0, result(SP)
	JMP	done

fail:
	// Set errno from GetLastError before anything can change it.
	CALL	__winerr(SB)
	MOVQ	AX, result(SP)

done:
	MOVQ	ov_hEvent(SP), DI
	CALL	CloseEventTls(SB)
	MOVQ	result(SP), AX
	RET

noevent:
	CALL	__winerr(SB)
	RET

badfd:
	// Libcosmo's flock makes the same check and sets errno to EBADF.
	MOVL	fd(SP), DI
	XORL	SI, SI
	CALL	flock(SB)
	RET
