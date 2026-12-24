// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall_test

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// numericCall makes a numeric system call, using the three-argument entry
// point when the arguments fit.
type numericCall func(trap uintptr, args ...uintptr) (uintptr, syscall.Errno)

func scheduledCall(trap uintptr, args ...uintptr) (uintptr, syscall.Errno) {
	var a [6]uintptr
	if copy(a[:], args) <= 3 {
		r, _, errno := syscall.Syscall(trap, a[0], a[1], a[2])
		return r, errno
	}
	r, _, errno := syscall.Syscall6(trap, a[0], a[1], a[2], a[3], a[4], a[5])
	return r, errno
}

func rawCall(trap uintptr, args ...uintptr) (uintptr, syscall.Errno) {
	var a [6]uintptr
	if copy(a[:], args) <= 3 {
		r, _, errno := syscall.RawSyscall(trap, a[0], a[1], a[2])
		return r, errno
	}
	r, _, errno := syscall.RawSyscall6(trap, a[0], a[1], a[2], a[3], a[4], a[5])
	return r, errno
}

// pinned keeps the memory passed to numericCalls on the heap and reachable,
// because a numericCall hides its pointers from the compiler.
var pinned []any

func addr[T any](p *T) uintptr {
	pinned = append(pinned, p)
	return uintptr(unsafe.Pointer(p))
}

func cstr(t *testing.T, s string) uintptr {
	p, err := syscall.BytePtrFromString(s)
	if err != nil {
		t.Fatal(err)
	}
	return addr(p)
}

// forEachCall runs f with the scheduled and the raw entry points.
func forEachCall(t *testing.T, f func(t *testing.T, call numericCall)) {
	t.Run("Syscall", func(t *testing.T) { f(t, scheduledCall) })
	t.Run("RawSyscall", func(t *testing.T) { f(t, rawCall) })
}

// must fails the test unless the call succeeds, and returns its result.
func must(t *testing.T, call numericCall, name string, trap uintptr, args ...uintptr) uintptr {
	t.Helper()
	r, errno := call(trap, args...)
	if errno != 0 {
		t.Fatalf("%s: %v", name, errno)
	}
	return r
}

// wantCall fails the test unless the call succeeds and returns want.
func wantCall(t *testing.T, call numericCall, want uintptr, name string, trap uintptr, args ...uintptr) {
	t.Helper()
	if r := must(t, call, name, trap, args...); r != want {
		t.Fatalf("%s = %d; want %d", name, r, want)
	}
}

const atFDCWD = ^uintptr(99) // -100

func TestCosmoNumericXattr(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		f, err := os.CreateTemp(t.TempDir(), "attrs")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		path, name := cstr(t, f.Name()), cstr(t, "user.cosmo")
		value := []byte("data")
		if _, errno := call(syscall.SYS_LSETXATTR, path, name, addr(&value[0]), 4, 0); errno == syscall.ENOTSUP {
			t.Skip("extended attributes not supported")
		} else if errno != 0 {
			t.Fatal(errno)
		}
		buf := make([]byte, 1024)
		n := must(t, call, "llistxattr", syscall.SYS_LLISTXATTR, path, addr(&buf[0]), uintptr(len(buf)))
		if !strings.Contains(string(buf[:n]), "user.cosmo\x00") {
			t.Fatalf("attribute names = %q", buf[:n])
		}
		wantCall(t, call, 4, "fgetxattr", syscall.SYS_FGETXATTR, f.Fd(), name, addr(&buf[0]), uintptr(len(buf)))
		if string(buf[:4]) != "data" {
			t.Fatalf("attribute value = %q", buf[:4])
		}
		must(t, call, "removexattr", syscall.SYS_REMOVEXATTR, path, name)
		if _, errno := call(syscall.SYS_LGETXATTR, path, name, 0, 0); errno != syscall.ENODATA {
			t.Fatalf("read removed attribute: %v, want ENODATA", errno)
		}
	})
}

func TestCosmoPreserveOwner(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "owner")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		t.Fatal(err)
	}
	if err := os.Lchown(f.Name(), int(st.Uid), int(st.Gid)); err != nil {
		t.Fatal(err)
	}
	if err := f.Chown(-1, int(st.Gid)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(f.Name()+".missing", -1, -1); !os.IsNotExist(err) {
		t.Fatalf("chown missing file: %v, want ENOENT", err)
	}
	if syscall.CosmoHostIsWindows() {
		forEachCall(t, func(t *testing.T, call numericCall) {
			other := uintptr(st.Uid ^ 1)
			if _, errno := call(syscall.SYS_FCHOWN, f.Fd(), other, ^uintptr(0)); errno != syscall.ENOTSUP {
				t.Fatalf("change file owner: %v, want ENOTSUP", errno)
			}
			if _, errno := call(syscall.SYS_FCHOWNAT, atFDCWD, cstr(t, f.Name()), ^uintptr(0), uintptr(st.Gid^1), 0); errno != syscall.ENOTSUP {
				t.Fatalf("change file group: %v, want ENOTSUP", errno)
			}
		})
	}
}

func TestCosmoFallocate(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "allocate")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := syscall.Fallocate(int(f.Fd()), 0, 1024, 4096); err == syscall.ENOTSUP {
		t.Skip("file allocation not supported")
	} else if err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 5120 {
		t.Fatalf("size = %d, want 5120", info.Size())
	}
	forEachCall(t, func(t *testing.T, call numericCall) {
		if _, errno := call(syscall.SYS_FALLOCATE, f.Fd(), 0, 0, 0); errno != syscall.EINVAL {
			t.Fatalf("zero length: %v, want EINVAL", errno)
		}
	})
}

