// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package runtime

// Used by cosmoTLSBase.

//go:cgo_import_static __tls_index
//go:cgo_import_static __tls_read_tpidr
