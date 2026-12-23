// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

// The assembler rewrites MOVQ TLS, reg to a call to one of these.
// See cmd/internal/obj/x86.

//go:cgo_import_static __get_tls_rax
//go:cgo_import_static __get_tls_rbx
//go:cgo_import_static __get_tls_rcx
//go:cgo_import_static __get_tls_rdx
//go:cgo_import_static __get_tls_rdi
//go:cgo_import_static __get_tls_rsi
//go:cgo_import_static __get_tls_rbp
//go:cgo_import_static __get_tls_r8
//go:cgo_import_static __get_tls_r9
//go:cgo_import_static __get_tls_r10
//go:cgo_import_static __get_tls_r11
//go:cgo_import_static __get_tls_r12
//go:cgo_import_static __get_tls_r13
//go:cgo_import_static __get_tls_r14
//go:cgo_import_static __get_tls_r15
