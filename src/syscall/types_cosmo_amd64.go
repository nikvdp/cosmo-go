// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package syscall

func (r *PtraceRegs) cosmoPC() uint64      { return r.Rip }
func (r *PtraceRegs) cosmoSetPC(pc uint64) { r.Rip = pc }

// Linux/amd64's historical headers omit SO_REUSEPORT.
const SO_REUSEPORT = 15

//go:nosplit
func statArchFromLibc(dst *Stat_t, src *libcStat) {
	dst.Nlink = src.Nlink
	dst.X__pad0 = int32(src.Flags)
	dst.Blksize = src.Blksize
}
