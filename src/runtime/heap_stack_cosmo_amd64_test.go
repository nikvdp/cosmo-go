// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime_test

import (
	"runtime"
	"testing"
)

func TestCosmoHeapMapping(t *testing.T) {
	if !runtime.CheckCosmoHeapMapping() {
		t.Fatal("new heap mapping was not zeroed or changed adjacent live contents")
	}
}

func TestCosmoHeapStack(t *testing.T) {
	if got := runTestProg(t, "testprog", "CosmoHeapStack"); got != "OK\n" {
		t.Fatalf("heap stack probe output = %q, want %q", got, "OK\n")
	}
}
