// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package windowscrypt

// The SDK's Windows PE startup and Windows call wrappers support x86-64 only.
// The ARM64 slice remains runnable on the SDK's supported Unix hosts.
const windowsABIAvailable = false

func nativeCall(fn, a1, a2, a3, a4, a5, a6, a7, a8 uintptr) (uintptr, uint32) {
	return 0, 120 // ERROR_CALL_NOT_IMPLEMENTED
}
