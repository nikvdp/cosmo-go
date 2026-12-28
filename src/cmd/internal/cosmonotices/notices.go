// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package cosmonotices contains the baseline notices distributed with Cosmo programs.
package cosmonotices

import _ "embed"

const Path = "licenses/THIRD_PARTY_NOTICES.txt"

// Runtime covers the toolchain's baseline runtime, not application dependencies.
//
//go:embed runtime.txt
var Runtime []byte