func TestCosmoNumericFile(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		dir := t.TempDir()
		dirfd := must(t, call, "openat dir", syscall.SYS_OPENAT, atFDCWD, cstr(t, dir), syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
		fd := must(t, call, "openat", syscall.SYS_OPENAT, dirfd, cstr(t, "f"), syscall.O_RDWR|syscall.O_CREAT|syscall.O_EXCL|syscall.O_CLOEXEC, 0o600)

		data := []byte("0123456789")
		wantCall(t, call, 10, "write", syscall.SYS_WRITE, fd, addr(&data[0]), 10)
		wantCall(t, call, 2, "pwrite64", syscall.SYS_PWRITE64, fd, addr(&data[0]), 2, 5)
		buf := make([]byte, 16)
		wantCall(t, call, 10, "pread64", syscall.SYS_PREAD64, fd, addr(&buf[0]), 16, 0)
		if string(buf[:10]) != "0123401789" {
			t.Fatalf("pread64 data = %q", buf[:10])
		}
		wantCall(t, call, 5<<32, "lseek", syscall.SYS_LSEEK, fd, 5<<32, 0)
		wantCall(t, call, 3, "lseek", syscall.SYS_LSEEK, fd, 3, 0)
		wantCall(t, call, 7, "read", syscall.SYS_READ, fd, addr(&buf[0]), 16)
		if string(buf[:7]) != "3401789" {
			t.Fatalf("read data = %q", buf[:7])
		}

		iov := make([]syscall.Iovec, 2)
		iov[0].Base, iov[1].Base = &data[0], &data[8]
		iov[0].SetLen(3)
		iov[1].SetLen(2)
		wantCall(t, call, 0, "lseek", syscall.SYS_LSEEK, fd, 0, 0)
		wantCall(t, call, 5, "writev", syscall.SYS_WRITEV, fd, addr(&iov[0]), 2)
		iov[0].Base, iov[1].Base = &buf[0], &buf[3]
		wantCall(t, call, 0, "lseek", syscall.SYS_LSEEK, fd, 0, 0)
		wantCall(t, call, 5, "readv", syscall.SYS_READV, fd, addr(&iov[0]), 2)
		if string(buf[:5]) != "01289" {
			t.Fatalf("readv data = %q", buf[:5])
		}

		must(t, call, "fsync", syscall.SYS_FSYNC, fd)
		must(t, call, "fdatasync", syscall.SYS_FDATASYNC, fd)
		must(t, call, "sync", syscall.SYS_SYNC)
		must(t, call, "ftruncate", syscall.SYS_FTRUNCATE, fd, 4)
		must(t, call, "fchmod", syscall.SYS_FCHMOD, fd, 0o640)
		must(t, call, "fchown", syscall.SYS_FCHOWN, fd, uintptr(os.Getuid()), uintptr(os.Getgid()))
		var st syscall.Stat_t
		must(t, call, "fstat", syscall.SYS_FSTAT, fd, addr(&st))
		if st.Size != 4 || st.Mode&0o777 != 0o640 || st.Mode&syscall.S_IFMT != syscall.S_IFREG {
			t.Fatalf("fstat size = %d, mode = %#o", st.Size, st.Mode)
		}

		must(t, call, "flock", syscall.SYS_FLOCK, fd, syscall.LOCK_EX|syscall.LOCK_NB)
		must(t, call, "flock", syscall.SYS_FLOCK, fd, syscall.LOCK_UN)
		lk := syscall.Flock_t{Type: syscall.F_WRLCK}
		must(t, call, "fcntl F_SETLK", syscall.SYS_FCNTL, fd, syscall.F_SETLK, addr(&lk))
		// A process never conflicts with its own lock.
		must(t, call, "fcntl F_GETLK", syscall.SYS_FCNTL, fd, syscall.F_GETLK, addr(&lk))
		if lk.Type != syscall.F_UNLCK {
			t.Fatalf("F_GETLK type = %d; want F_UNLCK", lk.Type)
		}

		dup := must(t, call, "dup", syscall.SYS_DUP, fd)
		if flags := must(t, call, "F_GETFD", syscall.SYS_FCNTL, dup, syscall.F_GETFD, 0); flags != 0 {
			t.Fatalf("F_GETFD after dup = %d", flags)
		}
		wantCall(t, call, dup, "dup3", syscall.SYS_DUP3, fd, dup, syscall.O_CLOEXEC)
		wantCall(t, call, syscall.FD_CLOEXEC, "F_GETFD", syscall.SYS_FCNTL, dup, syscall.F_GETFD, 0)
		must(t, call, "close", syscall.SYS_CLOSE, dup)
		if _, errno := call(syscall.SYS_CLOSE, dup); errno != syscall.EBADF {
			t.Fatalf("second close: %v; want EBADF", errno)
		}

		must(t, call, "mkdirat", syscall.SYS_MKDIRAT, dirfd, cstr(t, "d"), 0o700)
		must(t, call, "linkat", syscall.SYS_LINKAT, dirfd, cstr(t, "f"), dirfd, cstr(t, "hard"), 0)
		must(t, call, "renameat", syscall.SYS_RENAMEAT, dirfd, cstr(t, "hard"), dirfd, cstr(t, "g"))
		must(t, call, "symlinkat", syscall.SYS_SYMLINKAT, cstr(t, "f"), dirfd, cstr(t, "sym"))
		wantCall(t, call, 1, "readlinkat", syscall.SYS_READLINKAT, dirfd, cstr(t, "sym"), addr(&buf[0]), 16)
		if buf[0] != 'f' {
			t.Fatalf("readlinkat data = %q", buf[:1])
		}
		must(t, call, "fstatat", sysFstatat, dirfd, cstr(t, "sym"), addr(&st), 0x100) // AT_SYMLINK_NOFOLLOW
		if st.Mode&syscall.S_IFMT != syscall.S_IFLNK {
			t.Fatalf("fstatat AT_SYMLINK_NOFOLLOW mode = %#o; want a symlink", st.Mode)
		}
		must(t, call, "fchmodat", syscall.SYS_FCHMODAT, dirfd, cstr(t, "f"), 0o600)
		must(t, call, "fchownat", syscall.SYS_FCHOWNAT, dirfd, cstr(t, "f"), uintptr(os.Getuid()), uintptr(os.Getgid()), 0)
		must(t, call, "faccessat", syscall.SYS_FACCESSAT, dirfd, cstr(t, "f"), 6)
		times := []syscall.Timespec{{Sec: 1e9}, {Sec: 1e9 + 1}}
		must(t, call, "utimensat", syscall.SYS_UTIMENSAT, dirfd, cstr(t, "f"), addr(&times[0]), 0)
		must(t, call, "fstat", syscall.SYS_FSTAT, fd, addr(&st))
		if st.Mtim.Sec != 1e9+1 || st.Nlink != 2 {
			t.Fatalf("after utimensat and linkat: mtime = %d, nlink = %d", st.Mtim.Sec, st.Nlink)
		}
		must(t, call, "mknodat", syscall.SYS_MKNODAT, dirfd, cstr(t, "fifo"), syscall.S_IFIFO|0o600, 0)
		must(t, call, "fstatat", sysFstatat, dirfd, cstr(t, "fifo"), addr(&st), 0)
		if st.Mode&syscall.S_IFMT != syscall.S_IFIFO {
			t.Fatalf("mknodat mode = %#o; want a FIFO", st.Mode)
		}
		must(t, call, "unlinkat", syscall.SYS_UNLINKAT, dirfd, cstr(t, "g"), 0)
		must(t, call, "unlinkat dir", syscall.SYS_UNLINKAT, dirfd, cstr(t, "d"), 0x200) // AT_REMOVEDIR
		if _, errno := call(syscall.SYS_OPENAT, dirfd, cstr(t, "d"), syscall.O_RDONLY, 0); errno != syscall.ENOENT {
			t.Fatalf("openat removed directory: %v; want ENOENT", errno)
		}

		var fs syscall.Statfs_t
		must(t, call, "statfs", syscall.SYS_STATFS, cstr(t, dir), addr(&fs))
		if fs.Bsize <= 0 {
			t.Fatalf("statfs bsize = %d", fs.Bsize)
		}
		fs = syscall.Statfs_t{}
		must(t, call, "fstatfs", syscall.SYS_FSTATFS, fd, addr(&fs))
		if fs.Bsize <= 0 {
			t.Fatalf("fstatfs bsize = %d", fs.Bsize)
		}

		out := must(t, call, "openat out", syscall.SYS_OPENAT, dirfd, cstr(t, "out"), syscall.O_RDWR|syscall.O_CREAT, 0o600)
		var off int64
		if r, errno := call(syscall.SYS_SENDFILE, out, fd, addr(&off), 4); errno != 0 || r != 4 || off != 4 {
			t.Fatalf("sendfile = %d, %v, offset %d; want 4, 0, 4", r, errno, off)
		}
		must(t, call, "close", syscall.SYS_CLOSE, out)
		must(t, call, "close", syscall.SYS_CLOSE, fd)
		must(t, call, "close", syscall.SYS_CLOSE, dirfd)
		if got, err := os.ReadFile(filepath.Join(dir, "out")); err != nil || string(got) != "0128" {
			t.Fatalf("sendfile data = %q, %v", got, err)
		}
	})
}

