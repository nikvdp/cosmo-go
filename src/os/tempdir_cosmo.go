// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package os

import "internal/syscall/unix"

func cosmoTempDir() string {
	if unix.HostIsWindows() {
		for _, name := range [...]string{"TMP", "TEMP", "USERPROFILE", "WINDIR"} {
			if dir := Getenv(name); dir != "" {
				return dir
			}
		}
	}
	return ""
}
