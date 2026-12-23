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

func TestCosmoNumericSyscall(t *testing.T) {
	if r1, r2, errno := syscall.Syscall(^uintptr(0), 0, 0, 0); r1 != ^uintptr(0) || r2 != 0 || errno != syscall.ENOSYS {
		t.Fatalf("unsupported Syscall = %#x, %#x, %v; want -1, 0, ENOSYS", r1, r2, errno)
	}
	if r1, r2, errno := syscall.RawSyscall(^uintptr(0), 0, 0, 0); r1 != ^uintptr(0) || r2 != 0 || errno != syscall.ENOSYS {
		t.Fatalf("unsupported RawSyscall = %#x, %#x, %v; want -1, 0, ENOSYS", r1, r2, errno)
	}

	// The calls are written out rather than shared through a func value because
	// only a direct call keeps its uintptr(unsafe.Pointer(x)) arguments alive.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	msg := []byte("numeric")
	got := make([]byte, len(msg))

	n, r2, errno := syscall.Syscall(syscall.SYS_WRITE, w.Fd(), uintptr(unsafe.Pointer(&msg[0])), uintptr(len(msg)))
	if errno != 0 || n != uintptr(len(msg)) || r2 != 0 {
		t.Fatalf("Syscall write = %d, %#x, %v; want %d, 0, 0", n, r2, errno, len(msg))
	}
	if _, err := r.Read(got); err != nil || string(got) != string(msg) {
		t.Fatalf("Syscall payload = %q, %v; want %q", got, err, msg)
	}

	clear(got)
	n, r2, errno = syscall.RawSyscall(syscall.SYS_WRITE, w.Fd(), uintptr(unsafe.Pointer(&msg[0])), uintptr(len(msg)))
	if errno != 0 || n != uintptr(len(msg)) || r2 != 0 {
		t.Fatalf("RawSyscall write = %d, %#x, %v; want %d, 0, 0", n, r2, errno, len(msg))
	}
	if _, err := r.Read(got); err != nil || string(got) != string(msg) {
		t.Fatalf("RawSyscall payload = %q, %v; want %q", got, err, msg)
	}

	if pid, _, errno := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0); errno != 0 || int(pid) != syscall.Getpid() {
		t.Errorf("getpid = %d, %v; want %d, 0", pid, errno, syscall.Getpid())
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_CLOSE, ^uintptr(0), 0, 0); errno != syscall.EBADF {
		t.Errorf("close(-1) errno = %v; want EBADF", errno)
	}
}

// These calls convert through a host-layout buffer, so run them raw, where the
// whole call graph has to fit in the nosplit stack.
func TestCosmoNumericSyscallConversions(t *testing.T) {
	var want, got syscall.Utsname
	if err := syscall.Uname(&want); err != nil {
		t.Fatal(err)
	}
	if _, _, errno := syscall.RawSyscall(syscall.SYS_UNAME, uintptr(unsafe.Pointer(&got)), 0, 0); errno != 0 || got != want {
		t.Errorf("uname = %v, %v; want %v, 0", got, errno, want)
	}

	f, err := os.Open(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	var st syscall.Stat_t
	if _, _, errno := syscall.RawSyscall(syscall.SYS_FSTAT, f.Fd(), uintptr(unsafe.Pointer(&st)), 0); errno != 0 || st.Size != fi.Size() {
		t.Errorf("fstat size = %d, %v; want %d, 0", st.Size, errno, fi.Size())
	}

	// The system call returns 20-nice, which is never negative.
	if prio, _, errno := syscall.RawSyscall(syscall.SYS_GETPRIORITY, 0, 0, 0); errno != 0 || prio < 1 || prio > 40 {
		t.Errorf("getpriority = %d, %v; want 1 through 40, 0", prio, errno)
	}
}
