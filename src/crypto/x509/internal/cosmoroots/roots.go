// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package bundle provides Cosmo's embedded NSS root data without depending on
// crypto/x509. bundle.go and bundle.der are copied unchanged from
// golang.org/x/crypto/x509roots/fallback v0.0.0-20261222204925-9fdfd382df7f.
// To refresh, copy both files from the same module version and update this pin
// and the source-input provenance in NOTICE. LICENSE.mozilla covers NSS data.
package bundle

import (
	_ "embed"
	"iter"
)

//go:embed bundle.der
var rawCerts []byte

// Root contains immutable DER and the NSS distrust-after constraint, if any.
// Consumers must enforce DistrustAfter on every certificate in the chain.
type Root struct {
	Certificate   []byte
	DistrustAfter string
}

func Roots() iter.Seq[Root] {
	return func(yield func(Root) bool) {
		for _, root := range unparsedCertificates {
			if !yield(Root{
				Certificate:   rawCerts[root.certStartOff : root.certStartOff+root.certLength],
				DistrustAfter: root.distrustAfter,
			}) {
				return
			}
		}
	}
}

type unparsedCertificate struct {
	cn            string
	sha256Hash    string
	certStartOff  int
	certLength    int
	distrustAfter string
}
