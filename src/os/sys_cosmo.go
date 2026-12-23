// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import _ "unsafe" // for linkname

func hostname() (name string, err error) {
	name, err = gethostname()
	if err != nil {
		return "", NewSyscallError("gethostname", err)
	}
	return name, nil
}

// Implemented in package syscall.
//
//go:linkname gethostname syscall.gethostname
func gethostname() (name string, err error)
