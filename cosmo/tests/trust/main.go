// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This ordinary Go application exercises certificate trust without platform APIs.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func save(dir, name, kind string, der []byte) {
	must(os.WriteFile(filepath.Join(dir, name), pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}), 0600))
}

func generate(dir string) {
	must(os.MkdirAll(dir, 0700))
	now := time.Now()
	for n, prefix := range []string{"root", "untrusted"} {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		must(err)
		ca := &x509.Certificate{SerialNumber: big.NewInt(int64(n + 1)), Subject: pkix.Name{CommonName: "Isolated Cosmo Go " + prefix}, NotBefore: now.Add(-48 * time.Hour), NotAfter: now.Add(48 * time.Hour), BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign}
		der, err := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
		must(err)
		save(dir, prefix+".pem", "CERTIFICATE", der)
		if prefix == "untrusted" {
			prefix = "untrusted-leaf"
		}
		for i, name := range []string{prefix, "expired", "wrong"} {
			if n == 1 && i > 0 {
				break
			}
			leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			must(err)
			leaf := &x509.Certificate{SerialNumber: big.NewInt(int64(10 + n*10 + i)), DNSNames: []string{name + ".testing.golang.invalid"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, KeyUsage: x509.KeyUsageDigitalSignature}
			if name == "expired" {
				leaf.NotBefore, leaf.NotAfter = now.Add(-48*time.Hour), now.Add(-24*time.Hour)
			}
			if name == "wrong" {
				leaf.DNSNames = []string{"other.testing.golang.invalid"}
			}
			if name == "root" {
				leaf.DNSNames = []string{"valid.testing.golang.invalid"}
			}
			der, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, key)
			must(err)
			if name == "root" {
				name = "valid"
			}
			save(dir, name+".pem", "CERTIFICATE", der)
			der, err = x509.MarshalECPrivateKey(leafKey)
			must(err)
			save(dir, name+".key", "EC PRIVATE KEY", der)
		}
	}
	fmt.Println("FIXTURES", dir)
}

func server(dir, address string) (net.Listener, *http.Server) {
	certs := make(map[string]*tls.Certificate)
	for _, name := range []string{"valid", "expired", "wrong", "untrusted-leaf"} {
		cert, err := tls.LoadX509KeyPair(filepath.Join(dir, name+".pem"), filepath.Join(dir, name+".key"))
		must(err)
		certs[name] = &cert
	}
	ln, err := net.Listen("tcp", address)
	must(err)
	config := &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		name := strings.Split(hello.ServerName, ".")[0]
		if cert := certs[name]; cert != nil {
			return cert, nil
		}
		return certs["valid"], nil
	}}
	s := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "TRUST HTTPS OK") }), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = s.Serve(tls.NewListener(ln, config)) }()
	return ln, s
}

func check(url, serverName, roots, want string) {
	config := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: serverName}
	if roots != "system" {
		path := strings.TrimPrefix(strings.TrimPrefix(roots, "file:"), "fallback:")
		pool := x509.NewCertPool()
		data, err := os.ReadFile(path)
		must(err)
		if !pool.AppendCertsFromPEM(data) {
			must(fmt.Errorf("no roots in %s", path))
		}
		if strings.HasPrefix(roots, "fallback:") {
			x509.SetFallbackRoots(pool)
		} else {
			config.RootCAs = pool
		}
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: config}, Timeout: 20 * time.Second}
	resp, err := client.Get(url)
	got := "ok"
	if err != nil {
		got = "other"
		var unknown x509.UnknownAuthorityError
		var hostname x509.HostnameError
		var invalid x509.CertificateInvalidError
		switch {
		case errors.As(err, &unknown):
			got = "unknown"
		case errors.As(err, &hostname):
			got = "hostname"
		case errors.As(err, &invalid) && invalid.Reason == x509.Expired:
			got = "expired"
		}
	} else {
		_, readErr := io.Copy(io.Discard, resp.Body)
		must(readErr)
		must(resp.Body.Close())
		if resp.StatusCode != http.StatusOK {
			must(fmt.Errorf("HTTP status %s", resp.Status))
		}
	}
	if got != want {
		must(fmt.Errorf("want %s, got %s: %v", want, got, err))
	}
	fmt.Printf("PASS %s %s %s %s/%s\n", got, roots, serverName, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "self-test" {
		dir, err := os.MkdirTemp("", "cosmo-trust-")
		must(err)
		defer os.RemoveAll(dir)
		generate(dir)
		ln, s := server(dir, "127.0.0.1:0")
		defer s.Close()
		url := "https://" + ln.Addr().String()
		for _, row := range [][2]string{{"valid", "ok"}, {"expired", "expired"}, {"wrong", "hostname"}, {"untrusted-leaf", "unknown"}} {
			check(url, row[0]+".testing.golang.invalid", "file:"+filepath.Join(dir, "root.pem"), row[1])
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "generate" {
		generate(os.Args[2])
		return
	}
	if len(os.Args) == 4 && os.Args[1] == "serve" {
		ln, _ := server(os.Args[2], os.Args[3])
		fmt.Println("LISTEN", ln.Addr())
		select {}
	}
	if len(os.Args) == 6 && os.Args[1] == "check" {
		check(os.Args[2], os.Args[3], os.Args[4], os.Args[5])
		return
	}
	fmt.Fprintln(os.Stderr, "usage: trust self-test | generate DIR | serve DIR ADDRESS | check URL SERVERNAME system|file:PEM|fallback:PEM ok|unknown|expired|hostname")
	os.Exit(2)
}
