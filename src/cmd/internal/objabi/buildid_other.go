// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo

package objabi

func toolBuildID() (string, error) {
	return buildID, nil
}

func toolName(fallback string) string {
	return fallback
}