func TestCosmoNumericDirectory(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		dir, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		old := must(t, call, "openat", syscall.SYS_OPENAT, atFDCWD, cstr(t, "."), syscall.O_RDONLY|syscall.O_DIRECTORY, 0)
		defer call(syscall.SYS_CLOSE, old)
		must(t, call, "chdir", syscall.SYS_CHDIR, cstr(t, dir))
		buf := make([]byte, 4096)
		n, errno := call(syscall.SYS_GETCWD, addr(&buf[0]), 4096)
		must(t, call, "fchdir", syscall.SYS_FCHDIR, old)
		// The result counts the terminating NUL.
		if errno != 0 || n != uintptr(len(dir)+1) || string(buf[:len(dir)]) != dir {
			t.Fatalf("getcwd = %d, %v, %q; want %d, 0, %q", n, errno, buf[:len(dir)], len(dir)+1, dir)
		}
		if _, errno := call(syscall.SYS_CHROOT, cstr(t, filepath.Join(dir, "missing"))); errno != syscall.ENOENT && errno != syscall.EPERM {
			t.Fatalf("chroot to a missing directory: %v; want ENOENT or EPERM", errno)
		}
	})
}

func TestCosmoNumericMemory(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		size := uintptr(2 * os.Getpagesize())
		f, err := os.Create(filepath.Join(t.TempDir(), "map"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := f.Truncate(int64(size)); err != nil {
			t.Fatal(err)
		}
		p := must(t, call, "mmap", syscall.SYS_MMAP, 0, size, syscall.PROT_READ, syscall.MAP_SHARED, f.Fd(), 0)
		must(t, call, "mprotect", syscall.SYS_MPROTECT, p, size, syscall.PROT_READ|syscall.PROT_WRITE)
		mem := unsafe.Slice(*(**byte)(unsafe.Pointer(&p)), size)
		copy(mem, "mapped")
		must(t, call, "msync", syscall.SYS_MSYNC, p, size, syscall.MS_SYNC)
		buf := make([]byte, 6)
		if _, err := f.ReadAt(buf, 0); err != nil || string(buf) != "mapped" {
			t.Fatalf("after msync = %q, %v", buf, err)
		}
		must(t, call, "madvise", syscall.SYS_MADVISE, p, size, syscall.MADV_WILLNEED)
		must(t, call, "mlock", syscall.SYS_MLOCK, p, size)
		must(t, call, "munlock", syscall.SYS_MUNLOCK, p, size)
		must(t, call, "munmap", syscall.SYS_MUNMAP, p, size)

		p = must(t, call, "anonymous mmap", syscall.SYS_MMAP, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON, ^uintptr(0), 0)
		must(t, call, "munmap", syscall.SYS_MUNMAP, p, size)
	})
}

