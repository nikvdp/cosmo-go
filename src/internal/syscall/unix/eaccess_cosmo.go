// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import "syscall"

func faccessat(dirfd int, path string, mode uint32, flags int) error {
	return syscall.CosmoFaccessat(dirfd, path, mode, flags)
}
