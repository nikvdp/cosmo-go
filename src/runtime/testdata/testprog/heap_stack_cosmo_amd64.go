// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"runtime"
	"runtime/debug"
	"unsafe"
)

func init() {
	register("CosmoHeapStack", cosmoHeapStack)
}

func cosmoHeapStackYield(top unsafe.Pointer) int32

func cosmoHeapStack() {
	for round := 0; round < 3; round++ {
		for _, size := range []int{16 << 10, 64 << 10, 1 << 20} {
			stack := make([]byte, size)
			for _, b := range stack {
				if b != 0 {
					panic("new heap stack is not zeroed")
				}
			}
			for i := range stack[:size/2] {
				stack[i] = byte(i*7 + 1)
			}
			if cosmoHeapStackYield(unsafe.Pointer(&stack[size-16])) != 0 {
				panic("sched_yield on heap stack failed")
			}
			runtime.GC()
			for i, b := range stack[:size/2] {
				if b != byte(i*7+1) {
					panic("heap stack contents changed")
				}
			}
			runtime.KeepAlive(stack)
		}
		debug.FreeOSMemory()
	}
	println("OK")
}
