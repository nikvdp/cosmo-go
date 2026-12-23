// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syscall

// libc_flock_windows_trampoline is a C function that replaces libcosmo's
// flock on Windows:
//
//	int flock_windows(int fd, long flags)
//
// The flags are those of LockFileEx, or -1 to unlock. Libcosmo's flock locks
// the bytes that the file has at the time, so it does not lock an empty file
// and cannot unlock one that has grown. It also returns without setting errno
// if it cannot lock the file, even if it should have waited.
//
// This function locks one byte that no file reaches, in the range that
// libcosmo's fcntl locks leave free. As on Linux, the lock then affects
// neither reads and writes nor fcntl locks. It does not exclude C programs
// that use libcosmo's flock.
//
// It releases any lock that the file already has first, because Windows would
// make the file wait for itself. Linux converts a lock the same way, but keeps
// one that already has the right type.
//
// To wait for a lock, it tries again every 10 milliseconds. LockFileEx can
// wait by itself, but on Wine it returns ERROR_IO_PENDING for the overlapped
// handles that libcosmo opens, and then never locks the file. Waiting files
// therefore do not get the lock in any particular order.
//
//go:cgo_import_static __get_pib
//go:cgo_import_static __winerr
//go:cgo_import_static CreateEventTls
//go:cgo_import_static CloseEventTls
//go:cgo_import_static LockFileEx
//go:cgo_import_static UnlockFileEx
//go:cgo_import_static GetOverlappedResult
//go:cgo_import_static GetLastError
//go:cgo_import_static SleepEx
func libc_flock_windows_trampoline()
