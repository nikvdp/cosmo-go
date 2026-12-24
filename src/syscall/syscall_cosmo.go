// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

// Cosmopolitan libc calls used by package syscall. This file is also input to
// mksyscall.pl, which generates the call bodies and static libc imports.
package syscall

import (
	"internal/abi"
	"sync"
	"unsafe"
)

func init() { execveLibc = execve }

func syscall(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func syscallX(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func syscall6X(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func rawSyscall(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func rawSyscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func rawSyscall6X(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func syscallPtr(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)

func Access(path string, mode uint32) error       { return faccessatHost(int(hostATFDCWD), path, mode, 0) }
func Chown(path string, uid, gid int) error       { return fchownatHost(int(hostATFDCWD), path, uid, gid, 0) }
func Creat(path string, mode uint32) (int, error) { return Open(path, O_CREAT|O_WRONLY|O_TRUNC, mode) }
func Link(oldpath, newpath string) error          { return Linkat(atFDCWD, oldpath, atFDCWD, newpath, 0) }
func Lchown(path string, uid, gid int) error {
	return fchownatHost(int(hostATFDCWD), path, uid, gid, int(hostATSymlinkNofollow))
}
func Mkdir(path string, mode uint32) error { return Mkdirat(atFDCWD, path, mode) }
func Open(path string, flags int, mode uint32) (int, error) {
	return openatHost(int(hostATFDCWD), path, openFlagsToHost(flags), mode)
}
func Readlink(path string, buf []byte) (int, error) {
	return readlinkatHost(int(hostATFDCWD), path, buf)
}
func Rename(oldpath, newpath string) error  { return Renameat(atFDCWD, oldpath, atFDCWD, newpath) }
func Rmdir(path string) error               { return unlinkatHost(int(hostATFDCWD), path, int(hostATRemovedir)) }
func Symlink(oldpath, newpath string) error { return symlinkatHost(oldpath, int(hostATFDCWD), newpath) }
func Unlink(path string) error              { return unlinkatHost(int(hostATFDCWD), path, 0) }
func Linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
	return linkatHost(dirfdToHost(olddirfd), oldpath, dirfdToHost(newdirfd), newpath, atFlagsToHost(flags))
}
func Mkdirat(dirfd int, path string, mode uint32) error {
	return mkdiratHost(dirfdToHost(dirfd), path, mode)
}
func Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) error {
	return renameatHost(dirfdToHost(olddirfd), oldpath, dirfdToHost(newdirfd), newpath)
}
func fcntl(fd int, cmd int, arg int) (int, error) {
	return fcntlHost(fd, fcntlCmdToHost(cmd), uintptr(arg))
}

//go:cgo_import_static sys_fallocate
func libc_sys_fallocate_trampoline()

// Fallocate reserves file space on Linux. Other hosts return ENOTSUP rather
// than substituting a truncate, which does not guarantee space allocation.
func Fallocate(fd int, mode uint32, off, length int64) error {
	_, _, errno := Syscall6(SYS_FALLOCATE, uintptr(fd), uintptr(mode), uintptr(off), uintptr(length), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

const (
	atFDCWD           = -100
	atSymlinkNofollow = 0x100
	atRemovedir       = 0x200
	atEaccess         = 0x200
	atEmptyPath       = 0x1000
)

func Fstat(fd int, stat *Stat_t) error {
	var host libcStat
	if err := fstatLibc(fd, &host); err != nil {
		return err
	}
	statFromLibc(stat, &host)
	return nil
}

func Stat(path string, stat *Stat_t) error {
	var host libcStat
	if err := statLibc(path, &host); err != nil {
		return err
	}
	statFromLibc(stat, &host)
	return nil
}

func Lstat(path string, stat *Stat_t) error {
	var host libcStat
	if err := lstatLibc(path, &host); err != nil {
		return err
	}
	statFromLibc(stat, &host)
	return nil
}

func fstatatHost(dirfd int, path string, stat *Stat_t, flags int) error {
	var host libcStat
	if err := fstatatLibc(dirfd, path, &host, flags); err != nil {
		return err
	}
	statFromLibc(stat, &host)
	return nil
}

func Uname(buf *Utsname) error {
	var host libcUtsname
	if err := unameLibc(&host); err != nil {
		return err
	}
	unameFromLibc(buf, &host)
	return nil
}

func Fstatfs(fd int, stat *Statfs_t) error {
	var host libcStatfs
	if err := fstatfsLibc(fd, &host); err != nil {
		return err
	}
	statfsFromLibc(stat, &host)
	return nil
}

func Statfs(path string, stat *Statfs_t) error {
	var host libcStatfs
	if err := statfsLibc(path, &host); err != nil {
		return err
	}
	statfsFromLibc(stat, &host)
	return nil
}

func Pipe(p []int) error { return Pipe2(p, 0) }
func Pipe2(p []int, flags int) error {
	if len(p) != 2 {
		return EINVAL
	}
	var pp [2]_C_int
	if err := pipe2(&pp, flags); err != nil {
		return err
	}
	p[0], p[1] = int(pp[0]), int(pp[1])
	return nil
}

func Getwd() (string, error) {
	var buf [PathMax]byte
	n, err := getcwd(buf[:])
	if err != nil {
		return "", err
	}
	if n < 1 || n > len(buf) {
		return "", EINVAL
	}
	if buf[n-1] == 0 {
		n--
	}
	return string(buf[:n]), nil
}

const ImplementsGetwd = true

func Getgroups() ([]int, error) {
	n, err := getgroups(0, nil)
	if err != nil || n == 0 {
		return nil, err
	}
	if n < 0 || n > 1<<20 {
		return nil, EINVAL
	}
	a := make([]_Gid_t, n)
	n, err = getgroups(n, &a[0])
	if err != nil {
		return nil, err
	}
	g := make([]int, n)
	for i := range g {
		g[i] = int(a[i])
	}
	return g, nil
}

type cosmoDirState struct {
	dir     uintptr
	pending Dirent
	has     bool
}

var cosmoDirs struct {
	sync.Mutex
	m map[int]*cosmoDirState
}

func ReadDirent(fd int, buf []byte) (int, error) {
	cosmoDirs.Lock()
	defer cosmoDirs.Unlock()
	if cosmoDirs.m == nil {
		cosmoDirs.m = make(map[int]*cosmoDirState)
	}
	d := cosmoDirs.m[fd]
	if d == nil {
		fd2, err := Dup(fd)
		if err != nil {
			return 0, err
		}
		r, _, err := fdopendir(fd2)
		if err != nil {
			closeHost(fd2)
			return 0, err
		}
		d = &cosmoDirState{dir: r}
		cosmoDirs.m[fd] = d
	}
	n := 0
	for {
		if !d.has {
			var result *Dirent
			errno := readdir_r(d.dir, &d.pending, &result)
			if errno != 0 {
				delete(cosmoDirs.m, fd)
				closeCosmoDir(d.dir)
				return n, errno
			}
			if result == nil {
				delete(cosmoDirs.m, fd)
				closeCosmoDir(d.dir)
				return n, nil
			}
			d.has = true
		}
		name := (*[len(Dirent{}.Name)]byte)(unsafe.Pointer(&d.pending.Name))[:]
		nameLen := 0
		for nameLen < len(name) && name[nameLen] != 0 {
			nameLen++
		}
		reclen := (int(unsafe.Offsetof(Dirent{}.Name)) + nameLen + 1 + 7) &^ 7
		if reclen > len(buf)-n {
			if n == 0 {
				return 0, EINVAL
			}
			return n, nil
		}
		rec := buf[n : n+reclen]
		clear(rec)
		putCosmoUint64(rec[0:8], d.pending.Ino)
		putCosmoUint64(rec[8:16], uint64(d.pending.Off))
		rec[16], rec[17] = byte(reclen), byte(reclen>>8)
		rec[18] = d.pending.Type
		copy(rec[int(unsafe.Offsetof(Dirent{}.Name)):], name[:nameLen])
		n += reclen
		d.has = false
	}
}

func putCosmoUint64(b []byte, x uint64) {
	for i := range 8 {
		b[i] = byte(x >> (8 * i))
	}
}

func closeCosmoDir(dir uintptr) error { return closedir(dir) }

func Close(fd int) error {
	cosmoDirs.Lock()
	if d := cosmoDirs.m[fd]; d != nil {
		delete(cosmoDirs.m, fd)
		closeCosmoDir(d.dir)
	}
	cosmoDirs.Unlock()
	return closeHost(fd)
}

func resetCosmoDir(fd int) {
	cosmoDirs.Lock()
	if d := cosmoDirs.m[fd]; d != nil {
		delete(cosmoDirs.m, fd)
		closeCosmoDir(d.dir)
	}
	cosmoDirs.Unlock()
}

func Seek(fd int, offset int64, whence int) (int64, error) {
	resetCosmoDir(fd)
	return seekHost(fd, offset, whence)
}

func direntIno(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Ino), unsafe.Sizeof(Dirent{}.Ino))
}
func direntReclen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Reclen), unsafe.Sizeof(Dirent{}.Reclen))
}
func direntNamlen(buf []byte) (uint64, bool) {
	reclen, ok := direntReclen(buf)
	if !ok || reclen < uint64(unsafe.Offsetof(Dirent{}.Name)) {
		return 0, false
	}
	return reclen - uint64(unsafe.Offsetof(Dirent{}.Name)), true
}

