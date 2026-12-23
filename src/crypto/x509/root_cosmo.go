// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package x509

// A cosmo program may run on any of the hosts named below, so these
// lists combine root_linux.go and root_bsd.go.
//
// There is no entry for Windows, which has no certificate files.
// Programs that verify certificates there must set VerifyOptions.Roots
// or use the SSL_CERT_FILE or SSL_CERT_DIR environment variable.

// Possible certificate files; stop after finding one.
var certFiles = []string{
	"/etc/ssl/certs/ca-certificates.crt",                // Debian/Ubuntu/Gentoo etc.
	"/etc/pki/tls/certs/ca-bundle.crt",                  // Fedora/RHEL 6
	"/etc/ssl/ca-bundle.pem",                            // OpenSUSE
	"/etc/pki/tls/cacert.pem",                           // OpenELEC
	"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem", // CentOS/RHEL 7
	"/usr/local/etc/ssl/cert.pem",                       // FreeBSD
	"/etc/ssl/cert.pem",                                 // Alpine Linux, macOS, OpenBSD
	"/etc/openssl/certs/ca-certificates.crt",            // NetBSD
}

// Possible directories with certificate files; all will be read.
var certDirectories = []string{
	"/etc/ssl/certs",         // SLES10/SLES11, FreeBSD 12.2+
	"/etc/pki/tls/certs",     // Fedora/RHEL
	"/usr/local/share/certs", // FreeBSD
	"/etc/openssl/certs",     // NetBSD
}
