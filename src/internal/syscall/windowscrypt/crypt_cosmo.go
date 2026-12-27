// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package windowscrypt

import (
	"errors"
	"internal/syscall/unix"
	"sync"
	"syscall"
	"unsafe"
)

var crypt32 struct {
	sync.Once
	available bool
	err       error
	proc      [8]uintptr
}

var procNames = [...]string{
	"CertCreateCertificateContext", "CertFreeCertificateContext",
	"CertOpenStore", "CertCloseStore", "CertAddCertificateContextToStore",
	"CertGetCertificateChain", "CertFreeCertificateChain", "CertVerifyCertificateChainPolicy",
}

func Available() bool {
	crypt32.Do(initCrypt32)
	return crypt32.available
}

func InitError() error {
	if Available() {
		return crypt32.err
	}
	return errors.New("x509: Windows native verifier unavailable")
}

func initCrypt32() {
	if !unix.HostIsWindows() || !windowsABIAvailable {
		return
	}
	name, _ := UTF16PtrFromString("crypt32.dll")
	module, code := nativeCall(0, uintptr(unsafe.Pointer(name)), 0, 0x00000800, 0, 0, 0, 0, 0)
	if module == 0 {
		// Only a missing DLL is absence. Access denied, memory exhaustion and
		// other loader failures must not silently weaken the trust policy.
		if code == 126 || code == 1157 {
			return
		}
		crypt32.available = true
		crypt32.err = nativeError(code)
		return
	}
	for i, name := range procNames {
		p := []byte(name + "\x00")
		addr, code := nativeCall(1, module, uintptr(unsafe.Pointer(&p[0])), 0, 0, 0, 0, 0, 0)
		if addr == 0 {
			if code == 127 {
				return
			}
			crypt32.available = true
			crypt32.err = nativeError(code)
			return
		}
		crypt32.proc[i] = addr
	}
	// The DLL remains loaded for the lifetime of these cached function pointers.
	crypt32.available = true
}

func nativeError(code uint32) error {
	if code == 0 {
		return errors.New("x509: Windows CryptoAPI failed without an error code")
	}
	return syscall.Errno(code)
}

func boolResult(r uintptr, code uint32) error {
	if uint32(r) == 0 {
		return nativeError(code)
	}
	return nil
}

func CertCreateCertificateContext(encoding uint32, encoded *byte, length uint32) (*CertContext, error) {
	r, code := nativeCall(crypt32.proc[0], uintptr(encoding), uintptr(unsafe.Pointer(encoded)), uintptr(length), 0, 0, 0, 0, 0)
	if r == 0 {
		return nil, nativeError(code)
	}
	return (*CertContext)(unsafe.Pointer(r)), nil
}
func CertFreeCertificateContext(ctx *CertContext) error {
	r, code := nativeCall(crypt32.proc[1], uintptr(unsafe.Pointer(ctx)), 0, 0, 0, 0, 0, 0, 0)
	return boolResult(r, code)
}
func CertOpenStore(provider uintptr, encoding uint32, cryptProv uintptr, flags uint32, para uintptr) (Handle, error) {
	r, code := nativeCall(crypt32.proc[2], provider, uintptr(encoding), cryptProv, uintptr(flags), para, 0, 0, 0)
	if r == 0 {
		return 0, nativeError(code)
	}
	return Handle(r), nil
}
func CertCloseStore(store Handle, flags uint32) error {
	r, code := nativeCall(crypt32.proc[3], uintptr(store), uintptr(flags), 0, 0, 0, 0, 0, 0)
	return boolResult(r, code)
}
func CertAddCertificateContextToStore(store Handle, ctx *CertContext, disposition uint32, result **CertContext) error {
	r, code := nativeCall(crypt32.proc[4], uintptr(store), uintptr(unsafe.Pointer(ctx)), uintptr(disposition), uintptr(unsafe.Pointer(result)), 0, 0, 0, 0)
	return boolResult(r, code)
}
func CertGetCertificateChain(engine Handle, leaf *CertContext, time *Filetime, store Handle, para *CertChainPara, flags uint32, reserved uintptr, result **CertChainContext) error {
	r, code := nativeCall(crypt32.proc[5], uintptr(engine), uintptr(unsafe.Pointer(leaf)), uintptr(unsafe.Pointer(time)), uintptr(store), uintptr(unsafe.Pointer(para)), uintptr(flags), reserved, uintptr(unsafe.Pointer(result)))
	return boolResult(r, code)
}
func CertFreeCertificateChain(ctx *CertChainContext) {
	nativeCall(crypt32.proc[6], uintptr(unsafe.Pointer(ctx)), 0, 0, 0, 0, 0, 0, 0)
}
func CertVerifyCertificateChainPolicy(policy uintptr, ctx *CertChainContext, para *CertChainPolicyPara, status *CertChainPolicyStatus) error {
	r, code := nativeCall(crypt32.proc[7], policy, uintptr(unsafe.Pointer(ctx)), uintptr(unsafe.Pointer(para)), uintptr(unsafe.Pointer(status)), 0, 0, 0, 0)
	return boolResult(r, code)
}