func UtimesNano(path string, ts []Timespec) error {
	if len(ts) != 2 {
		return EINVAL
	}
	return utimensatHost(int(hostATFDCWD), path, (*[2]Timespec)(unsafe.Pointer(&ts[0])), 0)
}

func utimensat(dirfd int, path string, times *[2]Timespec, flags int) error {
	return utimensatHost(dirfdToHost(dirfd), path, times, atFlagsToHost(flags))
}

func Mkfifo(path string, mode uint32) error {
	return mknodatHost(int(hostATFDCWD), path, mode|S_IFIFO, 0)
}

func Mmap(fd int, offset int64, length int, prot, flags int) ([]byte, error) {
	return mapper.Mmap(fd, offset, length, prot, flags)
}
func Munmap(b []byte) error { return mapper.Munmap(b) }

var mapper = &mmapper{active: make(map[*byte][]byte), mmap: mmapTranslated, munmap: munmap}

//sys faccessatHost(dirfd int, path string, mode uint32, flags int) (err error) = faccessat
//sys fchmodatHost(dirfd int, path string, mode uint32, flags int) (err error) = fchmodat
//sys fchownatHost(dirfd int, path string, uid int, gid int, flags int) (err error) = fchownat
//sys linkatHost(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) (err error) = linkat
//sys mkdiratHost(dirfd int, path string, mode uint32) (err error) = mkdirat
//sys openatHost(dirfd int, path string, flags int, mode uint32) (fd int, err error) = openat
//sys readlinkatHost(dirfd int, path string, buf []byte) (n int, err error) = readlinkat
//sys renameatHost(olddirfd int, oldpath string, newdirfd int, newpath string) (err error) = renameat
//sys symlinkatHost(oldpath string, newdirfd int, newpath string) (err error) = symlinkat
//sys unlinkatHost(dirfd int, path string, flags int) (err error) = unlinkat
//sys getcwd(buf []byte) (n int, err error) = __getcwd
//sys fstatatLibc(dirfd int, path string, stat *libcStat, flags int) (err error) = fstatat
//sys utimensatHost(dirfd int, path string, times *[2]Timespec, flag int) (err error) = utimensat
//sys mknodatHost(dirfd int, path string, mode uint32, dev uint64) (err error) = sys_mknodat
//sysnb pipe2(p *[2]_C_int, flags int) (err error)
//sys getgroups(n int, list *_Gid_t) (nn int, err error)
//sys Chdir(path string) (err error)
//sys Chmod(path string, mode uint32) (err error) = chmod
//sys closeHost(fd int) (err error) = close
//sys Dup(fd int) (nfd int, err error)
//sys Fchdir(fd int) (err error)
//sys Fchmod(fd int, mode uint32) (err error)
//sys Fchown(fd int, uid int, gid int) (err error)
//sys flockLibc(fd int, how int) (err error) = flock
//sys fstatLibc(fd int, stat *libcStat) (err error) = fstat
//sys Fsync(fd int) (err error)
//sys Ftruncate(fd int, length int64) (err error)
//sysnb Getegid() (egid int)
//sysnb Geteuid() (euid int)
//sysnb Getgid() (gid int)
//sysnb Getpgid(pid int) (pgid int, err error)
//sysnb Getpgrp() (pgrp int)
//sysnb Getpid() (pid int)
//sysnb Getppid() (ppid int)
//sysnb Getuid() (uid int)
//sys Getrlimit(which int, lim *Rlimit) (err error)
//sysnb Getrusage(who int, rusage *Rusage) (err error)
//sys getpriorityLibc(which int, who int) (prio int, err error) = getpriority
//sysnb Gettimeofday(tv *Timeval) (err error)
//sys Kill(pid int, signum Signal) (err error)
//sys lstatLibc(path string, stat *libcStat) (err error) = lstat
//sys Nanosleep(time *Timespec, leftover *Timespec) (err error)
//sys pread(fd int, p []byte, offset int64) (n int, err error)
//sys Madvise(b []byte, advice int) (err error)
//sys unameLibc(buf *libcUtsname) (err error) = uname
//sys Mlock(b []byte) (err error)
//sys msyncHost(b []byte, flags int) (err error) = msync
//sys Munlock(b []byte) (err error)
//sys pwrite(fd int, p []byte, offset int64) (n int, err error)
//sys Mprotect(b []byte, prot int) (err error)
//sys seekHost(fd int, offset int64, whence int) (newoffset int64, err error) = lseek
//sys statLibc(path string, stat *libcStat) (err error) = stat
//sys Truncate(path string, length int64) (err error)
//sys Utimes(path string, times *[2]Timeval) (err error) = utimes
//sys Umask(mask int) (oldmask int)
//sys write(fd int, p []byte) (n int, err error)
//sys mmapHost(addr uintptr, length uintptr, prot int, flags int, fd int, offset int64) (xaddr uintptr, err error) = mmap
//sys read(fd int, p []byte) (n int, err error)
//sys readlen(fd int, buf *byte, nbuf int) (n int, err error) = read

