// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall_test

import (
	"os"
	"syscall"
	"testing"
	"unsafe"
)

func TestCosmoSysinfoNil(t *testing.T) {
	if err := syscall.Sysinfo(nil); err != syscall.EFAULT {
		t.Fatalf("Sysinfo(nil) = %v, want EFAULT", err)
	}
}

func TestCosmoSysinfo(t *testing.T) {
	var info syscall.Sysinfo_t
	err := syscall.Sysinfo(&info)
	if err == syscall.ENOTSUP {
		t.Skip("host has no accurate portable sysinfo implementation")
	}
	if err != nil {
		t.Fatal(err)
	}
	if info.Unit == 0 || info.Totalram == 0 || info.Freeram > info.Totalram {
		t.Fatalf("invalid sysinfo: unit=%d total=%d free=%d", info.Unit, info.Totalram, info.Freeram)
	}

	var numeric syscall.Sysinfo_t
	if _, _, errno := syscall.RawSyscall(syscall.SYS_SYSINFO, uintptr(unsafe.Pointer(&numeric)), 0, 0); errno != 0 {
		t.Fatalf("numeric sysinfo: %v", errno)
	}
	if numeric.Unit == 0 || numeric.Totalram == 0 || numeric.Freeram > numeric.Totalram {
		t.Fatalf("invalid numeric sysinfo: unit=%d total=%d free=%d", numeric.Unit, numeric.Totalram, numeric.Freeram)
	}
}

func TestCosmoFdatasync(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "sync")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString("durable"); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Fdatasync(int(f.Fd())); err != nil {
		t.Fatal(err)
	}
}
