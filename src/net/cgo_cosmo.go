// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package net

import "internal/syscall/unix"

const cgoAddrInfoFlags = unix.AI_CANONNAME | unix.AI_V4MAPPED | unix.AI_ALL