func Getpriority(which int, who int) (int, error) {
	r1, _, err := Syscall(SYS_GETPRIORITY, uintptr(which), uintptr(who), 0)
	if err != 0 {
		return 0, err
	}
	return int(r1), nil
}

func Msync(b []byte, flags int) error {
	return msyncHost(b, msyncFlagsToHost(flags))
}
//sys sendfile(outfd int, infd int, offset *int64, count int) (written int, err error)
//sysnb ioctlExec(fd int, req uintptr, arg uintptr) (err error) = ioctl
//sys munmap(addr uintptr, length uintptr) (err error)
//sysnb fork() (pid int, err error)
//sysnb execve(path *byte, argv **byte, envp **byte) (err error)
//sysnb setsid() (pid int, err error)
//sys Setpriority(which int, who int, prio int) (err error)
//sysnb Tcgetpgrp(fd int) (pgid int32, err error)
//sysnb Tcsetpgrp(fd int, pgid int32) (err error)
//sysnb setpgid(pid int, pgid int) (err error)
//sysnb chroot(path string) (err error)
//sysnb setgroups(ngid int, gid *_Gid_t) (err error)
//sysnb setgid(gid int) (err error)
//sys tcgetattrLibc(fd int, termios *libcTermios) (err error) = tcgetattr
//sys tcsetattrLibc(fd int, action int, termios *libcTermios) (err error) = tcsetattr
//sysnb setuid(uid int) (err error)