func TestCosmoNumericIdentity(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		wantCall(t, call, uintptr(os.Getpid()), "getpid", syscall.SYS_GETPID)
		wantCall(t, call, uintptr(os.Getppid()), "getppid", syscall.SYS_GETPPID)
		wantCall(t, call, uintptr(os.Getuid()), "getuid", syscall.SYS_GETUID)
		wantCall(t, call, uintptr(os.Geteuid()), "geteuid", syscall.SYS_GETEUID)
		wantCall(t, call, uintptr(os.Getgid()), "getgid", syscall.SYS_GETGID)
		wantCall(t, call, uintptr(os.Getegid()), "getegid", syscall.SYS_GETEGID)
		if tid := must(t, call, "gettid", syscall.SYS_GETTID); int(tid) <= 0 {
			t.Errorf("gettid = %d", int(tid))
		}
		ids := make([]uint32, 3)
		must(t, call, "getresuid", syscall.SYS_GETRESUID, addr(&ids[0]), addr(&ids[1]), addr(&ids[2]))
		if int(ids[0]) != os.Getuid() || int(ids[1]) != os.Geteuid() {
			t.Errorf("getresuid = %v", ids)
		}
		must(t, call, "getresgid", syscall.SYS_GETRESGID, addr(&ids[0]), addr(&ids[1]), addr(&ids[2]))
		if int(ids[0]) != os.Getgid() || int(ids[1]) != os.Getegid() {
			t.Errorf("getresgid = %v", ids)
		}
		groups, err := syscall.Getgroups()
		if err != nil {
			t.Fatal(err)
		}
		wantCall(t, call, uintptr(len(groups)), "getgroups", syscall.SYS_GETGROUPS, 0, 0)

		pgid := must(t, call, "getpgid", syscall.SYS_GETPGID, 0)
		wantCall(t, call, pgid, "getpgid self", syscall.SYS_GETPGID, uintptr(os.Getpid()))
		sid := must(t, call, "getsid", syscall.SYS_GETSID, 0)
		wantCall(t, call, sid, "getsid self", syscall.SYS_GETSID, uintptr(os.Getpid()))

		old := must(t, call, "umask", syscall.SYS_UMASK, 0o27)
		wantCall(t, call, 0o27, "umask", syscall.SYS_UMASK, old)

		must(t, call, "kill 0", syscall.SYS_KILL, uintptr(os.Getpid()), 0)
		prio := must(t, call, "getpriority", syscall.SYS_GETPRIORITY, syscall.PRIO_PROCESS, 0)
		if prio < 1 || prio > 40 {
			t.Errorf("getpriority = %d; want 1 through 40", prio)
		}
		must(t, call, "setpriority", syscall.SYS_SETPRIORITY, syscall.PRIO_PROCESS, 0, 20-prio)
	})
}

