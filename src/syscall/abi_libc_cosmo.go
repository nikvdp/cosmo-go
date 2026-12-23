// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

//sys fstatfsLibc(fd int, stat *libcStatfs) (err error) = fstatfs
//sys statfsLibc(path string, stat *libcStatfs) (err error) = statfs
//sys pollLibc(fds *byte, nfds uint64, timeout int32) (n int, err error) = poll
//sys clockGettimeLibc(clock int, time *Timespec) (err error) = clock_gettime
//sys clockGetresLibc(clock int, time *Timespec) (err error) = clock_getres
//sys readvLibc(fd int, iov *Iovec, iovcnt int) (n int, err error) = readv
//sys writevLibc(fd int, iov *Iovec, iovcnt int) (n int, err error) = writev
//sys dup3Libc(oldfd int, newfd int, flags int) (err error) = dup3

// Reached only through the numeric dispatcher.

//sys fdatasyncLibc(fd int) (err error) = fdatasync
//sys getresgidLibc(rgid *uint32, egid *uint32, sgid *uint32) (err error) = getresgid
//sys getresuidLibc(ruid *uint32, euid *uint32, suid *uint32) (err error) = getresuid
//sys getsidLibc(pid int) (sid int, err error) = getsid
//sys gettidLibc() (tid int) = gettid
//sys syncLibc() = sync
