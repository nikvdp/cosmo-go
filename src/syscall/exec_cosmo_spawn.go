// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

func forkExec(argv0 string, argv []string, attr *ProcAttr) (int, error) {
	return forkExecCommon(argv0, argv, attr, forkExecCosmoWindows)
}

func forkExecCosmoWindows(argv0 *byte, argv, envv []*byte, chroot, dir *byte, attr *ProcAttr, sys *SysProcAttr) (int, Errno, bool) {
	if !hostIsWindows() {
		return 0, 0, false
	}
	if chroot != nil {
		return 0, ENOTSUP, true
	}
	pid, err := posixSpawnWindows(argv0, argv, envv, dir, attr, sys)
	return pid, err, true
}
