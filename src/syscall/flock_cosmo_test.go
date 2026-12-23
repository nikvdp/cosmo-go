// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syscall_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// The child of TestCosmoFlock tries to lock a file. Its exit status is 10 if
// it got the lock, 11 if the file was locked, and 12 if there was an error.
func init() {
	name := os.Getenv("GO_COSMO_FLOCK_CHILD")
	if name == "" {
		return
	}
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		os.Exit(12)
	}
	switch syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) {
	case nil:
		os.Exit(10)
	case syscall.EWOULDBLOCK:
		os.Exit(11)
	}
	os.Exit(12)
}

func TestCosmoFlock(t *testing.T) {
	typed := func(fd uintptr, how int) syscall.Errno {
		if err := syscall.Flock(int(fd), how); err != nil {
			return err.(syscall.Errno)
		}
		return 0
	}
	numeric := func(call numericCall) func(uintptr, int) syscall.Errno {
		return func(fd uintptr, how int) syscall.Errno {
			_, errno := call(syscall.SYS_FLOCK, fd, uintptr(how))
			return errno
		}
	}
	t.Run("Flock", func(t *testing.T) { testCosmoFlock(t, typed) })
	t.Run("Syscall", func(t *testing.T) { testCosmoFlock(t, numeric(scheduledCall)) })
	t.Run("RawSyscall", func(t *testing.T) { testCosmoFlock(t, numeric(rawCall)) })
}

func testCosmoFlock(t *testing.T, flock func(fd uintptr, how int) syscall.Errno) {
	const (
		sh = syscall.LOCK_SH
		ex = syscall.LOCK_EX
		nb = syscall.LOCK_NB
		un = syscall.LOCK_UN
	)
	name := filepath.Join(t.TempDir(), "f")
	open := func() *os.File {
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	f, g := open(), open()
	a, b := f.Fd(), g.Fd()
	want := func(step string, fd uintptr, how int, want syscall.Errno) {
		t.Helper()
		// Leave another error in errno, so that a call that fails
		// without setting it is noticed.
		syscall.Close(-1)
		if errno := flock(fd, how); errno != want {
			t.Fatalf("%s: errno %d (%v); want %d", step, errno, errno, want)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	wantChild := func(step string, want int) {
		t.Helper()
		cmd := exec.Command(exe)
		cmd.Env = append(os.Environ(), "GO_COSMO_FLOCK_CHILD="+name)
		cmd.Run()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want {
			t.Fatalf("%s: child: %v; want exit status %d", step, cmd.ProcessState, want)
		}
	}

	want("unlock of an unlocked file", a, un, 0)
	want("lock of an empty file", a, ex|nb, 0)
	want("second lock", b, ex|nb, syscall.EWOULDBLOCK)
	want("shared lock of a locked file", b, sh|nb, syscall.EWOULDBLOCK)
	wantChild("locked empty file", 11)

	// The lock does not depend on the size of the file, and does not
	// affect writes through other descriptors.
	if _, err := g.WriteString("data"); err != nil {
		t.Fatalf("write to a locked file: %v", err)
	}
	want("lock after the file grew", b, ex|nb, syscall.EWOULDBLOCK)
	wantChild("locked file that grew", 11)
	want("unlock after the file grew", a, un, 0)
	wantChild("unlocked file", 10)

	want("shared lock", a, sh|nb, 0)
	want("second shared lock", b, sh|nb, 0)
	want("upgrade of a shared lock", a, ex|nb, syscall.EWOULDBLOCK)
	want("unlock", a, un, 0)
	want("upgrade of the only lock", b, ex|nb, 0)
	want("repeated lock", b, ex, 0)
	want("lock of an upgraded file", a, sh|nb, syscall.EWOULDBLOCK)
	want("downgrade", b, sh, 0)
	want("shared lock after downgrade", a, sh|nb, 0)
	want("unlock", a, un, 0)
	want("unlock", b, un, 0)
	want("bad descriptor", ^uintptr(0), ex|nb, syscall.EBADF)

	// A lock without LOCK_NB waits. The wait uses Flock because a raw call
	// would keep other goroutines from running.
	want("lock before wait", a, ex, 0)
	locked := make(chan error, 1)
	go func() { locked <- syscall.Flock(int(b), ex) }()
	select {
	case err := <-locked:
		t.Fatalf("Flock of a locked file returned %v; want it to wait", err)
	case <-time.After(200 * time.Millisecond):
	}
	want("unlock during wait", a, un, 0)
	select {
	case err := <-locked:
		if err != nil {
			t.Fatalf("Flock after waiting: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Flock still waits after the file was unlocked")
	}
	want("lock after wait", a, ex|nb, syscall.EWOULDBLOCK)

	// Closing the file releases its lock.
	g.Close()
	want("lock after close", a, ex|nb, 0)
}
