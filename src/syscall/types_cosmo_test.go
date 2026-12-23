// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall_test

import (
	. "syscall"
	"testing"
	"unsafe"
)

const (
	statSize       = int(unsafe.Sizeof(Stat_t{}))
	statModeOffset = int(unsafe.Offsetof(Stat_t{}.Mode))
	statSizeOffset = int(unsafe.Offsetof(Stat_t{}.Size))
	statAtimOffset = int(unsafe.Offsetof(Stat_t{}.Atim))
)

var (
	_ [statSize - 144]byte
	_ [144 - statSize]byte
	_ [statModeOffset - 24]byte
	_ [24 - statModeOffset]byte
	_ [statSizeOffset - 48]byte
	_ [48 - statSizeOffset]byte
	_ [statAtimOffset - 72]byte
	_ [72 - statAtimOffset]byte
)

func TestCosmoStructLayouts(t *testing.T) {
	var (
		st  Stat_t
		ru  Rusage
		ts  Timespec
		tv  Timeval
		iov Iovec
		de  Dirent
		fl  Flock_t
		mh  Msghdr
		ch  Cmsghdr
		rsa RawSockaddrAny
	)

	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"sizeof(Stat_t)", unsafe.Sizeof(st), 144},
		{"offsetof(Stat_t.Nlink)", unsafe.Offsetof(st.Nlink), 16},
		{"offsetof(Stat_t.Mode)", unsafe.Offsetof(st.Mode), 24},
		{"offsetof(Stat_t.Flags)", unsafe.Offsetof(st.Flags), 36},
		{"offsetof(Stat_t.Size)", unsafe.Offsetof(st.Size), 48},
		{"offsetof(Stat_t.Atim)", unsafe.Offsetof(st.Atim), 72},
		{"offsetof(Stat_t.Birthtim)", unsafe.Offsetof(st.Birthtim), 120},
		{"offsetof(Stat_t.Gen)", unsafe.Offsetof(st.Gen), 136},
		{"sizeof(Rusage)", unsafe.Sizeof(ru), 144},
		{"offsetof(Rusage.Nivcsw)", unsafe.Offsetof(ru.Nivcsw), 136},
		{"sizeof(Timespec)", unsafe.Sizeof(ts), 16},
		{"offsetof(Timespec.Nsec)", unsafe.Offsetof(ts.Nsec), 8},
		{"sizeof(Timeval)", unsafe.Sizeof(tv), 16},
		{"offsetof(Timeval.Usec)", unsafe.Offsetof(tv.Usec), 8},
		{"sizeof(Iovec)", unsafe.Sizeof(iov), 16},
		{"offsetof(Iovec.Len)", unsafe.Offsetof(iov.Len), 8},
		{"sizeof(Dirent)", unsafe.Sizeof(de), 280},
		{"offsetof(Dirent.Name)", unsafe.Offsetof(de.Name), 19},
		{"sizeof(Flock_t)", unsafe.Sizeof(fl), 32},
		{"offsetof(Flock_t.Start)", unsafe.Offsetof(fl.Start), 8},
		{"offsetof(Flock_t.Pid)", unsafe.Offsetof(fl.Pid), 24},
		{"sizeof(Msghdr)", unsafe.Sizeof(mh), 56},
		{"offsetof(Msghdr.Flags)", unsafe.Offsetof(mh.Flags), 48},
		{"sizeof(Cmsghdr)", unsafe.Sizeof(ch), 16},
		{"sizeof(RawSockaddrInet4)", unsafe.Sizeof(RawSockaddrInet4{}), 16},
		{"sizeof(RawSockaddrInet6)", unsafe.Sizeof(RawSockaddrInet6{}), 28},
		{"sizeof(RawSockaddrUnix)", unsafe.Sizeof(RawSockaddrUnix{}), 110},
		{"offsetof(Cmsghdr.Level)", unsafe.Offsetof(ch.Level), 8},
		{"sizeof(RawSockaddrAny)", unsafe.Sizeof(rsa), 128},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}
