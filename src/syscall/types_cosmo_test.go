// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall_test

import (
	"runtime"
	. "syscall"
	"testing"
	"unsafe"
)

func TestCosmoStructLayouts(t *testing.T) {
	statSize, statNlink, statMode := uintptr(144), uintptr(16), uintptr(24)
	if runtime.GOARCH == "arm64" {
		statSize, statNlink, statMode = 128, 20, 16
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"sizeof(Stat_t)", unsafe.Sizeof(Stat_t{}), statSize},
		{"offsetof(Stat_t.Nlink)", unsafe.Offsetof(Stat_t{}.Nlink), statNlink},
		{"offsetof(Stat_t.Mode)", unsafe.Offsetof(Stat_t{}.Mode), statMode},
		{"offsetof(Stat_t.Size)", unsafe.Offsetof(Stat_t{}.Size), 48},
		{"offsetof(Stat_t.Atim)", unsafe.Offsetof(Stat_t{}.Atim), 72},
		{"sizeof(Rusage)", unsafe.Sizeof(Rusage{}), 144},
		{"offsetof(Rusage.Nivcsw)", unsafe.Offsetof(Rusage{}.Nivcsw), 136},
		{"sizeof(Timespec)", unsafe.Sizeof(Timespec{}), 16},
		{"offsetof(Timespec.Nsec)", unsafe.Offsetof(Timespec{}.Nsec), 8},
		{"sizeof(Timeval)", unsafe.Sizeof(Timeval{}), 16},
		{"offsetof(Timeval.Usec)", unsafe.Offsetof(Timeval{}.Usec), 8},
		{"sizeof(Iovec)", unsafe.Sizeof(Iovec{}), 16},
		{"offsetof(Iovec.Len)", unsafe.Offsetof(Iovec{}.Len), 8},
		{"sizeof(Dirent)", unsafe.Sizeof(Dirent{}), 280},
		{"offsetof(Dirent.Name)", unsafe.Offsetof(Dirent{}.Name), 19},
		{"sizeof(Flock_t)", unsafe.Sizeof(Flock_t{}), 32},
		{"offsetof(Flock_t.Start)", unsafe.Offsetof(Flock_t{}.Start), 8},
		{"offsetof(Flock_t.Pid)", unsafe.Offsetof(Flock_t{}.Pid), 24},
		{"sizeof(Msghdr)", unsafe.Sizeof(Msghdr{}), 56},
		{"offsetof(Msghdr.Flags)", unsafe.Offsetof(Msghdr{}.Flags), 48},
		{"sizeof(Cmsghdr)", unsafe.Sizeof(Cmsghdr{}), 16},
		{"offsetof(Cmsghdr.Level)", unsafe.Offsetof(Cmsghdr{}.Level), 8},
		{"sizeof(RawSockaddrInet4)", unsafe.Sizeof(RawSockaddrInet4{}), 16},
		{"sizeof(RawSockaddrInet6)", unsafe.Sizeof(RawSockaddrInet6{}), 28},
		{"sizeof(RawSockaddrUnix)", unsafe.Sizeof(RawSockaddrUnix{}), 110},
		{"sizeof(RawSockaddrAny)", unsafe.Sizeof(RawSockaddrAny{}), 112},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}
