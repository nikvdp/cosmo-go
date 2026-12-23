// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func testCosmoLinuxSyscall(trap uintptr) uintptr
TEXT ·testCosmoLinuxSyscall(SB),NOSPLIT,$0-16
	MOVD	trap+0(FP), R8
	BL	runtime·cosmoLinuxSyscall(SB)
	MOVD	R0, ret+8(FP)
	RET
