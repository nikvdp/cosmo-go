// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

const (
	sizeofPtr      = 8
	sizeofShort    = 2
	sizeofInt      = 4
	sizeofLong     = 8
	sizeofLongLong = 8
	PathMax        = 4096
)

type (
	_C_short     int16
	_C_int       int32
	_C_long      int64
	_C_long_long int64
	_Gid_t       uint32
)

type Timespec struct {
	Sec  int64
	Nsec int64
}

type Timeval struct {
	Sec  int64
	Usec int64
}

type Rusage struct {
	Utime, Stime                            Timeval
	Maxrss, Ixrss, Idrss, Isrss             int64
	Minflt, Majflt, Nswap, Inblock, Oublock int64
	Msgsnd, Msgrcv, Nsignals, Nvcsw, Nivcsw int64
}

type Rlimit struct {
	Cur uint64
	Max uint64
}

type Dirent struct {
	Ino       uint64
	Off       int64
	Reclen    uint16
	Type      uint8
	Name      [256]int8
	Pad_cgo_0 [5]byte
}
type Termios struct {
	Iflag  uint32
	Oflag  uint32
	Cflag  uint32
	Lflag  uint32
	Cc     [20]uint8
	Ispeed uint32
	Ospeed uint32
}

type Winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

type Utsname struct {
	Sysname    [150]int8
	Nodename   [150]int8
	Release    [150]int8
	Version    [150]int8
	Machine    [150]int8
	Domainname [150]int8
}

type Iovec struct {
	Base *byte
	Len  uint64
}

func (iov *Iovec) SetLen(length int) { iov.Len = uint64(length) }

type Flock_t struct {
	Type      int16
	Whence    int16
	Pad_cgo_0 [4]byte
	Start     int64
	Len       int64
	Pid       int32
	Pad_cgo_1 [4]byte
}

type FdSet struct{ Bits [16]int64 }

func setTimespec(sec, nsec int64) Timespec { return Timespec{Sec: sec, Nsec: nsec} }
func setTimeval(sec, usec int64) Timeval   { return Timeval{Sec: sec, Usec: usec} }
