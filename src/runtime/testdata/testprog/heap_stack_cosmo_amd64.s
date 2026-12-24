// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// Exercise a real libc syscall while SP is in an ordinary heap object.
// Unlike a mediated Go SYSCALL, this does not switch back to the system stack.
TEXT ·cosmoHeapStackYield(SB),NOSPLIT,$0-12
	MOVQ	top+0(FP), AX
	MOVQ	SP, R12
	ANDQ	$~15, AX
	MOVQ	AX, SP
	CALL	sched_yield(SB)
	MOVQ	R12, SP
	XORPS	X15, X15
	MOVL	AX, ret+8(FP)
	RET
