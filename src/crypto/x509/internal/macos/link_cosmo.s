// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

#include "textflag.h"

TEXT ·dlopen_trampoline(SB),NOSPLIT,$0-0
	JMP cosmo_dlopen(SB)
TEXT ·dlsym_trampoline(SB),NOSPLIT,$0-0
	JMP cosmo_dlsym(SB)
TEXT ·dltramp_trampoline(SB),NOSPLIT,$0-0
	JMP cosmo_dltramp(SB)
