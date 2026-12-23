// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// System calls and other sys.stuff for AMD64, Cosmopolitan.
// System calls are implemented in Cosmopolitan Libc, this file
// contains trampolines that convert from Go to C calling convention.
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

// mstart_stub is the C ABI entry point for a pthread created by newosproc.
TEXT runtime·mstart_stub(SB),NOSPLIT|NOFRAME,$0
	PUSH_REGS_HOST_TO_ABI0()
	MOVQ	m_g0(DI), DX
	get_tls(CX)
	MOVQ	DX, g(CX)
	MOVQ	DX, R14
	CALL	runtime·mstart(SB)
	POP_REGS_HOST_TO_ABI0()
	XORL	AX, AX
	RET

TEXT runtime·pthread_attr_init_trampoline(SB),NOSPLIT,$0
	MOVQ	0(DI), DI
	CALL	pthread_attr_init(SB)
	RET

TEXT runtime·pthread_attr_setdetachstate_trampoline(SB),NOSPLIT,$0
	MOVL	8(DI), SI
	MOVQ	0(DI), DI
	CALL	pthread_attr_setdetachstate(SB)
	RET

TEXT runtime·pthread_attr_setstacksize_trampoline(SB),NOSPLIT,$0
	MOVQ	8(DI), SI
	MOVQ	0(DI), DI
	CALL	pthread_attr_setstacksize(SB)
	RET

TEXT runtime·pthread_attr_destroy_trampoline(SB),NOSPLIT,$0
	MOVQ	0(DI), DI
	CALL	pthread_attr_destroy(SB)
	RET

TEXT runtime·pthread_create_trampoline(SB),NOSPLIT,$0
	MOVQ	DI, BX
	MOVQ	8(BX), SI
	MOVQ	16(BX), DX
	MOVQ	24(BX), CX
	MOVQ	0(BX), DI
	CALL	pthread_create(SB)
	RET

// Bits of libcosmo's __hostos.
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

TEXT runtime·exit_trampoline(SB),NOSPLIT,$0
	MOVL	0(DI), DI		// arg 1 - exit status
	CALL	_Exit(SB)
	MOVL	$0xf1, 0xf1	// crash if _Exit returns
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
