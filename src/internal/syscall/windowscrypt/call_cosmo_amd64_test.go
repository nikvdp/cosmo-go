// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package windowscrypt

import (
	"internal/abi"
	"internal/syscall/unix"
	"runtime"
	"runtime/debug"
	"testing"
	"unsafe"
)

func libc_windowscrypt_enter_trampoline()
func libc_windowscrypt_leave_trampoline()
func nativeStackBounds() (base, limit uintptr)
func libc_windowscrypt_nested_stack_trampoline()

func enterNativeBoundary() uintptr {
	r, _, _ := windowsSyscall(abi.FuncPCABI0(libc_windowscrypt_enter_trampoline), 0, 0, 0)
	return r
}
func leaveNativeBoundary(previous uintptr) {
	windowsSyscall(abi.FuncPCABI0(libc_windowscrypt_leave_trampoline), previous, 0, 0)
}

func TestNativeExceptionBoundary(t *testing.T) {
	if !unix.HostIsWindows() {
		t.Skip("requires Windows native exception handling")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	outer := enterNativeBoundary()
	if outer != 0 {
		leaveNativeBoundary(outer)
		t.Fatal("native exception boundary leaked before test")
	}
	inner := enterNativeBoundary()
	leaveNativeBoundary(inner)
	preserved := enterNativeBoundary()
	leaveNativeBoundary(preserved)
	leaveNativeBoundary(outer)
	if inner != 8 || preserved != 8 {
		t.Fatalf("nested state: inner=%d preserved=%d", inner, preserved)
	}
	base, limit := nativeStackBounds()
	nested, _, _ := windowsSyscall(abi.FuncPCABI0(libc_windowscrypt_nested_stack_trampoline), 0, 0, 0)
	if nested != 0 {
		t.Fatal("nested native stack boundary did not restore outer bounds")
	}
	if !Available() {
		t.Fatal("native verifier unavailable")
	}
	// This error path still must leave the native exception boundary.
	missing := []byte("CosmoMissingExportForBoundaryTest\x00")
	nativeCall(1, 0, uintptr(unsafe.Pointer(&missing[0])), 0, 0, 0, 0, 0, 0)
	gotBase, gotLimit := nativeStackBounds()
	if gotBase != base || gotLimit != limit {
		t.Fatalf("native call changed TEB stack bounds: (%#x,%#x) -> (%#x,%#x)", base, limit, gotBase, gotLimit)
	}
	state := enterNativeBoundary()
	leaveNativeBoundary(state)
	if state != 0 {
		t.Fatalf("native call leaked boundary bit: %d", state)
	}
	old := debug.SetPanicOnFault(true)
	defer debug.SetPanicOnFault(old)
	defer func() {
		if recover() == nil {
			t.Error("ordinary memory fault did not reach Go panic handler")
		}
	}()
	readFaultAddress(0x1234)
}

//go:noinline
func readFaultAddress(addr uintptr) byte { return *(*byte)(unsafe.Pointer(addr)) }
