// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

#include "textflag.h"

TEXT ·libc_fdopendir_trampoline(SB),NOSPLIT,$0-0
	JMP fdopendir(SB)
TEXT ·libc_readdir_r_trampoline(SB),NOSPLIT,$0-0
	JMP readdir_r(SB)
TEXT ·libc_closedir_trampoline(SB),NOSPLIT,$0-0
	JMP closedir(SB)
TEXT ·libc_gethostname_trampoline(SB),NOSPLIT,$0-0
	JMP gethostname(SB)
TEXT ·libc_GetProgramExecutableName_trampoline(SB),NOSPLIT,$0-0
	JMP GetProgramExecutableName(SB)
TEXT ·libc_sys_getdents_trampoline(SB),NOSPLIT,$0-0
	JMP sys_getdents(SB)
TEXT ·libc_sys_fallocate_trampoline(SB),NOSPLIT,$0-0
	JMP sys_fallocate(SB)
TEXT ·libc_sys_sendmsg_trampoline(SB),NOSPLIT,$0-0
	JMP sys_sendmsg(SB)
TEXT ·libc_sys_recvmsg_trampoline(SB),NOSPLIT,$0-0
	JMP sys_recvmsg(SB)
TEXT ·libc_sysinfo_trampoline(SB),NOSPLIT,$0-0
	JMP sysinfo(SB)
