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
#define ERROR_LOCK_VIOLATION	33
#define ERROR_NOT_LOCKED	158
#define ERROR_IO_PENDING	997

// From libc/nt/enum/filelockflags.h.
#define LOCKFILE_FAIL_IMMEDIATELY	1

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
	JEQ	unlocked
	// Wine reports this error instead. It cannot mean that another file
	// has the lock, because UnlockFileEx looks only at the locks of handle.
	CMPL	AX, $ERROR_LOCK_VIOLATION
	JNE	fail

unlocked:
	CMPQ	flags(SP), $-1
	JEQ	ok

lock:
	// LockFileEx(handle, flags|LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &ov)
	MOVQ	handle(SP), DI
	MOVQ	flags(SP), SI
	ORL	$LOCKFILE_FAIL_IMMEDIATELY, SI
	XORL	DX, DX
	MOVL	$1, CX
	XORL	R8, R8
	LEAQ	ov_Internal(SP), R9
	CALL	LockFileEx(SB)
	TESTL	AX, AX
	JNZ	ok
	CALL	GetLastError(SB)
	CMPL	AX, $ERROR_IO_PENDING
	JNE	notlocked

	// The request is pending. Wait for its result, not for the lock.
	// GetOverlappedResult(handle, &ov, &count, true)
	MOVQ	handle(SP), DI
	LEAQ	ov_Internal(SP), SI
	LEAQ	count(SP), DX
	MOVL	$1, CX
	CALL	GetOverlappedResult(SB)
	TESTL	AX, AX
	JNZ	ok
	CALL	GetLastError(SB)

notlocked:
	CMPL	AX, $ERROR_LOCK_VIOLATION
	JNE	fail
	TESTL	$LOCKFILE_FAIL_IMMEDIATELY, flags(SP)
	JNZ	fail
	// Another file has the lock. SleepEx(10, false), then try again.
	MOVL	$10, DI
	XORL	SI, SI
	CALL	SleepEx(SB)
	JMP	lock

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
