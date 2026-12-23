// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

func CosmoUnlinkat(dirfd int, path string, flags int) error { return unlinkat(dirfd, path, flags) }
func CosmoOpenat(dirfd int, path string, flags int, perm uint32) (int, error) { return openat(dirfd, path, flags, perm) }
func CosmoFstatat(dirfd int, path string, stat *Stat_t, flags int) error { return fstatat(dirfd, path, stat, flags) }
func CosmoFchmodat(dirfd int, path string, mode uint32) error { return fchmodat(dirfd, path, mode) }
func CosmoFchownat(dirfd int, path string, uid, gid, flags int) error { return fchownat(dirfd, path, uid, gid, flags) }
func CosmoLinkat(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error { return Linkat(olddirfd, oldpath, newdirfd, newpath, flags) }
func CosmoMkdirat(dirfd int, path string, mode uint32) error { return Mkdirat(dirfd, path, mode) }
func CosmoReadlinkat(dirfd int, path string, buf []byte) (int, error) { return readlinkat(dirfd, path, buf) }
func CosmoRenameat(olddirfd int, oldpath string, newdirfd int, newpath string) error { return Renameat(olddirfd, oldpath, newdirfd, newpath) }
func CosmoSymlinkat(oldpath string, newdirfd int, newpath string) error { return symlinkat(oldpath, newdirfd, newpath) }
