// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	_ "unsafe" // for go:linkname
)

// The public numeric syscall API uses Linux syscall numbers, but Cosmopolitan's
// libc is the portability boundary. Never pass trap to libc's syscall function:
// on non-Linux hosts that would either invoke the wrong kernel ABI or fail.

type cosmoSyscallOp uint8

const (
	cosmoSyscallUnsupported cosmoSyscallOp = iota
	cosmoSyscallRead
	cosmoSyscallWrite
	cosmoSyscallClose
	cosmoSyscallPread
	cosmoSyscallPwrite
	cosmoSyscallLseek
	cosmoSyscallMprotect
	cosmoSyscallMunmap
	cosmoSyscallMsync
	cosmoSyscallMadvise
	cosmoSyscallMlock
	cosmoSyscallMunlock
	cosmoSyscallDup
	cosmoSyscallDup2
	cosmoSyscallFlock
	cosmoSyscallFsync
	cosmoSyscallFtruncate
	cosmoSyscallFallocate
	cosmoSyscallChdir
	cosmoSyscallFchdir
	cosmoSyscallChmod
	cosmoSyscallFchmod
	cosmoSyscallFchown
	cosmoSyscallKill
	cosmoSyscallGetpid
	cosmoSyscallGetppid
	cosmoSyscallGetuid
	cosmoSyscallGeteuid
	cosmoSyscallGetgid
	cosmoSyscallGetegid
	cosmoSyscallGetpgid
	cosmoSyscallGetpgrp
	cosmoSyscallSetpgid
	cosmoSyscallSetsid
	cosmoSyscallGetpriority
	cosmoSyscallSetpriority
	cosmoSyscallUmask
	cosmoSyscallPipe2
	cosmoSyscallGetgroups
	cosmoSyscallChroot
	cosmoSyscallTruncate
	cosmoSyscallSendfile
	cosmoSyscallExit
	cosmoSyscallOpen
	cosmoSyscallOpenat
	cosmoSyscallStat
	cosmoSyscallFstat
	cosmoSyscallLstat
	cosmoSyscallFstatat
	cosmoSyscallMmap
	cosmoSyscallFcntl
	cosmoSyscallWait4
	cosmoSyscallUname
	cosmoSyscallGettimeofday
	cosmoSyscallGetrlimit
	cosmoSyscallSetrlimit
	cosmoSyscallGetrusage
	cosmoSyscallSocket
	cosmoSyscallSocketpair
	cosmoSyscallBind
	cosmoSyscallListen
	cosmoSyscallAccept
	cosmoSyscallAccept4
	cosmoSyscallConnect
	cosmoSyscallGetsockname
	cosmoSyscallGetpeername
	cosmoSyscallSendto
	cosmoSyscallRecvfrom
	cosmoSyscallSetsockopt
	cosmoSyscallGetsockopt
	cosmoSyscallShutdown
	cosmoSyscallSendmsg
	cosmoSyscallRecvmsg
	cosmoSyscallReadv
	cosmoSyscallWritev
	cosmoSyscallPoll
	cosmoSyscallClockGettime
	cosmoSyscallClockGetres
	cosmoSyscallDup3
	cosmoSyscallFaccessat
	cosmoSyscallFchmodat
	cosmoSyscallFchownat
	cosmoSyscallMkdirat
	cosmoSyscallUnlink
	cosmoSyscallUnlinkat
	cosmoSyscallRenameat
	cosmoSyscallLinkat
	cosmoSyscallSymlinkat
	cosmoSyscallReadlinkat
	cosmoSyscallUtimensat
	cosmoSyscallNanosleep
	cosmoSyscallGetcwd
	cosmoSyscallFdatasync
	cosmoSyscallGetresuid
	cosmoSyscallGetresgid
	cosmoSyscallGetsid
	cosmoSyscallStatfs
	cosmoSyscallFstatfs
	cosmoSyscallSync
	cosmoSyscallGettid
	cosmoSyscallMknodat
	cosmoSyscallGetdents64
	cosmoSyscallSysinfo
)

//go:linkname runtime_entersyscall runtime.entersyscall
func runtime_entersyscall()

//go:linkname runtime_exitsyscall runtime.exitsyscall
func runtime_exitsyscall()

// The entry points have the same shape and directives as syscall_linux.go.
// There is one dispatch graph, and it never enters the scheduler: Syscall and
// Syscall6 bracket it with entersyscall and exitsyscall themselves.

