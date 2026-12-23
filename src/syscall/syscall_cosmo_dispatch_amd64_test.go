// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package syscall_test

import (
	"syscall"
	"testing"
)

func TestCosmoSyscallNumberAMD64(t *testing.T) {
	for trap, want := range map[uintptr]uint8{
		0: syscall.CosmoSyscallRead, 1: syscall.CosmoSyscallWrite, 2: syscall.CosmoSyscallOpen,
		9: syscall.CosmoSyscallMmap, 39: syscall.CosmoSyscallGetpid, 41: syscall.CosmoSyscallSocket,
		61: syscall.CosmoSyscallWait4, 257: syscall.CosmoSyscallOpenat, 288: syscall.CosmoSyscallAccept4,
	} {
		if got := syscall.CosmoSyscallNumber(trap); got != want {
			t.Errorf("trap %d = %d; want %d", trap, got, want)
		}
	}
	if got := syscall.CosmoSyscallNumber(^uintptr(0)); got != syscall.CosmoSyscallUnsupported {
		t.Errorf("unknown = %d; want unsupported", got)
	}
}
