// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package x509

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509/internal/macos"
	"math/big"
	"runtime"
	"testing"
	"time"
	_ "unsafe"
)

//go:linkname macosTestHostOS __hostos
var macosTestHostOS int32

func TestCosmoMacOSNativeTrust(t *testing.T) {
	available := macosVerifierAvailable()
	t.Logf("macOS native verifier available=%v arch=%s host=%d", available, runtime.GOARCH, macosTestHostOS)
	if macosTestHostOS&8 == 0 || runtime.GOARCH != "arm64" {
		if available {
			t.Fatal("native macOS verification available without a supported macOS host/CPU")
		}
		return
	}
	if !available {
		t.Fatal("native macOS verification unavailable; requires SDK ape-m1 loader v11 and Security.framework APIs")
	}
	if err := macos.Init(); err != nil {
		t.Fatal(err)
	}

	data := []byte{0, 1, 128, 255}
	ref := macos.BytesToCFData(data)
	if ref == 0 {
		t.Fatal("CFDataCreate failed")
	}
	defer macos.CFRelease(ref)
	if got := macos.CFDataToSlice(ref); !bytes.Equal(got, data) {
		t.Fatalf("native integer/data ABI: got %x, want %x", got, data)
	}
	str := macos.StringToCFString("Keychain \u2713")
	if str == 0 {
		t.Fatal("CFStringCreateWithBytes failed")
	}
	defer macos.CFRelease(macos.CFRef(str))
	if got := macos.CFStringToString(macos.CFRef(str)); got != "Keychain \u2713" {
		t.Fatalf("native string ABI: %q", got)
	}
	date1 := macos.TimeToCFDateRef(time.Unix(1700000000, 0))
	date2 := macos.TimeToCFDateRef(time.Unix(1800000000, 0))
	if date1 == 0 || date2 == 0 {
		t.Fatal("CFDateCreate failed")
	}
	defer macos.CFRelease(date1)
	defer macos.CFRelease(date2)
	if macos.CFEqual(date1, date2) {
		t.Fatal("native floating-point ABI lost CFDateCreate argument")
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &Certificate{
		SerialNumber: big.NewInt(1),
		DNSNames: []string{"cosmo-keychain.invalid"},
		NotBefore: now.Add(-time.Hour),
		NotAfter: now.Add(time.Hour),
		BasicConstraintsValid: true,
		IsCA: true,
		KeyUsage: KeyUsageCertSign | KeyUsageDigitalSignature,
		ExtKeyUsage: []ExtKeyUsage{ExtKeyUsageServerAuth},
	}
	der, err := CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := NewCertPool()
	roots.AddCert(cert)
	if _, err := cert.Verify(VerifyOptions{Roots: roots, DNSName: "cosmo-keychain.invalid"}); err != nil {
		t.Fatalf("explicit root control: %v", err)
	}
	if _, err := cert.macosVerify(&VerifyOptions{DNSName: "cosmo-keychain.invalid"}); err == nil {
		t.Fatal("Keychain accepted a fresh untrusted self-signed certificate")
	}
	if !macosVerifierAvailable() {
		t.Fatal("certificate rejection changed native verifier availability")
	}
}