//go:uintptrkeepalive
//go:nosplit
//go:norace
//go:linkname RawSyscall
func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return RawSyscall6(trap, a1, a2, a3, 0, 0, 0)
}

//go:uintptrkeepalive
//go:nosplit
//go:linkname Syscall
func Syscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	runtime_entersyscall()
	r1, r2, err = RawSyscall6(trap, a1, a2, a3, 0, 0, 0)
	runtime_exitsyscall()
	return
}

//go:uintptrkeepalive
//go:nosplit
//go:linkname Syscall6
func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	runtime_entersyscall()
	r1, r2, err = RawSyscall6(trap, a1, a2, a3, a4, a5, a6)
	runtime_exitsyscall()
	return
}

//go:uintptrkeepalive
//go:nosplit
//go:norace
//go:linkname RawSyscall6
func RawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	// Both supported Linux ABIs number the twelve xattr operations consecutively.
	if trap >= SYS_SETXATTR && trap <= SYS_FREMOVEXATTR {
		return cosmoCallXattr(trap, a1, a2, a3, a4, a5)
	}
	switch cosmoSyscallNumber(trap) {
	case cosmoSyscallRead:
		return rawSyscall(abi.FuncPCABI0(libc_read_trampoline), a1, a2, a3)
	case cosmoSyscallWrite:
		return rawSyscall(abi.FuncPCABI0(libc_write_trampoline), a1, a2, a3)
	case cosmoSyscallClose:
		return rawSyscall(abi.FuncPCABI0(libc_close_trampoline), a1, 0, 0)
	case cosmoSyscallPread:
		return rawSyscall6(abi.FuncPCABI0(libc_pread_trampoline), a1, a2, a3, a4, 0, 0)
	case cosmoSyscallPwrite:
		return rawSyscall6(abi.FuncPCABI0(libc_pwrite_trampoline), a1, a2, a3, a4, 0, 0)
	case cosmoSyscallLseek:
		return rawSyscall6X(abi.FuncPCABI0(libc_lseek_trampoline), a1, a2, a3, 0, 0, 0)
	case cosmoSyscallMprotect:
		return cosmoCallMprotect(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallMunmap:
		return cosmoCallMunmap(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallMsync:
		return cosmoCallMsync(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallMadvise:
		return cosmoCallMadvise(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallMlock:
		return cosmoCallMlock(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallMunlock:
		return cosmoCallMunlock(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallDup:
		return rawSyscall(abi.FuncPCABI0(libc_dup_trampoline), a1, 0, 0)
	case cosmoSyscallDup2:
		return rawSyscall(abi.FuncPCABI0(libc_dup2_trampoline), a1, a2, 0)
	case cosmoSyscallFlock:
		return cosmoCallFlock(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallFsync:
		return rawSyscall(abi.FuncPCABI0(libc_fsync_trampoline), a1, 0, 0)
	case cosmoSyscallFtruncate:
		return cosmoCallFtruncate(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallFallocate:
		if !socketHostIsLinux() {
			return ^uintptr(0), 0, ENOTSUP
		}
		return rawSyscall6(abi.FuncPCABI0(libc_sys_fallocate_trampoline), a1, a2, a3, a4, 0, 0)
	case cosmoSyscallChdir:
		return rawSyscall(abi.FuncPCABI0(libc_chdir_trampoline), a1, 0, 0)
	case cosmoSyscallFchdir:
		return rawSyscall(abi.FuncPCABI0(libc_fchdir_trampoline), a1, 0, 0)
	case cosmoSyscallChmod:
		return rawSyscall(abi.FuncPCABI0(libc_chmod_trampoline), a1, a2, 0)
	case cosmoSyscallFchmod:
		return rawSyscall(abi.FuncPCABI0(libc_fchmod_trampoline), a1, a2, 0)
	case cosmoSyscallFchown:
		if hostIsWindows() {
			return cosmoCheckOwner(a1, 0, a2, a3, 0, true)
		}
		return rawSyscall(abi.FuncPCABI0(libc_fchown_trampoline), a1, a2, a3)
	case cosmoSyscallKill:
		return rawSyscall(abi.FuncPCABI0(libc_kill_trampoline), a1, a2, 0)
	case cosmoSyscallGetpid:
		return rawSyscall(abi.FuncPCABI0(libc_getpid_trampoline), 0, 0, 0)
	case cosmoSyscallGetppid:
		return rawSyscall(abi.FuncPCABI0(libc_getppid_trampoline), 0, 0, 0)
	case cosmoSyscallGetuid:
		return rawSyscall(abi.FuncPCABI0(libc_getuid_trampoline), 0, 0, 0)
	case cosmoSyscallGeteuid:
		return rawSyscall(abi.FuncPCABI0(libc_geteuid_trampoline), 0, 0, 0)
	case cosmoSyscallGetgid:
		return rawSyscall(abi.FuncPCABI0(libc_getgid_trampoline), 0, 0, 0)
	case cosmoSyscallGetegid:
		return rawSyscall(abi.FuncPCABI0(libc_getegid_trampoline), 0, 0, 0)
	case cosmoSyscallGetpgid:
		return rawSyscall(abi.FuncPCABI0(libc_getpgid_trampoline), a1, 0, 0)
	case cosmoSyscallGetpgrp:
		return rawSyscall(abi.FuncPCABI0(libc_getpgrp_trampoline), 0, 0, 0)
	case cosmoSyscallSetpgid:
		return rawSyscall(abi.FuncPCABI0(libc_setpgid_trampoline), a1, a2, 0)
	case cosmoSyscallSetsid:
		return rawSyscall(abi.FuncPCABI0(libc_setsid_trampoline), 0, 0, 0)
	case cosmoSyscallGetpriority:
		return cosmoCallGetpriority(a1, a2)
	case cosmoSyscallSetpriority:
		return rawSyscall(abi.FuncPCABI0(libc_setpriority_trampoline), a1, a2, a3)
	case cosmoSyscallUmask:
		return rawSyscall(abi.FuncPCABI0(libc_umask_trampoline), a1, 0, 0)
	case cosmoSyscallPipe2:
		return cosmoCallPipe2(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallGetgroups:
		return rawSyscall(abi.FuncPCABI0(libc_getgroups_trampoline), a1, a2, 0)
	case cosmoSyscallChroot:
		return rawSyscall(abi.FuncPCABI0(libc_chroot_trampoline), a1, 0, 0)
	case cosmoSyscallTruncate:
		return cosmoCallTruncate(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallSendfile:
		return rawSyscall6(abi.FuncPCABI0(libc_sendfile_trampoline), a1, a2, a3, a4, 0, 0)
	case cosmoSyscallExit:
		return rawSyscall(abi.FuncPCABI0(libc__exit_trampoline), a1, 0, 0)
	case cosmoSyscallOpen:
		return cosmoCallOpenat(^uintptr(99), a1, a2, a3, 0, 0)
	case cosmoSyscallOpenat:
		return cosmoCallOpenat(a1, a2, a3, a4, 0, 0)
	case cosmoSyscallStat:
		return cosmoCallStat(a1, a2, 0, 0, 0, 0)
	case cosmoSyscallFstat:
		return cosmoCallFstat(a1, a2, 0, 0, 0, 0)
	case cosmoSyscallLstat:
		return cosmoCallLstat(a1, a2, 0, 0, 0, 0)
	case cosmoSyscallFstatat:
		return cosmoCallFstatat(a1, a2, a3, a4, 0, 0)
	case cosmoSyscallMmap:
		return cosmoCallMmap(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallFcntl:
		if a2 >= cosmoOFDGetlk && a2 <= cosmoOFDSetlkw {
			return cosmoCallOFD(a1, a2, a3)
		}
		return cosmoCallFcntl(a1, a2, a3, 0, 0, 0)
	case cosmoSyscallWait4:
		return cosmoCallWait4(a1, a2, a3, a4, 0, 0)
	case cosmoSyscallUname:
		return cosmoCallUname(a1, 0, 0, 0, 0, 0)
	case cosmoSyscallGettimeofday:
		return cosmoCallGettimeofday(a1, a2, 0, 0, 0, 0)
	case cosmoSyscallGetrlimit:
		return cosmoCallGetrlimit(a1, a2, 0, 0, 0, 0)
	case cosmoSyscallSetrlimit:
		return cosmoCallSetrlimit(a1, a2, 0, 0, 0, 0)
	case cosmoSyscallGetrusage:
		return cosmoCallGetrusage(a1, a2, 0, 0, 0, 0)
	case cosmoSyscallNanosleep:
		return cosmoCallNanosleep(a1, a2, 0, 0, 0, 0)
	case cosmoSyscallSocket:
		return cosmoCallSocket(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallSocketpair:
		return cosmoCallSocketpair(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallBind:
		return cosmoCallBind(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallListen:
		return cosmoCallListen(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallAccept:
		return cosmoCallAccept4(a1, a2, a3, 0, 0, 0)
	case cosmoSyscallAccept4:
		return cosmoCallAccept4(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallConnect:
		return cosmoCallConnect(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallGetsockname:
		return cosmoCallGetsockname(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallGetpeername:
		return cosmoCallGetpeername(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallSendto:
		return cosmoCallSendto(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallRecvfrom:
		// Keep the portable receive buffer out of the Linux wrapper's
		// call chain. ABI0 callers need that frame's stack space.
		if !socketHostIsLinux() {
			return cosmoPortableRecvfrom(a1, a2, a3, a4, a5, a6)
		}
		return cosmoLinuxRecvfrom(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallSetsockopt:
		return cosmoCallSetsockopt(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallGetsockopt:
		return cosmoCallGetsockopt(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallShutdown:
		return cosmoCallShutdown(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallSendmsg:
		// These two are called without a wrapper to save stack.
		if !socketHostIsLinux() {
			return cosmoPortableSendmsg(a1, a2, a3)
		}
		return rawSyscall6X(abi.FuncPCABI0(libc_sendmsg_trampoline), a1, a2, a3, 0, 0, 0)
	case cosmoSyscallRecvmsg:
		if !socketHostIsLinux() {
			return cosmoPortableRecvmsg(a1, a2, a3)
		}
		return rawSyscall6X(abi.FuncPCABI0(libc_recvmsg_trampoline), a1, a2, a3, 0, 0, 0)
	case cosmoSyscallReadv:
		return cosmoCallReadv(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallWritev:
		return cosmoCallWritev(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallPoll:
		return cosmoCallPoll(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallClockGettime:
		return cosmoCallClockGettime(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallClockGetres:
		return cosmoCallClockGetres(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallDup3:
		return cosmoCallDup3(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallFaccessat:
		return cosmoCallFaccessat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallFchmodat:
		return cosmoCallFchmodat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallFchownat:
		return cosmoCallFchownat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallMkdirat:
		return cosmoCallMkdirat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallUnlink:
		return rawSyscall(abi.FuncPCABI0(libc_unlinkat_trampoline), uintptr(hostATFDCWD), a1, 0)
	case cosmoSyscallUnlinkat:
		return cosmoCallUnlinkat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallRenameat:
		return cosmoCallRenameat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallLinkat:
		return cosmoCallLinkat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallSymlinkat:
		return cosmoCallSymlinkat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallReadlinkat:
		return cosmoCallReadlinkat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallUtimensat:
		return cosmoCallUtimensat(a1, a2, a3, a4, a5, a6)
	case cosmoSyscallGetcwd:
		return rawSyscall(abi.FuncPCABI0(libc___getcwd_trampoline), a1, a2, 0)
	case cosmoSyscallFdatasync:
		return rawSyscall(abi.FuncPCABI0(libc_fdatasync_trampoline), a1, 0, 0)
	case cosmoSyscallGetresuid:
		return rawSyscall(abi.FuncPCABI0(libc_getresuid_trampoline), a1, a2, a3)
	case cosmoSyscallGetresgid:
		return rawSyscall(abi.FuncPCABI0(libc_getresgid_trampoline), a1, a2, a3)
	case cosmoSyscallGetsid:
		return rawSyscall(abi.FuncPCABI0(libc_getsid_trampoline), a1, 0, 0)
	case cosmoSyscallStatfs:
		return cosmoCallStatfs(a1, a2)
	case cosmoSyscallFstatfs:
		return cosmoCallFstatfs(a1, a2)
	case cosmoSyscallSync:
		// sync returns void, so whatever is left in the result register is
		// neither a value nor an error.
		rawSyscall(abi.FuncPCABI0(libc_sync_trampoline), 0, 0, 0)
		return 0, 0, 0
	case cosmoSyscallGettid:
		return rawSyscall(abi.FuncPCABI0(libc_gettid_trampoline), 0, 0, 0)
	case cosmoSyscallGetdents64:
		return cosmoCallGetdents64(a1, a2, a3, 0, 0, 0)
	case cosmoSyscallSysinfo:
		return cosmoCallSysinfo(a1)
	case cosmoSyscallMknodat:
		return cosmoCallMknodat(a1, a2, a3, a4, 0, 0)
	default:
		return ^uintptr(0), 0, ENOSYS
	}
}
