// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package syscall_test

import (
	"syscall"
	"testing"
)

const sysFstatat = syscall.SYS_FSTATAT

func TestCosmoSyscallNumberARM64(t *testing.T) {
	for trap, want := range map[uintptr]uint8{
		23: syscall.CosmoSyscallDup, 56: syscall.CosmoSyscallOpenat, 63: syscall.CosmoSyscallRead,
		64: syscall.CosmoSyscallWrite, 172: syscall.CosmoSyscallGetpid, 198: syscall.CosmoSyscallSocket,
		222: syscall.CosmoSyscallMmap, 242: syscall.CosmoSyscallAccept4, 260: syscall.CosmoSyscallWait4,
	} {
		if got := syscall.CosmoSyscallNumber(trap); got != want {
			t.Errorf("trap %d = %d; want %d", trap, got, want)
		}
	}
	if got := syscall.CosmoSyscallNumber(^uintptr(0)); got != syscall.CosmoSyscallUnsupported {
		t.Errorf("unknown = %d; want unsupported", got)
	}
}
