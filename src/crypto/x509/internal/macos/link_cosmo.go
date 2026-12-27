// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package macos

import (
	"errors"
	"internal/abi"
	"runtime"
	"sync"
	"unsafe"
)

//go:cgo_import_static cosmo_dlopen
//go:cgo_import_static cosmo_dlsym
//go:cgo_import_static cosmo_dltramp

func dlopen_trampoline()
func dlsym_trampoline()
func dltramp_trampoline()

var frameworkOnce sync.Once
var frameworkErr error
var frameworkMissing bool

var (
	x509_CFDataCreate                         uintptr
	x509_CFStringCreateWithBytes              uintptr
	x509_CFDictionaryGetValueIfPresent        uintptr
	x509_CFNumberGetValue                     uintptr
	x509_CFDataGetLength                      uintptr
	x509_CFDataGetBytePtr                     uintptr
	x509_CFArrayGetCount                      uintptr
	x509_CFArrayGetValueAtIndex               uintptr
	x509_CFEqual                              uintptr
	x509_CFRelease                            uintptr
	x509_CFArrayCreateMutable                 uintptr
	x509_CFArrayAppendValue                   uintptr
	x509_CFDateCreate                         uintptr
	x509_CFErrorCopyDescription               uintptr
	x509_CFErrorGetCode                       uintptr
	x509_CFStringCreateExternalRepresentation uintptr
	x509_SecTrustCreateWithCertificates       uintptr
	x509_SecCertificateCreateWithData         uintptr
	x509_SecPolicyCreateSSL                   uintptr
	x509_SecTrustSetVerifyDate                uintptr
	x509_SecTrustEvaluate                     uintptr
	x509_SecTrustEvaluateWithError            uintptr
	x509_SecCertificateCopyData               uintptr
	x509_SecTrustCopyCertificateChain         uintptr
)

// Available reports loader capability, not the outcome of trust evaluation.
// Unexpected failures opening a system framework or creating an ABI thunk
// remain errors from Init, rather than permission to replace native policy.
func Available() bool {
	if !loaderAvailable() {
		return false
	}
	frameworkOnce.Do(loadFrameworks)
	return !frameworkMissing
}

func Init() error {
	if !loaderAvailable() {
		return errors.New("x509: macOS native loader unavailable")
	}
	frameworkOnce.Do(loadFrameworks)
	return frameworkErr
}

func cString(s string) *byte {
	return &append([]byte(s), 0)[0]
}

func loadFrameworks() {
	{
		path := cString("/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation")
		handle := syscall(abi.FuncPCABI0(dlopen_trampoline), uintptr(unsafe.Pointer(path)), 2 /* RTLD_NOW */, 0, 0, 0, 0)
		runtime.KeepAlive(path)
		if handle == 0 {
			frameworkErr = errors.New("x509: cannot load system CoreFoundation framework")
			return
		}
		for _, symbol := range []struct {
			name string
			addr *uintptr
		}{
			{"CFDataCreate", &x509_CFDataCreate},
			{"CFStringCreateWithBytes", &x509_CFStringCreateWithBytes},
			{"CFDictionaryGetValueIfPresent", &x509_CFDictionaryGetValueIfPresent},
			{"CFNumberGetValue", &x509_CFNumberGetValue},
			{"CFDataGetLength", &x509_CFDataGetLength},
			{"CFDataGetBytePtr", &x509_CFDataGetBytePtr},
			{"CFArrayGetCount", &x509_CFArrayGetCount},
			{"CFArrayGetValueAtIndex", &x509_CFArrayGetValueAtIndex},
			{"CFEqual", &x509_CFEqual},
			{"CFRelease", &x509_CFRelease},
			{"CFArrayCreateMutable", &x509_CFArrayCreateMutable},
			{"CFArrayAppendValue", &x509_CFArrayAppendValue},
			{"CFDateCreate", &x509_CFDateCreate},
			{"CFErrorCopyDescription", &x509_CFErrorCopyDescription},
			{"CFErrorGetCode", &x509_CFErrorGetCode},
			{"CFStringCreateExternalRepresentation", &x509_CFStringCreateExternalRepresentation},
		} {
			name := cString(symbol.name)
			addr := syscall(abi.FuncPCABI0(dlsym_trampoline), handle, uintptr(unsafe.Pointer(name)), 0, 0, 0, 0)
			runtime.KeepAlive(name)
			if addr == 0 {
				frameworkMissing = true
				frameworkErr = errors.New("x509: missing native macOS API " + symbol.name)
				return
			}
			// The SDK thunk preserves host TLS and translates the foreign ABI.
			addr = syscall(abi.FuncPCABI0(dltramp_trampoline), addr, 0, 0, 0, 0, 0)
			if addr == 0 {
				frameworkErr = errors.New("x509: cannot create native macOS ABI thunk")
				return
			}
			*symbol.addr = addr
		}
	}
	{
		path := cString("/System/Library/Frameworks/Security.framework/Versions/A/Security")
		handle := syscall(abi.FuncPCABI0(dlopen_trampoline), uintptr(unsafe.Pointer(path)), 2 /* RTLD_NOW */, 0, 0, 0, 0)
		runtime.KeepAlive(path)
		if handle == 0 {
			frameworkErr = errors.New("x509: cannot load system Security framework")
			return
		}
		for _, symbol := range []struct {
			name string
			addr *uintptr
		}{
			{"SecTrustCreateWithCertificates", &x509_SecTrustCreateWithCertificates},
			{"SecCertificateCreateWithData", &x509_SecCertificateCreateWithData},
			{"SecPolicyCreateSSL", &x509_SecPolicyCreateSSL},
			{"SecTrustSetVerifyDate", &x509_SecTrustSetVerifyDate},
			{"SecTrustEvaluate", &x509_SecTrustEvaluate},
			{"SecTrustEvaluateWithError", &x509_SecTrustEvaluateWithError},
			{"SecCertificateCopyData", &x509_SecCertificateCopyData},
			{"SecTrustCopyCertificateChain", &x509_SecTrustCopyCertificateChain},
		} {
			name := cString(symbol.name)
			addr := syscall(abi.FuncPCABI0(dlsym_trampoline), handle, uintptr(unsafe.Pointer(name)), 0, 0, 0, 0)
			runtime.KeepAlive(name)
			if addr == 0 {
				frameworkMissing = true
				frameworkErr = errors.New("x509: missing native macOS API " + symbol.name)
				return
			}
			// The SDK thunk preserves host TLS and translates the foreign ABI.
			addr = syscall(abi.FuncPCABI0(dltramp_trampoline), addr, 0, 0, 0, 0, 0)
			if addr == 0 {
				frameworkErr = errors.New("x509: cannot create native macOS ABI thunk")
				return
			}
			*symbol.addr = addr
		}
	}
}
