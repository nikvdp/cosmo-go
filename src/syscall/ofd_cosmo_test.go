// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"
)

func TestCosmoDarwinOFDLayout(t *testing.T) {
	var native syscall.CosmoDarwinFlock
	if unsafe.Sizeof(native) != 24 || unsafe.Offsetof(native.Len) != 8 || unsafe.Offsetof(native.Pid) != 16 || unsafe.Offsetof(native.Type) != 20 || unsafe.Offsetof(native.Whence) != 22 {
		t.Fatal("Darwin flock ABI mismatch")
	}
	for _, test := range []struct{ cmd, want uintptr }{{36, 92}, {37, 90}, {38, 91}} {
		for _, typ := range []int16{syscall.F_RDLCK, syscall.F_WRLCK, syscall.F_UNLCK} {
			lk := syscall.Flock_t{Type: typ, Whence: 2, Start: -13, Len: 17}
			native, cmd := syscall.CosmoDarwinOFD(&lk, test.cmd)
			if cmd != test.want || native.Start != -13 || native.Len != 17 || native.Whence != 2 || native.Pid != 0 || syscall.CosmoDarwinLockType(native.Type) != typ {
				t.Fatalf("translation = %+v, %d", native, cmd)
			}
		}
	}
}

func TestCosmoOFD(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		path := filepath.Join(t.TempDir(), "lock")
		a, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		b, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		lock := func(fd uintptr, cmd uintptr, typ int16, start, length int64) (*syscall.Flock_t, syscall.Errno) {
			lk := &syscall.Flock_t{Type: typ, Start: start, Len: length}
			_, errno := call(syscall.SYS_FCNTL, fd, cmd, addr(lk))
			return lk, errno
		}
		if _, errno := lock(a.Fd(), 37, syscall.F_RDLCK, 8, 16); errno != 0 {
			t.Fatal(errno)
		}
		if _, errno := lock(b.Fd(), 37, syscall.F_WRLCK, 12, 4); errno != syscall.EAGAIN {
			t.Fatalf("independent open conflict: %v", errno)
		}
		if _, errno := lock(b.Fd(), 37, syscall.F_WRLCK, 32, 4); errno != 0 {
			t.Fatalf("disjoint range: %v", errno)
		}
		if _, errno := lock(a.Fd(), 37, syscall.F_WRLCK, 8, 16); errno != 0 {
			t.Fatalf("upgrade: %v", errno)
		}
		if _, errno := lock(a.Fd(), 37, syscall.F_RDLCK, 8, 16); errno != 0 {
			t.Fatalf("downgrade: %v", errno)
		}
		if _, errno := lock(b.Fd(), 37, syscall.F_RDLCK, 8, 16); errno != 0 {
			t.Fatalf("overlapping readers: %v", errno)
		}
		if _, errno := lock(a.Fd(), 37, syscall.F_WRLCK, 8, 16); errno != syscall.EAGAIN {
			t.Fatalf("failed conversion: %v", errno)
		}
		if _, errno := lock(b.Fd(), 37, syscall.F_UNLCK, 8, 16); errno != 0 {
			t.Fatal(errno)
		}
		query, errno := lock(b.Fd(), 36, syscall.F_WRLCK, 12, 4)
		if errno != 0 || query.Type != syscall.F_RDLCK || query.Pid != -1 || query.Start != 8 || query.Len != 16 {
			t.Fatalf("GETLK = %+v, %v", query, errno)
		}
		alias, err := syscall.Dup(int(a.Fd()))
		if err != nil {
			t.Fatal(err)
		}
		if err := a.Close(); err != nil {
			t.Fatal(err)
		}
		if _, errno := lock(b.Fd(), 37, syscall.F_WRLCK, 12, 4); errno != syscall.EAGAIN {
			t.Fatalf("close before last alias: %v", errno)
		}
		if _, errno := lock(uintptr(alias), 37, syscall.F_UNLCK, 10, 2); errno != 0 {
			t.Fatal(errno)
		}
		if _, errno := lock(b.Fd(), 37, syscall.F_WRLCK, 10, 2); errno != 0 {
			t.Fatalf("partial unlock: %v", errno)
		}
		if _, errno := lock(b.Fd(), 37, syscall.F_WRLCK, 8, 1); errno != syscall.EAGAIN {
			t.Fatalf("left shard: %v", errno)
		}
		if _, errno := lock(b.Fd(), 37, syscall.F_WRLCK, 12, 1); errno != syscall.EAGAIN {
			t.Fatalf("right shard: %v", errno)
		}
		if err := syscall.Close(alias); err != nil {
			t.Fatal(err)
		}
		if _, errno := lock(b.Fd(), 38, syscall.F_WRLCK, 8, 16); errno != 0 {
			t.Fatalf("last close: %v", errno)
		}
		if err := syscall.FcntlFlock(b.Fd(), 37, &syscall.Flock_t{Type: syscall.F_UNLCK}); err != nil {
			t.Fatalf("typed unlock: %v", err)
		}
	})
}
