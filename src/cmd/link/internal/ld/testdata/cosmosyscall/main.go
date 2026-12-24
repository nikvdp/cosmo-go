// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This program reaches package syscall's numeric entry points through ABI0
// jumps, as golang.org/x/sys/unix does.
package main

import _ "syscall"

func Syscall(trap, a1, a2, a3 uintptr) (r1, r2, err uintptr)
func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr)
func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2, err uintptr)
func RawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr)

func main() {
	Syscall(0, 0, 0, 0)
	Syscall6(0, 0, 0, 0, 0, 0, 0)
	RawSyscall(0, 0, 0, 0)
	RawSyscall6(0, 0, 0, 0, 0, 0, 0)
}
