// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package cpu

func osInit() {
	// The runtime sets HWCap from the auxiliary vector, which has the
	// Linux bits on every arm64 host that Cosmopolitan supports.
	hwcapInit("cosmo")
}
