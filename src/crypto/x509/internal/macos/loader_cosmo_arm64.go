// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package macos

import "unsafe"

//go:cgo_import_static __hostos
//go:linkname hostOS __hostos
var hostOS int32

//go:cgo_import_static __syslib
//go:linkname loaderSyslib __syslib
var loaderSyslib unsafe.Pointer

func loaderAvailable() bool {
	if hostOS&8 == 0 || loaderSyslib == nil { // Cosmopolitan's _HOSTXNU
		return false
	}
	// SDK 5.1.0 requires loader v11 for safe foreign TLS switching.
	header := (*struct{ magic, version int32 })(loaderSyslib)
	return header.magic == 0x62696c73 && header.version >= 11
}
