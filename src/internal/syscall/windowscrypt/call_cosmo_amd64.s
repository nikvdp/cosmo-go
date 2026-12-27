// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// C ABI entry, called on the system stack. The frame holds fn, 8 arguments,
// result, and GetLastError. Windows x64 requires 32 bytes of shadow space and
// places arguments 5..8 above it. No Go stack or Unix syscall ABI is involved.
TEXT ·libc_windowscrypt_trampoline(SB),NOSPLIT,$112-0
	MOVQ DI, 64(SP)
	CALL __sig_win32_enter(SB)
	MOVQ AX, 80(SP)
	LEAQ 88(SP), DI
	CALL __sig_win32_stack_enter(SB)
	MOVQ 64(SP), DI
	MOVQ 0(DI), AX
	CMPQ AX, $0
	JE load
	CMPQ AX, $1
	JE lookup
	MOVQ 40(DI), R10
	MOVQ R10, 32(SP)
	MOVQ 48(DI), R10
	MOVQ R10, 40(SP)
	MOVQ 56(DI), R10
	MOVQ R10, 48(SP)
	MOVQ 64(DI), R10
	MOVQ R10, 56(SP)
	MOVQ 8(DI), CX
	MOVQ 16(DI), DX
	MOVQ 24(DI), R8
	MOVQ 32(DI), R9
	CALL AX
	JMP done
load:
	MOVQ 24(DI), DX
	MOVQ 16(DI), SI
	MOVQ 8(DI), DI
	CALL LoadLibraryEx(SB)
	JMP done
lookup:
	MOVQ 16(DI), SI
	MOVQ 8(DI), DI
	CALL GetProcAddress(SB)
done:
	MOVQ AX, 72(SP)
	CALL GetLastError(SB)
	MOVQ 64(SP), DI
	MOVQ AX, 80(DI)
	LEAQ 88(SP), DI
	CALL __sig_win32_stack_leave(SB)
	MOVQ 80(SP), DI
	CALL __sig_win32_leave(SB)
	MOVQ 64(SP), DI
	MOVQ 72(SP), AX
	MOVQ AX, 72(DI)
	XORL AX, AX
	RET

// Separate C ABI entries allow tests to check nesting and restoration without
// introducing a production policy override. Unreferenced entries are removed.
TEXT ·libc_windowscrypt_enter_trampoline(SB),NOSPLIT,$0-0
	JMP __sig_win32_enter(SB)
TEXT ·libc_windowscrypt_leave_trampoline(SB),NOSPLIT,$0-0
	JMP __sig_win32_leave(SB)
TEXT ·nativeStackBounds(SB),NOSPLIT,$0-16
	MOVQ 0x30(GS), AX
	MOVQ 8(AX), DX
	MOVQ DX, base+0(FP)
	MOVQ 16(AX), DX
	MOVQ DX, limit+8(FP)
	RET
TEXT ·libc_windowscrypt_nested_stack_trampoline(SB),NOSPLIT,$48-0
	LEAQ 0(SP), DI
	CALL __sig_win32_stack_enter(SB)
	LEAQ 16(SP), DI
	CALL __sig_win32_stack_enter(SB)
	LEAQ 16(SP), DI
	CALL __sig_win32_stack_leave(SB)
	MOVQ 0x30(GS), AX
	MOVQ 8(AX), DX
	CMPQ DX, 16(SP)
	JNE nestedbad
	MOVQ 16(AX), DX
	CMPQ DX, 24(SP)
	JNE nestedbad
	MOVQ $0, 32(SP)
	JMP nestedrestore
nestedbad:
	MOVQ $1, 32(SP)
nestedrestore:
	LEAQ 0(SP), DI
	CALL __sig_win32_stack_leave(SB)
	MOVQ 32(SP), AX
	RET
