// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT runtime·syscall_x509(SB),NOSPLIT,$16
	MOVQ	(0*8)(DI), R11
	MOVQ	(2*8)(DI), SI
	MOVQ	(3*8)(DI), DX
	MOVQ	(4*8)(DI), CX
	MOVQ	(5*8)(DI), R8
	MOVQ	(6*8)(DI), X0
	MOVQ	DI, (SP)
	MOVQ	(1*8)(DI), DI
	XORL	AX, AX
	CALL	R11
	MOVQ	(SP), DI
	MOVQ	AX, (7*8)(DI)
	XORL	AX, AX
	RET
