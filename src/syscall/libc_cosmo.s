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
TEXT ·libc_sys_setxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_setxattr(SB)
TEXT ·libc_sys_lsetxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_lsetxattr(SB)
TEXT ·libc_sys_fsetxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_fsetxattr(SB)
TEXT ·libc_sys_getxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_getxattr(SB)
TEXT ·libc_sys_lgetxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_lgetxattr(SB)
TEXT ·libc_sys_fgetxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_fgetxattr(SB)
TEXT ·libc_sys_listxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_listxattr(SB)
TEXT ·libc_sys_llistxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_llistxattr(SB)
TEXT ·libc_sys_flistxattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_flistxattr(SB)
TEXT ·libc_sys_removexattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_removexattr(SB)
TEXT ·libc_sys_lremovexattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_lremovexattr(SB)
TEXT ·libc_sys_fremovexattr_trampoline(SB),NOSPLIT,$0-0
	JMP sys_fremovexattr(SB)
TEXT ·libc___sys_fcntl_trampoline(SB),NOSPLIT,$0-0
	JMP __sys_fcntl(SB)
