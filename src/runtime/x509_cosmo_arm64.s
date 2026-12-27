// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// Called on g0 by libcCall; fn is an SDK ABI/TLS-preserving thunk.
TEXT runtime·syscall_x509(SB),NOSPLIT,$0
	SUB	$16, RSP
	MOVD	R0, (RSP)
	MOVD	0(R0), R12
	MOVD	16(R0), R1
	MOVD	24(R0), R2
	MOVD	32(R0), R3
	MOVD	40(R0), R4
	FMOVD	48(R0), F0
	MOVD	8(R0), R0
	BL	(R12)
	MOVD	(RSP), R2
	ADD	$16, RSP
	MOVD	R0, 56(R2)
	RET
