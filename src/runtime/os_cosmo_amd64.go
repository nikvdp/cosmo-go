// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

func osArchInit() {}

// Heap mappings, including runtime stacks, are already stack-eligible on
// OpenBSD. See sysMapHeapOS.
func osStackAlloc(s *mspan) {
}

func osStackFree(s *mspan) {
}
