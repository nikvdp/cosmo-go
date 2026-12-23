// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

// Values from Cosmopolitan Libc's headers, which use Linux numbering
// on every host.
const (
	_EPERM     = 1
	_EINTR     = 4
	_EAGAIN    = 11
	_ENOMEM    = 12
	_ETIMEDOUT = 110

	_F_GETFL = 3
	_F_SETFL = 4

	_O_WRONLY   = 0x1
	_O_CREAT    = 0x40
	_O_TRUNC    = 0x200
	_O_NONBLOCK = 0x800
	_O_CLOEXEC  = 0x80000

	__SC_NPROCESSORS_ONLN = 84
)
