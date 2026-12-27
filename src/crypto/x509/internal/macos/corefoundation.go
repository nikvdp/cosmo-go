// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || cosmo

// Package macos provides cgo-less wrappers for Core Foundation and
// Security.framework, similarly to how package syscall provides access to
// libSystem.dylib.
package macos

import (
	"bytes"
	"errors"
	"runtime"
	"time"
	"unsafe"
)

// CFRef is an opaque reference to a Core Foundation object. It is a pointer,
// but to memory not owned by Go, so not an unsafe.Pointer.
type CFRef uintptr

// CFDataToSlice returns a copy of the contents of data as a bytes slice.
func CFDataToSlice(data CFRef) []byte {
	length := CFDataGetLength(data)
	ptr := CFDataGetBytePtr(data)
	src := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), length)
	return bytes.Clone(src)
}

// CFStringToString returns a Go string representation of the passed
// in CFString, or an empty string if it's invalid.
func CFStringToString(ref CFRef) string {
	data, err := CFStringCreateExternalRepresentation(ref)
	if err != nil {
		return ""
	}
	b := CFDataToSlice(data)
	CFRelease(data)
	return string(b)
}

// TimeToCFDateRef converts a time.Time into an apple CFDateRef.
func TimeToCFDateRef(t time.Time) CFRef {
	secs := t.Sub(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)).Seconds()
	ref := CFDateCreate(secs)
	return ref
}

type CFString CFRef

const kCFAllocatorDefault = 0
const kCFStringEncodingUTF8 = 0x08000100

func BytesToCFData(b []byte) CFRef {
	p := unsafe.Pointer(unsafe.SliceData(b))
	ret := syscall(x509_CFDataCreate, kCFAllocatorDefault, uintptr(p), uintptr(len(b)), 0, 0, 0)
	runtime.KeepAlive(p)
	return CFRef(ret)
}

// StringToCFString returns a copy of the UTF-8 contents of s as a new CFString.
func StringToCFString(s string) CFString {
	p := unsafe.Pointer(unsafe.StringData(s))
	ret := syscall(x509_CFStringCreateWithBytes, kCFAllocatorDefault, uintptr(p),
		uintptr(len(s)), uintptr(kCFStringEncodingUTF8), 0 /* isExternalRepresentation */, 0)
	runtime.KeepAlive(p)
	return CFString(ret)
}

func CFDictionaryGetValueIfPresent(dict CFRef, key CFString) (value CFRef, ok bool) {
	ret := syscall(x509_CFDictionaryGetValueIfPresent, uintptr(dict), uintptr(key),
		uintptr(unsafe.Pointer(&value)), 0, 0, 0)
	if ret == 0 {
		return 0, false
	}
	return value, true
}

const kCFNumberSInt32Type = 3

func CFNumberGetValue(num CFRef) (int32, error) {
	var value int32
	ret := syscall(x509_CFNumberGetValue, uintptr(num), uintptr(kCFNumberSInt32Type),
		uintptr(unsafe.Pointer(&value)), 0, 0, 0)
	if ret == 0 {
		return 0, errors.New("CFNumberGetValue call failed")
	}
	return value, nil
}

func CFDataGetLength(data CFRef) int {
	ret := syscall(x509_CFDataGetLength, uintptr(data), 0, 0, 0, 0, 0)
	return int(ret)
}

func CFDataGetBytePtr(data CFRef) uintptr {
	ret := syscall(x509_CFDataGetBytePtr, uintptr(data), 0, 0, 0, 0, 0)
	return ret
}

func CFArrayGetCount(array CFRef) int {
	ret := syscall(x509_CFArrayGetCount, uintptr(array), 0, 0, 0, 0, 0)
	return int(ret)
}

func CFArrayGetValueAtIndex(array CFRef, index int) CFRef {
	ret := syscall(x509_CFArrayGetValueAtIndex, uintptr(array), uintptr(index), 0, 0, 0, 0)
	return CFRef(ret)
}

func CFEqual(a, b CFRef) bool {
	ret := syscall(x509_CFEqual, uintptr(a), uintptr(b), 0, 0, 0, 0)
	return ret == 1
}

func CFRelease(ref CFRef) {
	syscall(x509_CFRelease, uintptr(ref), 0, 0, 0, 0, 0)
}

func CFArrayCreateMutable() CFRef {
	ret := syscall(x509_CFArrayCreateMutable, kCFAllocatorDefault, 0, 0 /* kCFTypeArrayCallBacks */, 0, 0, 0)
	return CFRef(ret)
}

func CFArrayAppendValue(array CFRef, val CFRef) {
	syscall(x509_CFArrayAppendValue, uintptr(array), uintptr(val), 0, 0, 0, 0)
}

func CFDateCreate(seconds float64) CFRef {
	ret := syscall(x509_CFDateCreate, kCFAllocatorDefault, 0, 0, 0, 0, seconds)
	return CFRef(ret)
}

func CFErrorCopyDescription(errRef CFRef) CFRef {
	ret := syscall(x509_CFErrorCopyDescription, uintptr(errRef), 0, 0, 0, 0, 0)
	return CFRef(ret)
}

func CFErrorGetCode(errRef CFRef) int {
	return int(syscall(x509_CFErrorGetCode, uintptr(errRef), 0, 0, 0, 0, 0))
}

func CFStringCreateExternalRepresentation(strRef CFRef) (CFRef, error) {
	ret := syscall(x509_CFStringCreateExternalRepresentation, kCFAllocatorDefault, uintptr(strRef), kCFStringEncodingUTF8, 0, 0, 0)
	if ret == 0 {
		return 0, errors.New("string can't be represented as UTF-8")
	}
	return CFRef(ret), nil
}

// syscall is implemented in the runtime's Darwin and Cosmo bridges.
func syscall(fn, a1, a2, a3, a4, a5 uintptr, f1 float64) uintptr

// ReleaseCFArray iterates through an array, releasing its contents, and then
// releases the array itself. This is necessary because we cannot, easily, set the
// CFArrayCallBacks argument when creating CFArrays.
func ReleaseCFArray(array CFRef) {
	for i := 0; i < CFArrayGetCount(array); i++ {
		ref := CFArrayGetValueAtIndex(array, i)
		CFRelease(ref)
	}
	CFRelease(array)
}
