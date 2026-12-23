// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package syscall

import _ "unsafe" // for go:linkname

// prlimit changes a resource limit. Cosmopolitan exposes portable resource
// limit operations for the current process only.
//
// golang.org/x/sys linknames prlimit.
// Do not remove or change the type signature.
//
//go:linkname prlimit
func prlimit(pid int, resource int, newlimit *Rlimit, old *Rlimit) error {
	if pid != 0 && pid != Getpid() {
		return ENOTSUP
	}

	var previous Rlimit
	if old != nil {
		if err := Getrlimit(resource, &previous); err != nil {
			return err
		}
	}
	if newlimit != nil {
		if err := setrlimit(resource, newlimit); err != nil {
			return err
		}
		if resource == RLIMIT_NOFILE {
			origRlimitNofile.Store(nil)
		}
	}
	if old != nil {
		*old = previous
	}
	return nil
}
