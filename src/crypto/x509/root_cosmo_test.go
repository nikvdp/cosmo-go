// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package x509

import (
	bundle "crypto/x509/internal/cosmoroots"
	"encoding/pem"
	"internal/syscall/unix"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCosmoEmbeddedRoots(t *testing.T) {
	pool := embeddedRoots()
	if pool.len() == 0 || pool.systemPool || !isBuiltinFallback(pool) {
		t.Fatal("embedded pool is not an available pure-Go fallback")
	}
	if embeddedRoots() != pool {
		t.Fatal("embedded roots were loaded more than once")
	}
	var count, constrained int
	for root := range bundle.Roots() {
		cert, constraint, err := pool.cert(count)
		if err != nil {
			t.Fatal(err)
		}
		if string(cert.Raw) != string(root.Certificate) || string(pool.lazyCerts[count].rawSubject) != string(cert.RawSubject) {
			t.Fatal("embedded metadata does not match parsed certificate")
		}
		if root.DistrustAfter != "" {
			constrained++
			cutoff, err := time.Parse(time.RFC3339, root.DistrustAfter)
			if err != nil {
				t.Fatal(err)
			}
			if constraint == nil || constraint([]*Certificate{{NotBefore: cutoff.Add(time.Second)}}) == nil {
				t.Fatal("embedded root lost its distrust-after constraint")
			}
			if err := constraint([]*Certificate{{NotBefore: cutoff}}); err != nil {
				t.Fatal(err)
			}
		} else if constraint != nil {
			t.Fatal("unexpected constraint on unconstrained embedded root")
		}
		count++
	}
	if pool.len() != count || constrained == 0 {
		t.Fatal("embedded roots or constraints missing")
	}
}

func TestCosmoExplicitRoots(t *testing.T) {
	oldAvailable := nativeVerifierAvailable
	nativeVerifierAvailable = func() bool { t.Fatal("native verifier consulted for explicit roots"); return false }
	t.Cleanup(func() { nativeVerifierAvailable = oldAvailable })
	t.Setenv(certFileEnv, filepath.Join(t.TempDir(), "missing.pem"))
	t.Setenv(certDirEnv, "")
	if systemRootsFallbackAllowed() || systemVerifierAvailable() {
		t.Fatal("explicit trust configuration enabled default trust")
	}
	pool, err := loadSystemRoots()
	if err != nil || pool.len() != 0 || pool.systemPool || isBuiltinFallback(pool) {
		t.Fatalf("explicit missing roots: pool=%v, err=%v", pool, err)
	}
	cert, _, err := embeddedRoots().cert(0)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "roots.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(certFileEnv, path)
	pool, err = loadSystemRoots()
	if err != nil || pool.len() != 1 || !pool.contains(cert) || pool.systemPool || isBuiltinFallback(pool) {
		t.Fatalf("explicit root source was not exclusive: pool=%v, err=%v", pool, err)
	}
}

func TestCosmoFallbackReplacement(t *testing.T) {
	systemRootsPool()
	oldRoots, oldErr := systemRoots, systemRootsErr
	oldSet, oldUse := fallbacksSet, useFallbackRoots
	t.Cleanup(func() {
		systemRoots, systemRootsErr = oldRoots, oldErr
		fallbacksSet, useFallbackRoots = oldSet, oldUse
	})
	for _, name := range []string{certFileEnv, certDirEnv} {
		value, set := os.LookupEnv(name)
		os.Unsetenv(name)
		t.Cleanup(func() {
			if set {
				os.Setenv(name, value)
			} else {
				os.Unsetenv(name)
			}
		})
	}
	t.Setenv("GODEBUG", "x509usefallbackroots=0")
	systemRoots, systemRootsErr = embeddedRoots(), nil
	fallbacksSet, useFallbackRoots = false, false
	custom := NewCertPool()
	SetFallbackRoots(custom)
	if systemRootsPool() != custom {
		t.Fatal("application fallback could not replace the built-in fallback")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("second application SetFallbackRoots did not panic")
		}
	}()
	SetFallbackRoots(custom)
}

func TestCosmoRootSourceAvailability(t *testing.T) {
	t.Setenv(certFileEnv, "")
	t.Setenv(certDirEnv, "")
	oldFiles, oldDirs := certFiles, certDirectories
	t.Cleanup(func() { certFiles, certDirectories = oldFiles, oldDirs })
	missing := filepath.Join(t.TempDir(), "missing")
	for _, tc := range []struct {
		name        string
		files, dirs []string
		available   bool
	}{
		{"missing", []string{missing}, []string{missing}, false},
		{"empty-directory", nil, []string{t.TempDir()}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			roots, available, err := loadRootsWithAvailability(tc.files, tc.dirs)
			if err != nil || available != tc.available || roots.len() != 0 {
				t.Fatalf("source availability: available=%v, err=%v", available, err)
			}
		})
	}
	emptyFile := filepath.Join(t.TempDir(), "roots.pem")
	if err := os.WriteFile(emptyFile, nil, 0600); err != nil {
		t.Fatal(err)
	}
	roots, available, err := loadRootsWithAvailability([]string{emptyFile}, nil)
	if err != nil || !available || roots.len() != 0 {
		t.Fatalf("empty trust file was not available: available=%v, err=%v", available, err)
	}
	// Unix hosts select the embedded pool only when every source is absent.
	if unix.HostOS()&(unix.HostWindows|unix.HostXNU) != 0 {
		return
	}
	certFiles, certDirectories = []string{missing}, nil
	roots, err = loadSystemRoots()
	if err != nil || !isBuiltinFallback(roots) {
		t.Fatalf("absent trust store did not select fallback: %v", err)
	}
	certFiles = []string{emptyFile}
	roots, err = loadSystemRoots()
	if err != nil || roots.len() != 0 || isBuiltinFallback(roots) {
		t.Fatalf("empty system trust store selected fallback: %v", err)
	}
}
