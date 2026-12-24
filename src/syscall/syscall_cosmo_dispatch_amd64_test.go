// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package syscall_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

const sysFstatat = syscall.SYS_NEWFSTATAT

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

// These path and descriptor calls have numbers on amd64 but not on arm64.
func TestCosmoNumericLegacy(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		dir := t.TempDir()
		name := cstr(t, filepath.Join(dir, "f"))
		fd := must(t, call, "open", syscall.SYS_OPEN, name, syscall.O_RDWR|syscall.O_CREAT, 0o600)
		must(t, call, "truncate", syscall.SYS_TRUNCATE, name, 7)
		must(t, call, "chmod", syscall.SYS_CHMOD, name, 0o640)
		var st syscall.Stat_t
		must(t, call, "stat", syscall.SYS_STAT, name, addr(&st))
		if st.Size != 7 || st.Mode&0o777 != 0o640 {
			t.Fatalf("stat size = %d, mode = %#o; want 7, 0640", st.Size, st.Mode)
		}
		link := filepath.Join(dir, "sym")
		if err := os.Symlink("f", link); err != nil {
			t.Fatal(err)
		}
		must(t, call, "lstat", syscall.SYS_LSTAT, cstr(t, link), addr(&st))
		if st.Mode&syscall.S_IFMT != syscall.S_IFLNK {
			t.Fatalf("lstat mode = %#o; want a symlink", st.Mode)
		}
		dup := must(t, call, "dup", syscall.SYS_DUP, fd)
		wantCall(t, call, dup, "dup2", syscall.SYS_DUP2, fd, dup)
		must(t, call, "close", syscall.SYS_CLOSE, dup)
		must(t, call, "close", syscall.SYS_CLOSE, fd)
		must(t, call, "unlink", syscall.SYS_UNLINK, name)
		if _, err := os.Stat(filepath.Join(dir, "f")); !os.IsNotExist(err) {
			t.Fatalf("stat after unlink: %v, want file not found", err)
		}

		p := make([]int32, 2)
		must(t, call, "pipe2", syscall.SYS_PIPE2, addr(&p[0]), 0)
		pfd := &struct {
			fd              int32
			events, revents int16
		}{fd: p[0], events: 1} // POLLIN
		wantCall(t, call, 0, "poll", syscall.SYS_POLL, addr(pfd), 1, 0)
		b := []byte{1}
		wantCall(t, call, 1, "write", syscall.SYS_WRITE, uintptr(p[1]), addr(&b[0]), 1)
		wantCall(t, call, 1, "poll", syscall.SYS_POLL, addr(pfd), 1, 1000)
		if pfd.revents != 1 {
			t.Fatalf("poll revents = %#x; want POLLIN", pfd.revents)
		}
		must(t, call, "close", syscall.SYS_CLOSE, uintptr(p[0]))
		must(t, call, "close", syscall.SYS_CLOSE, uintptr(p[1]))

		wantCall(t, call, uintptr(syscall.Getpgrp()), "getpgrp", syscall.SYS_GETPGRP)
	})
}
