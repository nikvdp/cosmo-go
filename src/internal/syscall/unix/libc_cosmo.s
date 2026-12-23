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
