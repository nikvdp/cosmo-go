// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

#include "textflag.h"

TEXT ·libc_getrandom_trampoline(SB),NOSPLIT,$0-0
	JMP getrandom(SB)
TEXT ·libc_getaddrinfo_trampoline(SB),NOSPLIT,$0-0
	JMP getaddrinfo(SB)
TEXT ·libc_freeaddrinfo_trampoline(SB),NOSPLIT,$0-0
	JMP freeaddrinfo(SB)
TEXT ·libc_getnameinfo_trampoline(SB),NOSPLIT,$0-0
	JMP getnameinfo(SB)
TEXT ·libc_gai_strerror_trampoline(SB),NOSPLIT,$0-0
	JMP gai_strerror(SB)
TEXT ·libc_res_search_trampoline(SB),NOSPLIT,$0-0
	JMP res_search(SB)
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
TEXT ·libc_writev_trampoline(SB),NOSPLIT,$0-0
	JMP writev(SB)
TEXT ·libc_getpwnam_r_trampoline(SB),NOSPLIT,$0-0
	JMP getpwnam_r(SB)
TEXT ·libc_getpwuid_r_trampoline(SB),NOSPLIT,$0-0
	JMP getpwuid_r(SB)
TEXT ·libc_getgrnam_r_trampoline(SB),NOSPLIT,$0-0
	JMP getgrnam_r(SB)
TEXT ·libc_getgrgid_r_trampoline(SB),NOSPLIT,$0-0
	JMP getgrgid_r(SB)
TEXT ·libc_sysconf_trampoline(SB),NOSPLIT,$0-0
	JMP sysconf(SB)
TEXT ·libc_getgrouplist_trampoline(SB),NOSPLIT,$0-0
	JMP getgrouplist(SB)
TEXT ·libc_sysctl_trampoline(SB),NOSPLIT,$0-0
	JMP sysctl(SB)
TEXT ·libc_GetAdaptersAddresses_trampoline(SB),NOSPLIT,$0-0
	JMP GetAdaptersAddresses(SB)
