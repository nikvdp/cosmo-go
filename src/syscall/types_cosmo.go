// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

type libcStat struct {
	Dev, Ino, Nlink            uint64
	Mode, Uid, Gid, Flags      uint32
	Rdev                       uint64
	Size, Blksize, Blocks      int64
	Atim, Mtim, Ctim, Birthtim Timespec
	Gen                        uint64
}

type libcStatfs struct {
	Type, Bsize, Blocks, Bfree, Bavail, Files, Ffree int64
	Fsid                                             Fsid
	Namelen, Frsize, Flags                           int64
	Spare                                            [4]int64
	Owner                                            uint32
	Fstypename                                       [16]int8
}

type libcTermios struct {
	Iflag, Oflag, Cflag, Lflag uint32
	Cc                         [20]uint8
	Ispeed, Ospeed             uint32
}

type libcUtsname struct {
	Sysname, Nodename, Release, Version, Machine, Domainname [150]int8
}

type libcCmsghdr struct {
	Len         uint32
	_           uint32
	Level, Type int32
}

type Winsize struct{ Row, Col, Xpixel, Ypixel uint16 }

func setTimespec(sec, nsec int64) Timespec { return Timespec{Sec: sec, Nsec: nsec} }
func setTimeval(sec, usec int64) Timeval   { return Timeval{Sec: sec, Usec: usec} }
func (iov *Iovec) SetLen(length int)       { iov.Len = uint64(length) }
func (m *Msghdr) SetControllen(length int) { m.Controllen = uint64(length) }
func (c *Cmsghdr) SetLen(length int)       { c.Len = uint64(length) }
func (r *PtraceRegs) PC() uint64           { return r.cosmoPC() }
func (r *PtraceRegs) SetPC(pc uint64)      { r.cosmoSetPC(pc) }
