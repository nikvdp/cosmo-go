// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

// Cosmopolitan uses Linux errno numbering. Its additional EFTYPE value is 79,
// which Linux calls ELIBACC. Keep the Cosmo spelling for libc-facing code.
const EFTYPE = Errno(79)

// Linux's TCSETSF is an ioctl request assembled from the same termios ABI.
const TCSETSF = 0x5404
