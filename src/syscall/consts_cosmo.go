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

func clockToHost(clock int) int {
	switch clock {
	case 0: // Linux CLOCK_REALTIME
		return int(hostClockRealtime)
	case 1: // Linux CLOCK_MONOTONIC
		return int(hostClockMonotonic)
	default:
		return clock
	}
}

func dirfdToHost(fd int) int {
	if fd == atFDCWD {
		return int(hostATFDCWD)
	}
	return fd
}
func atFlagsToHost(flags int) int {
	out := flags & ^(atSymlinkNofollow | atRemovedir | atEaccess | atEmptyPath)
	if flags&atSymlinkNofollow != 0 {
		out |= int(hostATSymlinkNofollow)
	}
	if flags&atRemovedir != 0 {
		out |= int(hostATRemovedir)
	}
	if flags&atEaccess != 0 {
		out |= int(hostATEaccess)
	}
	if flags&atEmptyPath != 0 {
		out |= int(hostATEmptyPath)
	}
	return out
}
func mmapFlagsToHost(flags int) int {
	if flags&MAP_ANON == 0 {
		return flags
	}
	return flags&^MAP_ANON | int(hostMapAnonymous)
}
func waitFlagsToHost(flags int) int {
	if flags&WCONTINUED == 0 {
		return flags
	}
	return flags&^WCONTINUED | int(hostWContinued)
}
func openFlagsToHost(flags int) int {
	if flags&O_DIRECTORY != 0 {
		flags = flags&^O_DIRECTORY | hostODirectory
	}
	if flags&O_NOFOLLOW != 0 {
		flags = flags&^O_NOFOLLOW | hostONofollow
	}
	return flags
}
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
