// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package syscall

func (r *PtraceRegs) cosmoPC() uint64      { return r.Pc }
func (r *PtraceRegs) cosmoSetPC(pc uint64) { r.Pc = pc }

//go:nosplit
func statArchFromLibc(dst *Stat_t, src *libcStat) {
	dst.Nlink = uint32(src.Nlink)
	dst.Blksize = int32(src.Blksize)
}
