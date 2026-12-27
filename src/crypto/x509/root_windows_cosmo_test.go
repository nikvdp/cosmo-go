// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package x509

import (
	"internal/syscall/unix"
	"testing"
	"time"
)

func TestCosmoWindowsNativeVerify(t *testing.T) {
	if !unix.HostIsWindows() {
		t.Skip("requires Windows CryptoAPI")
	}
	if !windowsVerifierAvailable() {
		t.Fatal("Windows native verifier unavailable")
	}
	leaf, err := certificateFromPEM(googleLeaf)
	if err != nil {
		t.Fatal(err)
	}
	intermediates := NewCertPool()
	if !intermediates.AppendCertsFromPEM([]byte(gtsIntermediate)) {
		t.Fatal("invalid intermediate fixture")
	}
	opts := VerifyOptions{DNSName: "www.google.com", CurrentTime: time.Unix(1677615892, 0), Intermediates: intermediates}
	if chains, err := leaf.windowsVerify(&opts); err != nil || len(chains) == 0 {
		t.Fatalf("native chain verification: %v", err)
	}
	for _, test := range []struct {
		name   string
		change func(*VerifyOptions)
	}{
		{"hostname", func(o *VerifyOptions) { o.DNSName = "wrong.example" }},
		{"expired", func(o *VerifyOptions) { o.CurrentTime = time.Unix(1, 0) }},
		{"usage", func(o *VerifyOptions) { o.KeyUsages = []ExtKeyUsage{ExtKeyUsageEmailProtection} }},
		{"unknown-usage", func(o *VerifyOptions) { o.KeyUsages = []ExtKeyUsage{ExtKeyUsage(999)} }},
	} {
		t.Run(test.name, func(t *testing.T) {
			o := opts
			test.change(&o)
			if _, err := leaf.windowsVerify(&o); err == nil {
				t.Fatal("native verifier accepted invalid certificate options")
			}
		})
	}
	t.Run("untrusted-root", func(t *testing.T) {
		leaf, err := certificateFromPEM(selfSigned)
		if err != nil {
			t.Fatal(err)
		}
		o := VerifyOptions{CurrentTime: leaf.NotBefore.Add(time.Hour), KeyUsages: []ExtKeyUsage{ExtKeyUsageAny}}
		if _, err := leaf.windowsVerify(&o); err == nil {
			t.Fatal("native verifier accepted untrusted root")
		}
	})
}
