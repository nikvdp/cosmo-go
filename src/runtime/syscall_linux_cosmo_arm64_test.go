// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package runtime

import "testing"

func testCosmoLinuxSyscall(trap uintptr) uintptr

func TestCosmoLinuxSyscallARM64ABI(t *testing.T) {
	if pid := testCosmoLinuxSyscall(172); pid == 0 || int64(pid) < 0 {
		t.Fatalf("getpid = %#x, want a positive pid", pid)
	}
	if got := int64(testCosmoLinuxSyscall(^uintptr(0))); got != -38 {
		t.Fatalf("unknown syscall = %d, want -ENOSYS", got)
	}
}
