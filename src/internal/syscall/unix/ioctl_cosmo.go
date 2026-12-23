// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import (
	"syscall"
	"unsafe"
)

func Ioctl(fd int, cmd int, args unsafe.Pointer) error {
	return syscall.Ioctl(fd, cmd, uintptr(args))
}
