// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syscall_test

import (
	"encoding/binary"
	"internal/cpu"
	"os"
	"syscall"
	"testing"
	_ "unsafe" // for go:linkname
)

//go:linkname getAuxv runtime.getAuxv
func getAuxv() []uintptr

// Libraries may read procfs before their runtime accessor is initialized.
// Both paths must describe the CPU without probing privileged registers.
func TestCosmoAuxv(t *testing.T) {
	check := func(source string, vec []uintptr) {
		t.Helper()
		got := make(map[uintptr]uintptr)
		for len(vec) >= 2 && vec[0] != 0 {
			got[vec[0]] = vec[1]
			vec = vec[2:]
		}
		_, havePagesz := got[6]
		_, haveHwcap := got[16]
		_, haveHwcap2 := got[26]
		if !havePagesz || !haveHwcap || !haveHwcap2 || got[6] != uintptr(os.Getpagesize()) || got[16] != uintptr(cpu.HWCap) || got[26] != uintptr(cpu.HWCap2) || got[16]&3 != 3 {
			t.Fatalf("%s: pagesize=%d hwcap=%#x hwcap2=%#x; want %d %#x %#x with FP and ASIMD", source, got[6], got[16], got[26], os.Getpagesize(), cpu.HWCap, cpu.HWCap2)
		}
	}
	check("runtime", getAuxv())
	// An absolute path ignores dirfd, but unrelated failures and modes must
	// still be the host's decision rather than a fabricated descriptor.
	for _, path := range []string{"/proc/self/auxv/not-a-file", "/proc/self/auxv\x00"} {
		if fd, err := syscall.Open(path, syscall.O_RDONLY, 0); err == nil {
			syscall.Close(fd)
			t.Errorf("unexpected synthetic open for %q", path)
		}
	}
	data, err := os.ReadFile("/proc/self/auxv")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 16 || len(data)%16 != 0 || binary.NativeEndian.Uint64(data[len(data)-16:]) != 0 {
		t.Fatalf("invalid or unterminated auxiliary vector (%d bytes)", len(data))
	}
	var vec []uintptr
	for len(data) > 0 {
		vec = append(vec, uintptr(binary.NativeEndian.Uint64(data)))
		data = data[8:]
	}
	check("procfs", vec)
	// Native procfs controls its own access modes. Only when the native
	// path is absent do these opens exercise the synthetic descriptor.
	if _, err := os.Stat("/proc/self/auxv"); os.IsNotExist(err) {
		for _, flags := range []int{syscall.O_WRONLY, syscall.O_RDWR, syscall.O_RDONLY | syscall.O_DIRECTORY} {
			fd, err := syscall.Open("/proc/self/auxv", flags, 0)
			if err == nil {
				syscall.Close(fd)
				t.Errorf("open flags %#x unexpectedly succeeded", flags)
			}
		}
	}
	again, err := os.ReadFile("/proc/self/auxv")
	if err != nil || len(again) != len(vec)*8 {
		t.Fatalf("second open: %d bytes, %v; want %d", len(again), err, len(vec)*8)
	}
}
