// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package main

import (
	"fmt"
	"os"
)

func init() {
	register("CosmoArm64MediatedSyscall", cosmoArm64MediatedSyscall)
}

func cosmoArm64Syscall(trap uintptr) uintptr

func cosmoArm64MediatedSyscall() {
	if got, want := cosmoArm64Syscall(172), uintptr(os.Getpid()); got != want {
		panic(fmt.Sprintf("mediated getpid = %d, want %d", got, want))
	}
	if got := int64(cosmoArm64Syscall(^uintptr(0))); got != -38 {
		panic(fmt.Sprintf("mediated unknown syscall = %d, want -ENOSYS", got))
	}
	println("OK")
}
