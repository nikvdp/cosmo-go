// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

import "unsafe"

type sigcontext struct {
	r8       uint64
	r9       uint64
	r10      uint64
	r11      uint64
	r12      uint64
	r13      uint64
	r14      uint64
	r15      uint64
	rdi      uint64
	rsi      uint64
	rbp      uint64
	rbx      uint64
	rdx      uint64
	rax      uint64
	rcx      uint64
	rsp      uint64
	rip      uint64
	eflags   uint64
	cs       uint16
	gs       uint16
	fs       uint16
	__pad0   uint16
	err      uint64
	trapno   uint64
	oldmask  uint64
	cr2      uint64
	fpregs   uintptr
	__pad1   [8]uint64
}

type ucontext struct {
	uc_flags    uint64
	uc_link     *ucontext
	uc_stack    stackt
	uc_mcontext sigcontext
	uc_sigmask  sigset
	// The rest of the C struct is not used.
}

type sigctxt struct {
	info *siginfo
	ctxt unsafe.Pointer
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *sigcontext { return &(*ucontext)(c.ctxt).uc_mcontext }

func (c *sigctxt) rax() uint64 { return c.regs().rax }
func (c *sigctxt) rbx() uint64 { return c.regs().rbx }
func (c *sigctxt) rcx() uint64 { return c.regs().rcx }
func (c *sigctxt) rdx() uint64 { return c.regs().rdx }
func (c *sigctxt) rdi() uint64 { return c.regs().rdi }
func (c *sigctxt) rsi() uint64 { return c.regs().rsi }
func (c *sigctxt) rbp() uint64 { return c.regs().rbp }
func (c *sigctxt) rsp() uint64 { return c.regs().rsp }
func (c *sigctxt) r8() uint64  { return c.regs().r8 }
func (c *sigctxt) r9() uint64  { return c.regs().r9 }
func (c *sigctxt) r10() uint64 { return c.regs().r10 }
func (c *sigctxt) r11() uint64 { return c.regs().r11 }
func (c *sigctxt) r12() uint64 { return c.regs().r12 }
func (c *sigctxt) r13() uint64 { return c.regs().r13 }
func (c *sigctxt) r14() uint64 { return c.regs().r14 }
func (c *sigctxt) r15() uint64 { return c.regs().r15 }

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) rip() uint64 { return c.regs().rip }

func (c *sigctxt) rflags() uint64  { return c.regs().eflags }
func (c *sigctxt) cs() uint64      { return uint64(c.regs().cs) }
func (c *sigctxt) fs() uint64      { return uint64(c.regs().fs) }
func (c *sigctxt) gs() uint64      { return uint64(c.regs().gs) }
func (c *sigctxt) sigcode() uint64 { return uint64(c.info.si_code) }
func (c *sigctxt) sigaddr() uint64 { return c.info.si_addr }

func (c *sigctxt) set_rip(x uint64)     { c.regs().rip = x }
func (c *sigctxt) set_rsp(x uint64)     { c.regs().rsp = x }
func (c *sigctxt) set_sigcode(x uint64) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint64) { c.info.si_addr = x }

// fixsigcode corrects the si_code values that macOS gets wrong.
// See the comments in signal_darwin_amd64.go.
//
//go:nosplit
func (c *sigctxt) fixsigcode(sig uint32) {
	if libc_hostos&_HOSTXNU == 0 {
		return
	}
	switch sig {
	case _SIGTRAP:
		// All SIGTRAPs look breakpoint-induced.
		// The pc is just after the INT 3 instruction, if there was one.
		pc := uintptr(c.rip())
		code := (*[2]byte)(unsafe.Pointer(pc - 2))
		if code[1] != 0xCC && (code[0] != 0xCD || code[1] != 3) {
			// SIGTRAP on something other than INT 3.
			c.set_sigcode(0)
		}

	case _SIGSEGV:
		// A fault on a non-canonical address looks like a user-generated signal.
		if c.sigcode() == 0 {
			c.set_sigcode(_SEGV_MAPERR)
			c.set_sigaddr(0xb01dfacedebac1e)
		}
	}
}
