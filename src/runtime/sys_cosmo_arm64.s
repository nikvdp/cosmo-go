// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// System calls and other sys.stuff for arm64, Cosmopolitan.
// System calls are implemented in Cosmopolitan Libc, this file
// contains trampolines that convert from Go to C calling convention.
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_arm64.h"

// mstart_stub is the C ABI entry point for a pthread created by newosproc.
TEXT runtime·mstart_stub(SB),NOSPLIT,$160
	SAVE_R19_TO_R28(8)
	SAVE_F8_TO_F15(88)
	MOVD	m_g0(R0), g
	BL	runtime·save_g(SB)
	BL	runtime·mstart(SB)
	RESTORE_R19_TO_R28(8)
	RESTORE_F8_TO_F15(88)
	MOVD	$0, R0
	RET

TEXT runtime·pthread_attr_init_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0
	BL	pthread_attr_init(SB)
	RET

TEXT runtime·pthread_attr_setdetachstate_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1
	MOVD	0(R0), R0
	BL	pthread_attr_setdetachstate(SB)
	RET

TEXT runtime·pthread_attr_setstacksize_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1
	MOVD	0(R0), R0
	BL	pthread_attr_setstacksize(SB)
	RET

TEXT runtime·pthread_attr_destroy_trampoline(SB),NOSPLIT,$0
	MOVD	0(R0), R0
	BL	pthread_attr_destroy(SB)
	RET

TEXT runtime·pthread_create_trampoline(SB),NOSPLIT,$0
	MOVD	R0, R19
	MOVD	8(R19), R1
	MOVD	16(R19), R2
	MOVD	24(R19), R3
	MOVD	0(R19), R0
	BL	pthread_create(SB)
	RET

// Bit number of _HOSTXNU in libcosmo's __hostos.
#define HOSTXNU_BIT	3

// Value of libcosmo's __tls_foreign that makes it find its thread
// pointer in Apple's thread-specific data instead of in R28.
#define TLS_FOREIGN_TSD	2

// tlsinit is called at the start of rt0_go, while R28 still holds
// libcosmo's thread pointer. Go uses R28 for g, so on Apple hosts
// libcosmo's signal entry code must not take it for the thread pointer.
TEXT runtime·tlsinit(SB),NOSPLIT,$0
	MOVW	__hostos(SB), R0
	TBZ	$HOSTXNU_BIT, R0, done
	MOVD	__tls_xnu_key(SB), R0
	CBZ	R0, bad
	BL	__tls_read_tpidrro(SB)
	AND	$~7, R0
	MOVWU	__tls_index(SB), R1
	MOVD	(R0)(R1), R0
	CMP	R0, g
	BNE	bad
	MOVD	$TLS_FOREIGN_TSD, R1
	MOVD	$__tls_foreign(SB), R0
	STLRB	R1, (R0)
done:
	RET
bad:
	MOVD	$2, R0			// arg 1 - fd
	MOVD	$bad_loader_msg<>(SB), R1	// arg 2 - buf
	MOVD	$47, R2			// arg 3 - count
	BL	write(SB)
	MOVD	$1, R0
	BL	_Exit(SB)
	UNDEF

DATA	bad_loader_msg<>+0x00(SB)/8, $"runtime:"
DATA	bad_loader_msg<>+0x08(SB)/8, $" the APE"
DATA	bad_loader_msg<>+0x10(SB)/8, $" loader "
DATA	bad_loader_msg<>+0x18(SB)/8, $"is too o"
DATA	bad_loader_msg<>+0x20(SB)/8, $"ld for t"
DATA	bad_loader_msg<>+0x28(SB)/8, $"his OS\n\x00"
GLOBL	bad_loader_msg<>(SB), RODATA, $48

//
// These trampolines help convert from Go calling convention to C calling convention.
// They should be called with asmcgocall.
// A pointer to the arguments is passed in R0.
// A single int32 result is returned in R0.
// (For more results, make an args/results structure.)
TEXT runtime·pthread_self_trampoline(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to args
	BL	pthread_self(SB)
	MOVD	R0, 0(R19)		// return value
	RET

TEXT runtime·exit_trampoline(SB),NOSPLIT,$0
	MOVW	0(R0), R0		// arg 1 - status
	BL	_Exit(SB)
	MOVD	$0, R0			// crash on failure
	MOVD	R0, (R0)
	RET

TEXT runtime·open_trampoline(SB),NOSPLIT,$0
	MOVW	8(R0), R1		// arg 2 - flags
	MOVW	12(R0), R2		// arg 3 - mode
	MOVD	0(R0), R0		// arg 1 - path
	BL	open(SB)
	RET

TEXT runtime·close_trampoline(SB),NOSPLIT,$0
	MOVW	0(R0), R0		// arg 1 - fd
	BL	close(SB)
	RET

TEXT runtime·issetugid_trampoline(SB),NOSPLIT,$0
	BL	issetugid(SB)
	RET

TEXT runtime·sysconf_trampoline(SB),NOSPLIT,$0
	MOVW	0(R0), R0		// arg 1 - name
	BL	sysconf(SB)
	RET

TEXT runtime·getpagesize_trampoline(SB),NOSPLIT,$0
	BL	getpagesize(SB)
	RET

TEXT runtime·arc4random_buf_trampoline(SB),NOSPLIT,$0
	MOVD	8(R0), R1		// arg 2 - nbytes
	MOVD	0(R0), R0		// arg 1 - buf
	BL	arc4random_buf(SB)
	RET

TEXT runtime·environ_trampoline(SB),NOSPLIT,$0
	MOVD	environ(SB), R1
	MOVD	R1, 0(R0)		// return value
	RET

// hwcap_trampoline stores the host's HWCAP and HWCAP2 values at 0(R0) and 8(R0).
// libcosmo sets AT_HWCAP and AT_HWCAP2 at startup to the keys used by the host.
TEXT runtime·hwcap_trampoline(SB),NOSPLIT,$0
	MOVD	R0, R19			// pointer to results
	MOVD	AT_HWCAP(SB), R0	// arg 1 - key
	BL	getauxval(SB)
	MOVD	R0, 0(R19)
	MOVD	AT_HWCAP2(SB), R0	// arg 1 - key
	BL	getauxval(SB)
	MOVD	R0, 8(R19)
	RET
