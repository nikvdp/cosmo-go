// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package unix

import _ "unsafe"

//go:cgo_import_static __hostos
//go:linkname hostOS __hostos
var hostOS int32

const hostWindows = 4

func HostIsWindows() bool { return hostOS&hostWindows != 0 }
