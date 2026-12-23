// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

#include "textflag.h"

TEXT ·libc_posix_spawn_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawn(SB)
TEXT ·libc_posix_spawn_file_actions_init_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawn_file_actions_init(SB)
TEXT ·libc_posix_spawn_file_actions_destroy_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawn_file_actions_destroy(SB)
TEXT ·libc_posix_spawn_file_actions_adddup2_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawn_file_actions_adddup2(SB)
TEXT ·libc_posix_spawn_file_actions_addclose_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawn_file_actions_addclose(SB)
TEXT ·libc_posix_spawn_file_actions_addchdir_np_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawn_file_actions_addchdir_np(SB)
TEXT ·libc_posix_spawnattr_init_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawnattr_init(SB)
TEXT ·libc_posix_spawnattr_destroy_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawnattr_destroy(SB)
TEXT ·libc_posix_spawnattr_setflags_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawnattr_setflags(SB)
TEXT ·libc_posix_spawnattr_setpgroup_trampoline(SB),NOSPLIT,$0-0
	JMP	posix_spawnattr_setpgroup(SB)
