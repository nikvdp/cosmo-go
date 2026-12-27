// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && !cmd_go_bootstrap

package web

import (
	"crypto/x509"
	"internal/syscall/unix"
	"os"

	"golang.org/x/crypto/x509roots/fallback/bundle"
)

func init() {
	// The Cosmo verifier reads Unix certificate files, not the Windows
	// certificate store. Never replace an explicit trust configuration,
	// even when it points at a missing or empty file.
	if !unix.HostIsWindows() || os.Getenv("SSL_CERT_FILE") != "" || os.Getenv("SSL_CERT_DIR") != "" {
		return
	}
	pool := x509.NewCertPool()
	for root := range bundle.Roots() {
		cert, err := x509.ParseCertificate(root.Certificate)
		if err != nil {
			panic(err)
		}
		pool.AddCertWithConstraint(cert, root.Constraint)
	}
	x509.SetFallbackRoots(pool)
}
