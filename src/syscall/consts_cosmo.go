// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import _ "unsafe"

// Cosmopolitan initializes these public C variables to host-native values.
// Go keeps fixed Linux/Cosmopolitan values at its API and translates here.

//go:cgo_import_static AT_FDCWD
//go:linkname hostATFDCWD AT_FDCWD
var hostATFDCWD int64

//go:cgo_import_static AT_SYMLINK_NOFOLLOW
//go:linkname hostATSymlinkNofollow AT_SYMLINK_NOFOLLOW
var hostATSymlinkNofollow int64

//go:cgo_import_static AT_REMOVEDIR
//go:linkname hostATRemovedir AT_REMOVEDIR
var hostATRemovedir int64

//go:cgo_import_static AT_EACCESS
//go:linkname hostATEaccess AT_EACCESS
var hostATEaccess int64

//go:cgo_import_static _AT_EMPTY_PATH
//go:linkname hostATEmptyPath _AT_EMPTY_PATH
var hostATEmptyPath int64

//go:cgo_import_static MAP_ANONYMOUS
//go:linkname hostMapAnonymous MAP_ANONYMOUS
var hostMapAnonymous int64

//go:cgo_import_static F_GETLK
//go:linkname hostFGetlk F_GETLK
var hostFGetlk int64

//go:cgo_import_static F_SETLK
//go:linkname hostFSetlk F_SETLK
var hostFSetlk int64

//go:cgo_import_static F_SETLKW
//go:linkname hostFSetlkw F_SETLKW
var hostFSetlkw int64

//go:cgo_import_static F_RDLCK
//go:linkname hostFRdlck F_RDLCK
var hostFRdlck int64

//go:cgo_import_static F_WRLCK
//go:linkname hostFWrlck F_WRLCK
var hostFWrlck int64

//go:cgo_import_static WCONTINUED
//go:linkname hostWContinued WCONTINUED
var hostWContinued int64

//go:cgo_import_static TIOCNOTTY
//go:linkname hostTIOCNotty TIOCNOTTY
var hostTIOCNotty uint64

//go:cgo_import_static TIOCSCTTY
//go:linkname hostTIOCSctty TIOCSCTTY
var hostTIOCSctty uint64

//go:cgo_import_static TIOCSPGRP
//go:linkname hostTIOCSpgrp TIOCSPGRP
var hostTIOCSpgrp uint64

//go:cgo_import_static TIOCGWINSZ
//go:linkname hostTIOCGWinsz TIOCGWINSZ
var hostTIOCGWinsz uint64

//go:cgo_import_static CLOCK_REALTIME
//go:linkname hostClockRealtime CLOCK_REALTIME
var hostClockRealtime int32

//go:cgo_import_static CLOCK_MONOTONIC
//go:linkname hostClockMonotonic CLOCK_MONOTONIC
var hostClockMonotonic int32

//go:cgo_import_static CLOCK_PROCESS_CPUTIME_ID
//go:linkname hostClockProcessCputimeID CLOCK_PROCESS_CPUTIME_ID
var hostClockProcessCputimeID int32

//go:cgo_import_static CLOCK_THREAD_CPUTIME_ID
//go:linkname hostClockThreadCputimeID CLOCK_THREAD_CPUTIME_ID
var hostClockThreadCputimeID int32

//go:cgo_import_static CLOCK_BOOTTIME
//go:linkname hostClockBoottime CLOCK_BOOTTIME
var hostClockBoottime int32

//go:cgo_import_static MS_ASYNC
//go:linkname hostMsAsync MS_ASYNC
var hostMsAsync int32

//go:cgo_import_static MS_INVALIDATE
//go:linkname hostMsInvalidate MS_INVALIDATE
var hostMsInvalidate int32

//go:cgo_import_static MS_SYNC
//go:linkname hostMsSync MS_SYNC
var hostMsSync int32

// The translators run inside raw system calls, so they must be nosplit.

