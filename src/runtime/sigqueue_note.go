// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The current implementation of notes on Darwin and Cosmopolitan is not
// async-signal-safe, so there the sigqueue code uses different functions to
// wake up the signal_recv thread. This file holds the implementations of
// those functions for other systems. These functions will never be called.

//go:build !cosmo && !darwin && !plan9

package runtime

func sigNoteSetup(*note) {
	throw("sigNoteSetup")
}

func sigNoteSleep(*note) {
	throw("sigNoteSleep")
}

func sigNoteWakeup(*note) {
	throw("sigNoteWakeup")
}