func TestCosmoNumericTimeAndLimits(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		now := time.Now().Unix()
		var tv syscall.Timeval
		must(t, call, "gettimeofday", syscall.SYS_GETTIMEOFDAY, addr(&tv), 0)
		var ts syscall.Timespec
		must(t, call, "clock_gettime", syscall.SYS_CLOCK_GETTIME, 0, addr(&ts))
		if tv.Sec < now || tv.Sec > now+60 || ts.Sec < now || ts.Sec > now+60 {
			t.Errorf("gettimeofday = %d, clock_gettime = %d; want about %d", tv.Sec, ts.Sec, now)
		}
		for clock := uintptr(0); clock <= 3; clock++ { // realtime, monotonic, process and thread CPU time
			must(t, call, "clock_gettime", syscall.SYS_CLOCK_GETTIME, clock, addr(&ts))
			must(t, call, "clock_getres", syscall.SYS_CLOCK_GETRES, clock, addr(&ts))
		}
		start := time.Now()
		ts = syscall.Timespec{Nsec: 2e6}
		for { // a signal may interrupt the sleep, which stores the time left
			_, errno := call(syscall.SYS_NANOSLEEP, addr(&ts), addr(&ts))
			if errno == 0 {
				break
			} else if errno != syscall.EINTR {
				t.Fatalf("nanosleep: %v", errno)
			}
		}
		if d := time.Since(start); d < 2*time.Millisecond {
			t.Errorf("nanosleep returned after %v; want at least 2ms", d)
		}

		var lim syscall.Rlimit
		must(t, call, "getrlimit", syscall.SYS_GETRLIMIT, syscall.RLIMIT_CORE, addr(&lim))
		must(t, call, "setrlimit", syscall.SYS_SETRLIMIT, syscall.RLIMIT_CORE, addr(&lim))
		var ru syscall.Rusage
		must(t, call, "getrusage", syscall.SYS_GETRUSAGE, syscall.RUSAGE_SELF, addr(&ru))
		if ru.Utime.Sec == 0 && ru.Utime.Usec == 0 && ru.Stime.Sec == 0 && ru.Stime.Usec == 0 {
			t.Error("getrusage reported no CPU time")
		}
		var u syscall.Utsname
		must(t, call, "uname", syscall.SYS_UNAME, addr(&u))
		if u.Sysname[0] == 0 {
			t.Error("uname reported no system name")
		}
	})
}

// The child of TestCosmoNumericProcess makes the calls that change or end a
// process. Its exit status is the number of the first check that failed.
func init() {
	var call numericCall
	switch os.Getenv("GO_COSMO_NUMERIC_CHILD") {
	case "Syscall":
		call = scheduledCall
	case "RawSyscall":
		call = rawCall
	default:
		return
	}
	code := uintptr(42)
	pid := uintptr(os.Getpid())
	if sid, errno := call(syscall.SYS_SETSID); errno != 0 || sid != pid {
		code = 1
	} else if sid, errno := call(syscall.SYS_GETSID, 0); errno != 0 || sid != pid {
		code = 2
	} else if _, errno := call(syscall.SYS_SETPGID, 0, 0); errno != syscall.EPERM {
		code = 3 // a session leader cannot change its process group
	}
	call(syscall.SYS_EXIT_GROUP, code)
	panic("exit_group returned")
}

func TestCosmoNumericProcess(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	forEachCall(t, func(t *testing.T, call numericCall) {
		mode := filepath.Base(t.Name())
		pid, err := syscall.ForkExec(exe, []string{exe}, &syscall.ProcAttr{
			Env:   append(os.Environ(), "GO_COSMO_NUMERIC_CHILD="+mode),
			Files: []uintptr{0, 1, 2},
		})
		if err != nil {
			t.Fatal(err)
		}
		var status syscall.WaitStatus
		var ru syscall.Rusage
		wantCall(t, call, uintptr(pid), "wait4", syscall.SYS_WAIT4, uintptr(pid), addr(&status), 0, addr(&ru))
		if !status.Exited() || status.ExitStatus() != 42 {
			t.Fatalf("child status = %#x; want exit status 42", uint32(status))
		}
		if _, errno := call(syscall.SYS_WAIT4, uintptr(pid), 0, 0, 0); errno != syscall.ECHILD {
			t.Fatalf("second wait4: %v; want ECHILD", errno)
		}
	})
}

func TestCosmoNumericPipe(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		p := make([]int32, 2)
		must(t, call, "pipe2", syscall.SYS_PIPE2, addr(&p[0]), syscall.O_CLOEXEC|syscall.O_NONBLOCK)
		r, w := uintptr(p[0]), uintptr(p[1])
		defer call(syscall.SYS_CLOSE, r)
		defer call(syscall.SYS_CLOSE, w)
		wantCall(t, call, syscall.FD_CLOEXEC, "F_GETFD", syscall.SYS_FCNTL, r, syscall.F_GETFD, 0)
		b := make([]byte, 1)
		if _, errno := call(syscall.SYS_READ, r, addr(&b[0]), 1); errno != syscall.EAGAIN {
			t.Fatalf("read of an empty nonblocking pipe: %v; want EAGAIN", errno)
		}
		flags := must(t, call, "F_GETFL", syscall.SYS_FCNTL, r, syscall.F_GETFL, 0)
		if flags&syscall.O_NONBLOCK == 0 {
			t.Fatalf("F_GETFL = %#x; want O_NONBLOCK set", flags)
		}
		must(t, call, "F_SETFL", syscall.SYS_FCNTL, r, syscall.F_SETFL, flags&^syscall.O_NONBLOCK)
		if flags := must(t, call, "F_GETFL", syscall.SYS_FCNTL, r, syscall.F_GETFL, 0); flags&syscall.O_NONBLOCK != 0 {
			t.Fatalf("F_GETFL = %#x; want O_NONBLOCK clear", flags)
		}
		wantCall(t, call, 1, "write", syscall.SYS_WRITE, w, addr(&b[0]), 1)
		wantCall(t, call, 1, "read", syscall.SYS_READ, r, addr(&b[0]), 1)
	})
}

