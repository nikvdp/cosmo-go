// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

#include "textflag.h"

// Cosmopolitan programs are always linked externally. Execution begins at
// libcosmo's _start, which initializes the C library and calls main.
TEXT _rt0_arm64_cosmo(SB),NOSPLIT,$0
	JMP	main(SB)