// Credential setters need process-wide coordination that Cosmopolitan's raw
// libc calls don't provide to a multithreaded Go process. Keep the child-side
// private setters used after fork, but fail public calls rather than changing
// only one OS thread.
func Setuid(uid int) error                         { return ENOTSUP }
func Setgid(gid int) error                         { return ENOTSUP }
func Setreuid(ruid int, euid int) error            { return ENOTSUP }
func Setregid(rgid int, egid int) error            { return ENOTSUP }
func Setresuid(ruid int, euid int, suid int) error { return ENOTSUP }
func Setresgid(rgid int, egid int, sgid int) error { return ENOTSUP }

//sysnb dup2(oldfd int, newfd int) (err error)
//sysnb fcntlHost(fd int, cmd int, arg uintptr) (val int, err error) = fcntl
//sysnb setrlimit(which int, lim *Rlimit) (err error)
//sysnb exit(code int) (err error) = _exit
//sys wait4Host(pid int, wstatus *_C_int, options int, rusage *Rusage) (wpid int, err error) = wait4

var dupTrampoline = abi.FuncPCABI0(libc_dup2_trampoline)

type WaitStatus uint32

func (w WaitStatus) Exited() bool { return w&0x7f == 0 }
func (w WaitStatus) ExitStatus() int {
	if !w.Exited() {
		return -1
	}
	return int(w>>8) & 0xff
}
func (w WaitStatus) Signaled() bool { return w&0x7f != 0x7f && w&0x7f != 0 }
func (w WaitStatus) Signal() Signal {
	if !w.Signaled() {
		return -1
	}
	return Signal(w & 0x7f)
}
func (w WaitStatus) CoreDump() bool  { return w.Signaled() && w&0x80 != 0 }
func (w WaitStatus) Stopped() bool   { return w&0xff == 0x7f }
func (w WaitStatus) Continued() bool { return w == 0xffff }
func (w WaitStatus) StopSignal() Signal {
	if !w.Stopped() {
		return -1
	}
	return Signal(w>>8) & 0xff
}
func (w WaitStatus) TrapCause() int { return -1 }
func Wait4(pid int, wstatus *WaitStatus, options int, rusage *Rusage) (int, error) {
	var s _C_int
	p, err := wait4Translated(pid, &s, options, rusage)
	if wstatus != nil {
		*wstatus = WaitStatus(s)
	}
	return p, err
}
