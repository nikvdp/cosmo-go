// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix && !cosmo

package syscall

func forkExec(argv0 string, argv []string, attr *ProcAttr) (int, error) {
	return forkExecCommon(argv0, argv, attr, nil)
}
