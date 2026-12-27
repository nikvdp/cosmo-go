// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package macos

// SDK 5.1.0 has no in-process dlopen on Intel macOS.
func loaderAvailable() bool { return false }
