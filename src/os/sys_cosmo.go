// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import "internal/syscall/unix"

func hostname() (string, error) {
	var buf [256]byte
	if err := unix.GetHostname(buf[:]); err != nil {
		return "", NewSyscallError("gethostname", err)
	}
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i]), nil
		}
	}
	return string(buf[:]), nil
}