func TestCosmoNumericSocket(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		pair := make([]int32, 2)
		must(t, call, "socketpair", syscall.SYS_SOCKETPAIR, syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0, addr(&pair[0]))
		msg, buf := []byte("ping"), make([]byte, 8)
		wantCall(t, call, 4, "write", syscall.SYS_WRITE, uintptr(pair[0]), addr(&msg[0]), 4)
		wantCall(t, call, 4, "read", syscall.SYS_READ, uintptr(pair[1]), addr(&buf[0]), 8)
		must(t, call, "close", syscall.SYS_CLOSE, uintptr(pair[0]))
		must(t, call, "close", syscall.SYS_CLOSE, uintptr(pair[1]))

		ln := must(t, call, "socket", syscall.SYS_SOCKET, syscall.AF_INET, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
		defer call(syscall.SYS_CLOSE, ln)
		one := int32(1)
		must(t, call, "setsockopt", syscall.SYS_SETSOCKOPT, ln, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, addr(&one), 4)
		val, vallen := int32(0), uint32(4)
		must(t, call, "getsockopt", syscall.SYS_GETSOCKOPT, ln, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, addr(&val), addr(&vallen))
		if val == 0 || vallen != 4 {
			t.Fatalf("SO_REUSEADDR = %d, length %d", val, vallen)
		}

		const salen = syscall.SizeofSockaddrInet4
		sa := syscall.RawSockaddrInet4{Family: syscall.AF_INET, Addr: [4]byte{127, 0, 0, 1}}
		must(t, call, "bind", syscall.SYS_BIND, ln, addr(&sa), salen)
		must(t, call, "listen", syscall.SYS_LISTEN, ln, 2)
		n := uint32(salen)
		must(t, call, "getsockname", syscall.SYS_GETSOCKNAME, ln, addr(&sa), addr(&n))
		if sa.Port == 0 || n != salen {
			t.Fatalf("getsockname port = %d, length %d", sa.Port, n)
		}

		for _, accept := range []struct {
			name string
			trap uintptr
			args []uintptr
		}{
			{"accept", syscall.SYS_ACCEPT, nil},
			{"accept4", syscall.SYS_ACCEPT4, []uintptr{syscall.SOCK_CLOEXEC}},
		} {
			c := must(t, call, "socket", syscall.SYS_SOCKET, syscall.AF_INET, syscall.SOCK_STREAM, 0)
			must(t, call, "connect", syscall.SYS_CONNECT, c, addr(&sa), salen)
			var peer syscall.RawSockaddrInet4
			n = salen
			s := must(t, call, accept.name, accept.trap, append([]uintptr{ln, addr(&peer), addr(&n)}, accept.args...)...)
			var local syscall.RawSockaddrInet4
			n = salen
			must(t, call, "getsockname", syscall.SYS_GETSOCKNAME, c, addr(&local), addr(&n))
			if peer.Port != local.Port || peer.Addr != local.Addr {
				t.Fatalf("%s peer = %v; want %v", accept.name, peer, local)
			}
			n = salen
			must(t, call, "getpeername", syscall.SYS_GETPEERNAME, c, addr(&peer), addr(&n))
			if peer.Port != sa.Port {
				t.Fatalf("getpeername port = %d; want %d", peer.Port, sa.Port)
			}

			wantCall(t, call, 4, "sendto", syscall.SYS_SENDTO, c, addr(&msg[0]), 4, syscall.MSG_NOSIGNAL, 0, 0)
			wantCall(t, call, 4, "recvfrom", syscall.SYS_RECVFROM, s, addr(&buf[0]), 8, 0, 0, 0)
			if string(buf[:4]) != "ping" {
				t.Fatalf("recvfrom data = %q", buf[:4])
			}

			clear(buf)
			iov := syscall.Iovec{Base: &msg[0]}
			iov.SetLen(4)
			hdr := syscall.Msghdr{Iov: &iov, Iovlen: 1}
			wantCall(t, call, 4, "sendmsg", syscall.SYS_SENDMSG, s, addr(&hdr), syscall.MSG_NOSIGNAL)
			iov.Base = &buf[0]
			wantCall(t, call, 4, "recvmsg", syscall.SYS_RECVMSG, c, addr(&hdr), 0)
			if string(buf[:4]) != "ping" {
				t.Fatalf("recvmsg data = %q", buf[:4])
			}

			must(t, call, "shutdown", syscall.SYS_SHUTDOWN, c, syscall.SHUT_WR)
			wantCall(t, call, 0, "read after shutdown", syscall.SYS_READ, s, addr(&buf[0]), 8)
			must(t, call, "close", syscall.SYS_CLOSE, c)
			must(t, call, "close", syscall.SYS_CLOSE, s)
		}
	})
}

