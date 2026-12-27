// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package macos

import "internal/abi"

//go:cgo_ldflag "-framework"
//go:cgo_ldflag "CoreFoundation"
//go:cgo_ldflag "-framework"
//go:cgo_ldflag "Security"

func Init() error { return nil }

//go:cgo_import_dynamic dyn_CFDataCreate CFDataCreate "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFDataCreate = abi.FuncPCABI0(x509_CFDataCreate_trampoline)

func x509_CFDataCreate_trampoline()

//go:cgo_import_dynamic dyn_CFStringCreateWithBytes CFStringCreateWithBytes "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFStringCreateWithBytes = abi.FuncPCABI0(x509_CFStringCreateWithBytes_trampoline)

func x509_CFStringCreateWithBytes_trampoline()

//go:cgo_import_dynamic dyn_CFDictionaryGetValueIfPresent CFDictionaryGetValueIfPresent "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFDictionaryGetValueIfPresent = abi.FuncPCABI0(x509_CFDictionaryGetValueIfPresent_trampoline)

func x509_CFDictionaryGetValueIfPresent_trampoline()

//go:cgo_import_dynamic dyn_CFNumberGetValue CFNumberGetValue "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFNumberGetValue = abi.FuncPCABI0(x509_CFNumberGetValue_trampoline)

func x509_CFNumberGetValue_trampoline()

//go:cgo_import_dynamic dyn_CFDataGetLength CFDataGetLength "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFDataGetLength = abi.FuncPCABI0(x509_CFDataGetLength_trampoline)

func x509_CFDataGetLength_trampoline()

//go:cgo_import_dynamic dyn_CFDataGetBytePtr CFDataGetBytePtr "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFDataGetBytePtr = abi.FuncPCABI0(x509_CFDataGetBytePtr_trampoline)

func x509_CFDataGetBytePtr_trampoline()

//go:cgo_import_dynamic dyn_CFArrayGetCount CFArrayGetCount "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFArrayGetCount = abi.FuncPCABI0(x509_CFArrayGetCount_trampoline)

func x509_CFArrayGetCount_trampoline()

//go:cgo_import_dynamic dyn_CFArrayGetValueAtIndex CFArrayGetValueAtIndex "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFArrayGetValueAtIndex = abi.FuncPCABI0(x509_CFArrayGetValueAtIndex_trampoline)

func x509_CFArrayGetValueAtIndex_trampoline()

//go:cgo_import_dynamic dyn_CFEqual CFEqual "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFEqual = abi.FuncPCABI0(x509_CFEqual_trampoline)

func x509_CFEqual_trampoline()

//go:cgo_import_dynamic dyn_CFRelease CFRelease "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFRelease = abi.FuncPCABI0(x509_CFRelease_trampoline)

func x509_CFRelease_trampoline()

//go:cgo_import_dynamic dyn_CFArrayCreateMutable CFArrayCreateMutable "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFArrayCreateMutable = abi.FuncPCABI0(x509_CFArrayCreateMutable_trampoline)

func x509_CFArrayCreateMutable_trampoline()

//go:cgo_import_dynamic dyn_CFArrayAppendValue CFArrayAppendValue "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFArrayAppendValue = abi.FuncPCABI0(x509_CFArrayAppendValue_trampoline)

func x509_CFArrayAppendValue_trampoline()

//go:cgo_import_dynamic dyn_CFDateCreate CFDateCreate "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFDateCreate = abi.FuncPCABI0(x509_CFDateCreate_trampoline)

func x509_CFDateCreate_trampoline()

//go:cgo_import_dynamic dyn_CFErrorCopyDescription CFErrorCopyDescription "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFErrorCopyDescription = abi.FuncPCABI0(x509_CFErrorCopyDescription_trampoline)

func x509_CFErrorCopyDescription_trampoline()

//go:cgo_import_dynamic dyn_CFErrorGetCode CFErrorGetCode "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFErrorGetCode = abi.FuncPCABI0(x509_CFErrorGetCode_trampoline)

func x509_CFErrorGetCode_trampoline()

//go:cgo_import_dynamic dyn_CFStringCreateExternalRepresentation CFStringCreateExternalRepresentation "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
var x509_CFStringCreateExternalRepresentation = abi.FuncPCABI0(x509_CFStringCreateExternalRepresentation_trampoline)

func x509_CFStringCreateExternalRepresentation_trampoline()

//go:cgo_import_dynamic dyn_SecTrustCreateWithCertificates SecTrustCreateWithCertificates "/System/Library/Frameworks/Security.framework/Versions/A/Security"
var x509_SecTrustCreateWithCertificates = abi.FuncPCABI0(x509_SecTrustCreateWithCertificates_trampoline)

func x509_SecTrustCreateWithCertificates_trampoline()

//go:cgo_import_dynamic dyn_SecCertificateCreateWithData SecCertificateCreateWithData "/System/Library/Frameworks/Security.framework/Versions/A/Security"
var x509_SecCertificateCreateWithData = abi.FuncPCABI0(x509_SecCertificateCreateWithData_trampoline)

func x509_SecCertificateCreateWithData_trampoline()

//go:cgo_import_dynamic dyn_SecPolicyCreateSSL SecPolicyCreateSSL "/System/Library/Frameworks/Security.framework/Versions/A/Security"
var x509_SecPolicyCreateSSL = abi.FuncPCABI0(x509_SecPolicyCreateSSL_trampoline)

func x509_SecPolicyCreateSSL_trampoline()

//go:cgo_import_dynamic dyn_SecTrustSetVerifyDate SecTrustSetVerifyDate "/System/Library/Frameworks/Security.framework/Versions/A/Security"
var x509_SecTrustSetVerifyDate = abi.FuncPCABI0(x509_SecTrustSetVerifyDate_trampoline)

func x509_SecTrustSetVerifyDate_trampoline()

//go:cgo_import_dynamic dyn_SecTrustEvaluate SecTrustEvaluate "/System/Library/Frameworks/Security.framework/Versions/A/Security"
var x509_SecTrustEvaluate = abi.FuncPCABI0(x509_SecTrustEvaluate_trampoline)

func x509_SecTrustEvaluate_trampoline()

//go:cgo_import_dynamic dyn_SecTrustEvaluateWithError SecTrustEvaluateWithError "/System/Library/Frameworks/Security.framework/Versions/A/Security"
var x509_SecTrustEvaluateWithError = abi.FuncPCABI0(x509_SecTrustEvaluateWithError_trampoline)

func x509_SecTrustEvaluateWithError_trampoline()

//go:cgo_import_dynamic dyn_SecCertificateCopyData SecCertificateCopyData "/System/Library/Frameworks/Security.framework/Versions/A/Security"
var x509_SecCertificateCopyData = abi.FuncPCABI0(x509_SecCertificateCopyData_trampoline)

func x509_SecCertificateCopyData_trampoline()

//go:cgo_import_dynamic dyn_SecTrustCopyCertificateChain SecTrustCopyCertificateChain "/System/Library/Frameworks/Security.framework/Versions/A/Security"
var x509_SecTrustCopyCertificateChain = abi.FuncPCABI0(x509_SecTrustCopyCertificateChain_trampoline)

func x509_SecTrustCopyCertificateChain_trampoline()
