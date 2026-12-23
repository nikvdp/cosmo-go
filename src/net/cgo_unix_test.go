// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !netgo && ((cgo && unix) || cosmo || darwin)

package net

import (
	"context"
	"internal/testenv"
	"runtime"
	"testing"
)

func TestCgoLookupIP(t *testing.T) {
	defer dnsWaitGroup.Wait()
	ctx := context.Background()
	_, err := cgoLookupIP(ctx, "ip", "localhost")
	if err != nil {
		t.Error(err)
	}
}

func TestCgoLookupIPCosmoAddrinfoLayout(t *testing.T) {
	if runtime.GOOS != "cosmo" {
		t.Skip("Cosmopolitan addrinfo ABI")
	}
	defer dnsWaitGroup.Wait()
	addrs, err := cgoLookupIP(context.Background(), "ip4", "localhost")
	if err != nil {
		t.Fatal(err)
	}
	foundLoopback := false
	for _, addr := range addrs {
		if addr.IP.IsLoopback() {
			foundLoopback = true
		}
		if addr.IP.Equal(IPv4(108, 104, 111, 115)) {
			t.Fatalf("resolver interpreted the localhost string as an address: %v", addr.IP)
		}
	}
	if !foundLoopback {
		t.Fatalf("localhost resolved to %v; want a loopback address", addrs)
	}
	if _, err := cgoLookupIP(context.Background(), "ip4", "nonexistent.invalid."); err == nil {
		t.Fatal("nonexistent.invalid unexpectedly resolved")
	}
}

func TestCgoLookupIPWithCancel(t *testing.T) {
	defer dnsWaitGroup.Wait()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := cgoLookupIP(ctx, "ip", "localhost")
	if err != nil {
		t.Error(err)
	}
}

func TestCgoLookupPort(t *testing.T) {
	defer dnsWaitGroup.Wait()
	ctx := context.Background()
	_, err := cgoLookupPort(ctx, "tcp", "smtp")
	if err != nil {
		t.Error(err)
	}
}

func TestCgoLookupPortWithCancel(t *testing.T) {
	defer dnsWaitGroup.Wait()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := cgoLookupPort(ctx, "tcp", "smtp")
	if err != nil {
		t.Error(err)
	}
}

func TestCgoLookupPTR(t *testing.T) {
	defer dnsWaitGroup.Wait()
	ctx := context.Background()
	_, err := cgoLookupPTR(ctx, "127.0.0.1")
	if err != nil {
		t.Error(err)
	}
}

func TestCgoLookupPTRWithCancel(t *testing.T) {
	defer dnsWaitGroup.Wait()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := cgoLookupPTR(ctx, "127.0.0.1")
	if err != nil {
		t.Error(err)
	}
}

func TestCgoLookupCNAME(t *testing.T) {
	mustHaveExternalNetwork(t)
	testenv.SkipFlakyNet(t)
	defer dnsWaitGroup.Wait()
	if _, err := cgoLookupCNAME(t.Context(), "www.iana.org."); err != nil {
		t.Error(err)
	}
}