func TestCosmoNumericSocketAddress(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		fd := must(t, call, "socket", syscall.SYS_SOCKET, syscall.AF_INET, syscall.SOCK_DGRAM, 0)
		defer call(syscall.SYS_CLOSE, fd)
		const salen = syscall.SizeofSockaddrInet4
		sa := syscall.RawSockaddrInet4{Family: syscall.AF_INET, Addr: [4]byte{127, 0, 0, 1}}
		must(t, call, "bind", syscall.SYS_BIND, fd, addr(&sa), salen)
		n := uint32(salen)
		must(t, call, "getsockname", syscall.SYS_GETSOCKNAME, fd, addr(&sa), addr(&n))

		msg, buf := []byte("ping"), make([]byte, 8)
		wantCall(t, call, 4, "sendto", syscall.SYS_SENDTO, fd, addr(&msg[0]), 4, 0, addr(&sa), salen)
		wantCall(t, call, 4, "recvfrom without address", syscall.SYS_RECVFROM, fd, addr(&buf[0]), 8, 0, 0, 0)
		wantCall(t, call, 4, "sendto", syscall.SYS_SENDTO, fd, addr(&msg[0]), 4, 0, addr(&sa), salen)
		var from syscall.RawSockaddrInet4
		n = salen
		wantCall(t, call, 4, "recvfrom", syscall.SYS_RECVFROM, fd, addr(&buf[0]), 8, 0, addr(&from), addr(&n))
		if from != sa || n != salen || string(buf[:4]) != "ping" {
			t.Fatalf("recvfrom address = %v, length %d, data %q; want %v, %d, ping", from, n, buf[:4], sa, salen)
		}
		wantCall(t, call, 4, "sendto", syscall.SYS_SENDTO, fd, addr(&msg[0]), 4, 0, addr(&sa), salen)
		clear(buf)
		from = syscall.RawSockaddrInet4{}
		wantCall(t, call, 2, "truncated recvfrom", syscall.SYS_RECVFROM, fd, addr(&buf[0]), 2, 0, addr(&from), addr(&n))
		if from != sa || n != salen || string(buf[:2]) != "pi" {
			t.Fatalf("truncated recvfrom = %v, length %d, data %q", from, n, buf[:2])
		}

		dir, err := os.MkdirTemp("", "sock") // t.TempDir may exceed the address length
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)
		name := filepath.Join(dir, "s")
		ua := syscall.RawSockaddrUnix{Family: syscall.AF_UNIX}
		for i := range len(name) {
			ua.Path[i] = int8(name[i])
		}
		ualen := uint32(2 + len(name) + 1)
		ufd := must(t, call, "socket", syscall.SYS_SOCKET, syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
		defer call(syscall.SYS_CLOSE, ufd)
		must(t, call, "bind", syscall.SYS_BIND, ufd, addr(&ua), uintptr(ualen))
		var got syscall.RawSockaddrUnix
		n = syscall.SizeofSockaddrUnix
		must(t, call, "getsockname", syscall.SYS_GETSOCKNAME, ufd, addr(&got), addr(&n))
		if got != ua || n != ualen {
			t.Fatalf("Unix getsockname length = %d, address %v; want %d, %v", n, got, ualen, ua)
		}
	})
}

func TestCosmoNumericSocketInet6(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		const salen = syscall.SizeofSockaddrInet6
		sa := syscall.RawSockaddrInet6{Family: syscall.AF_INET6, Addr: [16]byte{15: 1}}
		fd, errno := call(syscall.SYS_SOCKET, syscall.AF_INET6, syscall.SOCK_DGRAM, 0)
		if errno != 0 {
			t.Skipf("no IPv6: %v", errno)
		}
		defer call(syscall.SYS_CLOSE, fd)
		if _, errno := call(syscall.SYS_BIND, fd, addr(&sa), salen); errno == syscall.EADDRNOTAVAIL {
			t.Skip("no IPv6 loopback address")
		} else if errno != 0 {
			t.Fatalf("bind: %v", errno)
		}
		n := uint32(salen)
		must(t, call, "getsockname", syscall.SYS_GETSOCKNAME, fd, addr(&sa), addr(&n))
		if sa.Family != syscall.AF_INET6 || sa.Port == 0 || n != salen {
			t.Fatalf("getsockname = %v, length %d", sa, n)
		}

		msg, buf := []byte("ping"), make([]byte, 8)
		iov := syscall.Iovec{Base: &msg[0]}
		iov.SetLen(4)
		hdr := syscall.Msghdr{Name: (*byte)(unsafe.Pointer(&sa)), Namelen: salen, Iov: &iov, Iovlen: 1}
		wantCall(t, call, 4, "sendmsg", syscall.SYS_SENDMSG, fd, addr(&hdr), 0)
		var from syscall.RawSockaddrInet6
		iov.Base = &buf[0]
		iov.SetLen(2)
		hdr = syscall.Msghdr{Name: (*byte)(unsafe.Pointer(&from)), Namelen: salen, Iov: &iov, Iovlen: 1}
		wantCall(t, call, 2, "recvmsg", syscall.SYS_RECVMSG, fd, addr(&hdr), 0)
		if from.Family != sa.Family || from.Port != sa.Port || from.Addr != sa.Addr || hdr.Namelen != salen {
			t.Fatalf("recvmsg address = %v, length %d; want %v, %d", from, hdr.Namelen, sa, salen)
		}
		if string(buf[:2]) != "pi" {
			t.Fatalf("truncated payload = %q; want pi", buf[:2])
		}
		if hdr.Flags&syscall.MSG_TRUNC == 0 {
			t.Errorf("recvmsg flags = %#x; want MSG_TRUNC", hdr.Flags)
		}
	})
}

