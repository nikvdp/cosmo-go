// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cosmo

package x509

import "runtime"

func systemVerifierAvailable() bool {
	return runtime.GOOS == "windows" || runtime.GOOS == "darwin" || runtime.GOOS == "ios"
}

func systemRootsFallbackAllowed() bool { return true }

func isBuiltinFallback(roots *CertPool) bool { return false }

func loadPlatformRoots(certFilePath, certDirPath string) (*CertPool, error) {
	if systemVerifierAvailable() {
		if certFilePath == "" && certDirPath == "" {
			return &CertPool{systemPool: true}, nil
		}
		if x509sslcertoverrideplatform.Value() == "0" {
			x509sslcertoverrideplatform.IncNonDefault()
			return &CertPool{systemPool: true}, nil
		}
	}
	return loadOnDiskRoots(certFilePath, certDirPath)
}
