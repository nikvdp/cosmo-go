// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && goexperiment.runtimecgopurego

package cgo

import _ "unsafe" // for go:linkname

const (
	_EAGAIN                  = 11
	_PTHREAD_CREATE_DETACHED = 1
)

// libcosmo sets this C variable at startup to the value used by the host.
//
//go:cgo_import_static SIG_SETMASK
//go:linkname _SIG_SETMASK SIG_SETMASK
var _SIG_SETMASK int32

//go:cgo_import_dynamic _cgo_libc_setenv setenv
//go:cgo_import_dynamic _cgo_libc_unsetenv unsetenv
//go:cgo_import_dynamic _cgo_libc_sigfillset sigfillset
//go:cgo_import_dynamic _cgo_libc_sigaltstack sigaltstack
//go:cgo_import_dynamic _cgo_libc_pthread_create pthread_create
//go:cgo_import_dynamic _cgo_libc_pthread_attr_init pthread_attr_init
//go:cgo_import_dynamic _cgo_libc_pthread_attr_setdetachstate pthread_attr_setdetachstate
//go:cgo_import_dynamic _cgo_libc_pthread_attr_setstacksize pthread_attr_setstacksize
//go:cgo_import_dynamic _cgo_libc_pthread_attr_getstack pthread_attr_getstack
//go:cgo_import_dynamic _cgo_libc_pthread_attr_destroy pthread_attr_destroy
//go:cgo_import_dynamic _cgo_libc_pthread_key_create pthread_key_create
//go:cgo_import_dynamic _cgo_libc_pthread_setspecific pthread_setspecific
//go:cgo_import_dynamic _cgo_libc_pthread_self pthread_self
//go:cgo_import_dynamic _cgo_libc_pthread_getattr_np pthread_getattr_np
//go:cgo_import_dynamic _cgo_libc_pthread_sigmask pthread_sigmask