func TestCosmoNumericSocketRights(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		pair := make([]int32, 2)
		must(t, call, "socketpair", syscall.SYS_SOCKETPAIR, syscall.AF_UNIX, syscall.SOCK_STREAM, 0, addr(&pair[0]))
		defer call(syscall.SYS_CLOSE, uintptr(pair[0]))
		defer call(syscall.SYS_CLOSE, uintptr(pair[1]))
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		defer w.Close()

		b := []byte{1}
		iov := syscall.Iovec{Base: &b[0]}
		iov.SetLen(1)
		oob := syscall.UnixRights(int(r.Fd()), int(w.Fd()))
		hdr := syscall.Msghdr{Iov: &iov, Iovlen: 1, Control: &oob[0]}
		hdr.SetControllen(len(oob))
		if _, errno := call(syscall.SYS_SENDMSG, uintptr(pair[0]), addr(&hdr), 0); errno == syscall.EOPNOTSUPP && syscall.CosmoHostIsWindows() {
			t.Skip("control messages are not supported on Windows")
		} else if errno != 0 {
			t.Fatalf("sendmsg: %v", errno)
		}
		in := make([]byte, syscall.CmsgSpace(8))
		hdr = syscall.Msghdr{Iov: &iov, Iovlen: 1, Control: &in[0]}
		hdr.SetControllen(len(in))
		wantCall(t, call, 1, "recvmsg", syscall.SYS_RECVMSG, uintptr(pair[1]), addr(&hdr), syscall.MSG_CMSG_CLOEXEC)
		msgs, err := syscall.ParseSocketControlMessage(in[:hdr.Controllen])
		if err != nil || len(msgs) != 1 {
			t.Fatalf("control messages = %v, %v", msgs, err)
		}
		fds, err := syscall.ParseUnixRights(&msgs[0])
		if err != nil || len(fds) != 2 {
			t.Fatalf("descriptors = %v, %v", fds, err)
		}
		wantCall(t, call, syscall.FD_CLOEXEC, "F_GETFD", syscall.SYS_FCNTL, uintptr(fds[0]), syscall.F_GETFD, 0)
		wantCall(t, call, 1, "write", syscall.SYS_WRITE, uintptr(fds[1]), addr(&b[0]), 1)
		wantCall(t, call, 1, "read", syscall.SYS_READ, uintptr(fds[0]), addr(&b[0]), 1)
		must(t, call, "close", syscall.SYS_CLOSE, uintptr(fds[0]))
		must(t, call, "close", syscall.SYS_CLOSE, uintptr(fds[1]))
	})
}

func TestCosmoNumericGetdents64(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		dir := t.TempDir()
		want := map[string]bool{".": true, "..": true}
		for i := range 60 {
			name := fmt.Sprintf("%02d-%s", i, strings.Repeat("x", i))
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			want[name] = true
		}
		fd := must(t, call, "openat", syscall.SYS_OPENAT, atFDCWD, cstr(t, dir), syscall.O_RDONLY|syscall.O_DIRECTORY, 0)
		defer call(syscall.SYS_CLOSE, fd)
		buf := make([]byte, 2048) // too small for the whole directory
		read := func() []byte {
			r, errno := call(syscall.SYS_GETDENTS64, fd, addr(&buf[0]), uintptr(len(buf)))
			if errno == syscall.ENOSYS && !syscall.CosmoHostIsLinux() {
				t.Skip("getdents64 is not supported on this host")
			} else if errno != 0 {
				t.Fatalf("getdents64: %v", errno)
			}
			return buf[:r]
		}
		type entry struct {
			name string
			off  int64
		}
		var entries []entry
		calls := 0
		for b := read(); len(b) > 0; b = read() {
			calls++
			for len(b) > 0 {
				name, _, _ := strings.Cut(string(b[19:binary.LittleEndian.Uint16(b[16:])]), "\x00")
				entries = append(entries, entry{name, int64(binary.LittleEndian.Uint64(b[8:]))})
				if !want[name] {
					t.Errorf("unexpected or repeated entry %q", name)
				}
				delete(want, name)
				b = b[binary.LittleEndian.Uint16(b[16:]):]
			}
		}
		if len(want) != 0 || calls < 2 {
			t.Fatalf("read the directory in %d calls, missing entries: %v", calls, want)
		}

		// d_off is the position of the next entry.
		for i, e := range entries[:len(entries)-1] {
			if _, errno := call(syscall.SYS_LSEEK, fd, uintptr(e.off), 0); errno != 0 {
				t.Fatalf("lseek to %#x: %v", e.off, errno)
			}
			b := read()
			if len(b) == 0 {
				t.Fatalf("no entry after %q", e.name)
			}
			name, _, _ := strings.Cut(string(b[19:binary.LittleEndian.Uint16(b[16:])]), "\x00")
			if name != entries[i+1].name {
				t.Fatalf("entry after %q = %q; want %q", e.name, name, entries[i+1].name)
			}
		}
	})
}

func TestCosmoNumericUnsupported(t *testing.T) {
	forEachCall(t, func(t *testing.T, call numericCall) {
		for name, trap := range map[string]uintptr{
			"exit":          syscall.SYS_EXIT,
			"ioctl":         syscall.SYS_IOCTL,
			"epoll_create1": syscall.SYS_EPOLL_CREATE1,
			"setuid":        syscall.SYS_SETUID,
			"setgid":        syscall.SYS_SETGID,
			"setgroups":     syscall.SYS_SETGROUPS,
			"clone":         syscall.SYS_CLONE,
			"unknown":       ^uintptr(0),
		} {
			if r, errno := call(trap, 0, 0, 0); r != ^uintptr(0) || errno != syscall.ENOSYS {
				t.Errorf("%s = %d, %v; want -1, ENOSYS", name, int(r), errno)
			}
		}
	})
}
