// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

// Cosmopolitan's fork+exec emulation on Windows inherits duplicate pipe
// handles in the forked image, so the parent never observes EOF after exec.
// posix_spawn performs the same fd actions directly and avoids that leak.
func posixSpawnWindows(argv0 *byte, argv, envv []*byte, dir *byte, attr *ProcAttr, sys *SysProcAttr) (pid int, err Errno) {
	if !hostIsWindows() {
		return 0, ENOSYS
	}
	// Cosmopolitan's posix_spawn interface doesn't support these actions.
	if sys.Chroot != "" || sys.Credential != nil || sys.Ptrace || sys.Setctty || sys.Noctty || sys.Foreground {
		return 0, ENOTSUP
	}

	var actions uintptr
	if e := spawnActionInit(&actions); e != 0 {
		return 0, e
	}
	defer spawnActionDestroy(&actions)
	// Duplicate every source first, so ordered dup2 actions can't destroy
	// a source needed by a later action (for example Files={1, 0}).
	sources := make([]int, len(attr.Files))
	for i := range sources {
		sources[i] = -1
	}
	defer func() {
		for _, fd := range sources {
			if fd >= 0 {
				Close(fd)
			}
		}
	}()
	for childfd, parentfd := range attr.Files {
		if parentfd == ^uintptr(0) {
			if e := spawnActionClose(&actions, childfd); e != 0 {
				return 0, e
			}
			continue
		}
		fd, e := Dup(int(parentfd))
		if e != nil {
			if errno, ok := e.(Errno); ok {
				return 0, errno
			}
			return 0, EIO
		}
		sources[childfd] = fd
		CloseOnExec(fd)
		if e := spawnActionDup2(&actions, fd, childfd); e != 0 {
			return 0, e
		}
		if e := spawnActionClose(&actions, fd); e != 0 {
			return 0, e
		}
	}
	if dir != nil {
		if e := spawnActionChdir(&actions, dir); e != 0 {
			return 0, e
		}
	}

	var spawnAttr uintptr
	var attrp unsafe.Pointer
	if sys.Setsid || sys.Setpgid {
		if e := spawnAttrInit(&spawnAttr); e != 0 {
			return 0, e
		}
		defer spawnAttrDestroy(&spawnAttr)
		var flags int16
		if sys.Setsid {
			flags |= 128 // POSIX_SPAWN_SETSID
		}
		if sys.Setpgid {
			flags |= 4 // POSIX_SPAWN_SETPGROUP
			if e := spawnAttrSetpgroup(&spawnAttr, sys.Pgid); e != 0 {
				return 0, e
			}
		}
		if e := spawnAttrSetflags(&spawnAttr, flags); e != 0 {
			return 0, e
		}
		attrp = unsafe.Pointer(&spawnAttr)
	}

	var cpid int32
	r1, _, _ := syscall6(abi.FuncPCABI0(libc_posix_spawn_trampoline),
		uintptr(unsafe.Pointer(&cpid)), uintptr(unsafe.Pointer(argv0)), uintptr(unsafe.Pointer(&actions)),
		uintptr(attrp), uintptr(unsafe.Pointer(&argv[0])), uintptr(unsafe.Pointer(&envv[0])))
	if r1 != 0 {
		return 0, Errno(r1)
	}
	return int(cpid), 0
}

func spawnActionInit(actions *uintptr) Errno {
	r1, _, _ := syscall(abi.FuncPCABI0(libc_posix_spawn_file_actions_init_trampoline), uintptr(unsafe.Pointer(actions)), 0, 0)
	return Errno(r1)
}
func spawnActionDestroy(actions *uintptr) {
	syscall(abi.FuncPCABI0(libc_posix_spawn_file_actions_destroy_trampoline), uintptr(unsafe.Pointer(actions)), 0, 0)
}
func spawnActionDup2(actions *uintptr, fd, newfd int) Errno {
	r1, _, _ := syscall(abi.FuncPCABI0(libc_posix_spawn_file_actions_adddup2_trampoline), uintptr(unsafe.Pointer(actions)), uintptr(fd), uintptr(newfd))
	return Errno(r1)
}
func spawnActionClose(actions *uintptr, fd int) Errno {
	r1, _, _ := syscall(abi.FuncPCABI0(libc_posix_spawn_file_actions_addclose_trampoline), uintptr(unsafe.Pointer(actions)), uintptr(fd), 0)
	return Errno(r1)
}
func spawnActionChdir(actions *uintptr, dir *byte) Errno {
	r1, _, _ := syscall(abi.FuncPCABI0(libc_posix_spawn_file_actions_addchdir_np_trampoline), uintptr(unsafe.Pointer(actions)), uintptr(unsafe.Pointer(dir)), 0)
	return Errno(r1)
}
func spawnAttrInit(attr *uintptr) Errno {
	r1, _, _ := syscall(abi.FuncPCABI0(libc_posix_spawnattr_init_trampoline), uintptr(unsafe.Pointer(attr)), 0, 0)
	return Errno(r1)
}
func spawnAttrDestroy(attr *uintptr) {
	syscall(abi.FuncPCABI0(libc_posix_spawnattr_destroy_trampoline), uintptr(unsafe.Pointer(attr)), 0, 0)
}
func spawnAttrSetflags(attr *uintptr, flags int16) Errno {
	r1, _, _ := syscall(abi.FuncPCABI0(libc_posix_spawnattr_setflags_trampoline), uintptr(unsafe.Pointer(attr)), uintptr(flags), 0)
	return Errno(r1)
}
func spawnAttrSetpgroup(attr *uintptr, pgrp int) Errno {
	r1, _, _ := syscall(abi.FuncPCABI0(libc_posix_spawnattr_setpgroup_trampoline), uintptr(unsafe.Pointer(attr)), uintptr(pgrp), 0)
	return Errno(r1)
}

//go:cgo_import_static posix_spawn
func libc_posix_spawn_trampoline()

//go:cgo_import_static posix_spawn_file_actions_init
func libc_posix_spawn_file_actions_init_trampoline()

//go:cgo_import_static posix_spawn_file_actions_destroy
func libc_posix_spawn_file_actions_destroy_trampoline()

//go:cgo_import_static posix_spawn_file_actions_adddup2
func libc_posix_spawn_file_actions_adddup2_trampoline()

//go:cgo_import_static posix_spawn_file_actions_addclose
func libc_posix_spawn_file_actions_addclose_trampoline()

//go:cgo_import_static posix_spawn_file_actions_addchdir_np
func libc_posix_spawn_file_actions_addchdir_np_trampoline()

//go:cgo_import_static posix_spawnattr_init
func libc_posix_spawnattr_init_trampoline()

//go:cgo_import_static posix_spawnattr_destroy
func libc_posix_spawnattr_destroy_trampoline()

//go:cgo_import_static posix_spawnattr_setflags
func libc_posix_spawnattr_setflags_trampoline()

//go:cgo_import_static posix_spawnattr_setpgroup
func libc_posix_spawnattr_setpgroup_trampoline()