//go:nosplit
func clockToHost(clock int) int {
	switch clock {
	case 0: // Linux CLOCK_REALTIME
		return int(hostClockRealtime)
	case 1: // Linux CLOCK_MONOTONIC
		return int(hostClockMonotonic)
	case 2: // Linux CLOCK_PROCESS_CPUTIME_ID
		return int(hostClockProcessCputimeID)
	case 3: // Linux CLOCK_THREAD_CPUTIME_ID
		return int(hostClockThreadCputimeID)
	case 7: // Linux CLOCK_BOOTTIME
		return int(hostClockBoottime)
	default:
		return clock
	}
}

//go:nosplit
func msyncFlagsToHost(flags int) int {
	out := flags &^ (MS_ASYNC | MS_INVALIDATE | MS_SYNC)
	if flags&MS_ASYNC != 0 {
		out |= int(hostMsAsync)
	}
	if flags&MS_INVALIDATE != 0 {
		out |= int(hostMsInvalidate)
	}
	if flags&MS_SYNC != 0 {
		out |= int(hostMsSync)
	}
	return out
}

//go:nosplit
func dirfdToHost(fd int) int {
	if fd == atFDCWD {
		return int(hostATFDCWD)
	}
	return fd
}

//go:nosplit
func atFlagsToHost(flags int) int {
	out := flags &^ (atSymlinkNofollow | atEmptyPath)
	if flags&atSymlinkNofollow != 0 {
		out |= int(hostATSymlinkNofollow)
	}
	if flags&atEmptyPath != 0 {
		out |= int(hostATEmptyPath)
	}
	return out
}

// Linux uses 0x200 for both AT_EACCESS and AT_REMOVEDIR. On BSDs they
// are distinct, so translate that bit only for the operation that owns it.
//
//go:nosplit
func accessFlagsToHost(flags int) int {
	out := atFlagsToHost(flags &^ atEaccess)
	if flags&atEaccess != 0 {
		out |= int(hostATEaccess)
	}
	return out
}

//go:nosplit
func unlinkFlagsToHost(flags int) (int, Errno) {
	switch flags {
	case 0:
		return 0, 0
	case atRemovedir:
		return int(hostATRemovedir), 0
	}
	return 0, EINVAL
}

//go:nosplit
func mmapFlagsToHost(flags int) int {
	if flags&MAP_ANON == 0 {
		return flags
	}
	return flags&^MAP_ANON | int(hostMapAnonymous)
}

//go:nosplit
func waitFlagsToHost(flags int) int {
	if flags&WCONTINUED == 0 {
		return flags
	}
	return flags&^WCONTINUED | int(hostWContinued)
}

//go:nosplit
func openFlagsToHost(flags int) int {
	if flags&O_DIRECTORY != 0 {
		flags = flags&^O_DIRECTORY | hostODirectory
	}
	if flags&O_NOFOLLOW != 0 {
		flags = flags&^O_NOFOLLOW | hostONofollow
	}
	return flags
}

//go:nosplit
func fcntlCmdToHost(cmd int) int {
	switch cmd {
	case F_GETLK:
		return int(hostFGetlk)
	case F_SETLK:
		return int(hostFSetlk)
	case F_SETLKW:
		return int(hostFSetlkw)
	}
	return cmd
}

//go:nosplit
func flockToHost(lk *Flock_t) Flock_t {
	h := *lk
	switch h.Type {
	case F_RDLCK:
		h.Type = int16(hostFRdlck)
	case F_WRLCK:
		h.Type = int16(hostFWrlck)
	}
	return h
}

//go:nosplit
func flockFromHost(lk *Flock_t) {
	switch int64(lk.Type) {
	case hostFRdlck:
		lk.Type = F_RDLCK
	case hostFWrlck:
		lk.Type = F_WRLCK
	}
}
func ttyReqToHost(req uintptr) uintptr {
	switch req {
	case TIOCNOTTY:
		return uintptr(hostTIOCNotty)
	case TIOCSCTTY:
		return uintptr(hostTIOCSctty)
	case TIOCSPGRP:
		return uintptr(hostTIOCSpgrp)
	case TIOCGWINSZ:
		return uintptr(hostTIOCGWinsz)
	}
	return req
}
