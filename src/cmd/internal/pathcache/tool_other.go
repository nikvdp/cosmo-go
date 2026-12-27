// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo

package pathcache

func Tool(path string, atExit func(func())) (string, error) { return path, nil }
