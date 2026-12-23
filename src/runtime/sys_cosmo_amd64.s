// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

//
// System calls and other sys.stuff for AMD64, Cosmopolitan.
// System calls are implemented in Cosmopolitan Libc, this file
// contains trampolines that convert from Go to C calling convention.
//

#include "textflag.h"

// Bits of libcosmo's __hostos.
#define HOSTWINDOWS	4
#define HOSTOPENBSD	16

TEXT runtime·settls(SB),NOSPLIT,$0
	// Nothing to do, libcosmo already set thread-local storage up.
	RET

//
// These trampolines help convert from Go calling convention to C calling convention.
// They should be called with asmcgocall.
// A pointer to the arguments is passed in DI.
// A single int32 result is returned in AX.
// (For more results, make an args/results structure.)
TEXT runtime·pthread_self_trampoline(SB),NOSPLIT,$0
	MOVQ	DI, BX			// BX is callee-save
	CALL	pthread_self(SB)
	MOVQ	AX, 0(BX)		// return value
	RET

// libcosmo's _Exit gives a Windows parent process a POSIX wait status
// (code<<8) rather than the exit code, so on Windows hosts call the
// function beneath it, which takes the exit code unchanged.
TEXT runtime·exit_trampoline(SB),NOSPLIT,$0
	MOVL	0(DI), DI		// arg 1 - exit status
	MOVL	__hostos(SB), AX
	TESTL	$HOSTWINDOWS, AX
	JNZ	windows
	CALL	_Exit(SB)
windows:
	CALL	TerminateThisProcess(SB)
	MOVL	$0xf1, 0xf1  // crash
	RET

TEXT runtime·openbsdStackAlloc_trampoline(SB),NOSPLIT,$0
	MOVL	__hostos(SB), AX
	TESTL	$HOSTOPENBSD, AX
	JNZ	openbsd
	MOVL	$1, AX
	RET
openbsd:
	MOVQ	8(DI), SI		// arg 2 - size
	MOVQ	0(DI), DI		// arg 1 - addr
	CALL	TellOpenbsdThisIsStackMemory(SB)
	MOVBLZX	AX, AX			// C bool result
	RET

TEXT runtime·open_trampoline(SB),NOSPLIT,$0
	MOVL	8(DI), SI		// arg 2 - flags
	MOVL	12(DI), DX		// arg 3 - mode
	MOVQ	0(DI), DI		// arg 1 - path
	XORL	AX, AX			// vararg: say "no float args"
	CALL	open(SB)
	RET

TEXT runtime·close_trampoline(SB),NOSPLIT,$0
	MOVL	0(DI), DI		// arg 1 - fd
	CALL	close(SB)
	RET

TEXT runtime·issetugid_trampoline(SB),NOSPLIT,$0
	CALL	issetugid(SB)
	RET

TEXT runtime·sysconf_trampoline(SB),NOSPLIT,$0
	MOVL	0(DI), DI		// arg 1 - name
	CALL	sysconf(SB)
	RET

TEXT runtime·getpagesize_trampoline(SB),NOSPLIT,$0
	CALL	getpagesize(SB)
	RET

TEXT runtime·arc4random_buf_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI		// arg 2 - nbytes
	MOVQ	0(DI), DI		// arg 1 - buf
	CALL	arc4random_buf(SB)
	RET

TEXT runtime·environ_trampoline(SB),NOSPLIT,$0
	MOVQ	environ(SB), AX
	MOVQ	AX, 0(DI)		// return value
	RET
