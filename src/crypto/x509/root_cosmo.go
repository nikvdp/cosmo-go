// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package x509

import (
	"crypto/sha256"
	bundle "crypto/x509/internal/cosmoroots"
	"errors"
	"fmt"
	"internal/syscall/unix"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/cryptobyte"
	"golang.org/x/crypto/cryptobyte/asn1"
)

// A cosmo program may run on any of the hosts named below, so these
// lists combine root_linux.go and root_bsd.go.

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

func systemVerifierAvailable() bool {
	return unix.HostOS()&(unix.HostWindows|unix.HostXNU) != 0 && systemRootsFallbackAllowed() && nativeVerifierAvailable()
}

var nativeVerifierAvailable = sync.OnceValue(func() bool {
	switch {
	case unix.HostIsWindows():
		return windowsVerifierAvailable()
	case unix.HostOS()&unix.HostXNU != 0:
		return macosVerifierAvailable()
	}
	return false
})

func (c *Certificate) systemVerify(opts *VerifyOptions) ([][]*Certificate, error) {
	switch {
	case unix.HostIsWindows():
		return c.windowsVerify(opts)
	case unix.HostOS()&unix.HostXNU != 0:
		return c.macosVerify(opts)
	}
	return nil, errors.New("x509: native verifier unavailable on this host")
}

func systemRootsFallbackAllowed() bool {
	return os.Getenv(certFileEnv) == "" && os.Getenv(certDirEnv) == ""
}

func loadPlatformRoots(certFilePath, certDirPath string) (*CertPool, error) {
	if !systemRootsFallbackAllowed() {
		// An explicit nonempty source is exclusive, including a missing source.
		var files, dirs []string
		if certFilePath != "" {
			files = []string{certFilePath}
		}
		if certDirPath != "" {
			separator := ":"
			if unix.HostIsWindows() {
				separator = ";"
			}
			dirs = strings.Split(certDirPath, separator)
		}
		return loadRootsFromPaths(files, dirs)
	}
	if unix.HostOS()&(unix.HostWindows|unix.HostXNU) != 0 {
		if nativeVerifierAvailable() {
			return &CertPool{systemPool: true}, nil
		}
		return embeddedRoots(), nil
	}
	roots, available, err := loadRootsWithAvailability(certFiles, certDirectories)
	if err != nil || available {
		return roots, err
	}
	return embeddedRoots(), nil
}

var builtinRoots atomic.Pointer[CertPool]

func isBuiltinFallback(roots *CertPool) bool {
	return roots != nil && roots == builtinRoots.Load()
}

var embeddedRoots = sync.OnceValue(func() *CertPool {
	pool := NewCertPool()
	for root := range bundle.Roots() {
		// Read only the subject here; parse each full certificate on first use.
		cert := cryptobyte.String(root.Certificate)
		var sequence, tbs, subject cryptobyte.String
		if !cert.ReadASN1(&sequence, asn1.SEQUENCE) ||
			!sequence.ReadASN1(&tbs, asn1.SEQUENCE) ||
			!tbs.SkipOptionalASN1(asn1.Tag(0).Constructed().ContextSpecific()) ||
			!tbs.SkipASN1(asn1.INTEGER) || !tbs.SkipASN1(asn1.SEQUENCE) ||
			!tbs.SkipASN1(asn1.SEQUENCE) || !tbs.SkipASN1(asn1.SEQUENCE) ||
			!tbs.ReadASN1Element(&subject, asn1.SEQUENCE) {
			panic("x509: malformed embedded root")
		}
		var constraint func([]*Certificate) error
		if root.DistrustAfter != "" {
			distrustAfter, err := time.Parse(time.RFC3339, root.DistrustAfter)
			if err != nil {
				panic(err)
			}
			constraint = func(chain []*Certificate) error {
				for _, cert := range chain {
					if cert.NotBefore.After(distrustAfter) {
						return fmt.Errorf("certificate issued after distrust-after date %q", distrustAfter)
					}
				}
				return nil
			}
		}
		getCert := sync.OnceValues(func() (*Certificate, error) {
			return ParseCertificate(root.Certificate)
		})
		pool.addCertFunc(sha256.Sum224(root.Certificate), string(subject), getCert, constraint)
	}
	builtinRoots.Store(pool)
	return pool
})
