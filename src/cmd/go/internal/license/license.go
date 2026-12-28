// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package license implements the offline “go license” command.
package license

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"cmd/go/internal/base"
	"cmd/internal/cosmonotices"
)

var CmdLicense = &base.Command{
	UsageLine: "go license [file]",
	Short:     "print embedded compiler or program license notices",
	Long: `License prints the complete notices embedded in the running compiler.
With a file argument, it reads that file's embedded notices without executing it.

License works offline, independently of the current module, GOROOT, SDK,
and toolchain selection. Older executables may not contain these notices.
The baseline notices do not cover an application's own dependencies.
`,
	Run: runLicense,
}

func runLicense(_ context.Context, _ *base.Command, args []string) {
	if err := Run(args, os.Stdout); err != nil {
		base.Errorf("go license: %v", err)
	}
}

// Run deliberately does not consult project or toolchain configuration.
func Run(args []string, out io.Writer) error {
	if len(args) > 1 {
		return errors.New("usage: go license [file]")
	}
	var name string
	if len(args) == 0 {
		var err error
		name, err = os.Executable()
		if err != nil {
			return fmt.Errorf("locating this compiler: %w", err)
		}
	} else {
		name = args[0]
	}
	if err := printNotices(name, out); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func printNotices(name string, out io.Writer) error {
	r, err := zip.OpenReader(name)
	if err != nil {
		return fmt.Errorf("cannot read embedded notice archive: %w", err)
	}
	defer r.Close()
	var notice *zip.File
	for _, f := range r.File {
		if f.Name == cosmonotices.Path {
			if notice != nil {
				return errors.New("duplicate embedded license notices")
			}
			notice = f
		}
	}
	if notice == nil {
		return errors.New("no embedded license notices (this may be an older executable)")
	}
	// Bound decompression when inspecting an arbitrary, possibly malformed file.
	const maxNotices = 32 << 20
	if notice.UncompressedSize64 == 0 || notice.UncompressedSize64 > maxNotices {
		return errors.New("invalid embedded license notice size")
	}
	f, err := notice.Open()
	if err != nil {
		return fmt.Errorf("opening embedded notices: %w", err)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxNotices+1))
	closeErr := f.Close()
	if err != nil {
		return fmt.Errorf("reading embedded notices: %w", err)
	}
	if closeErr != nil {
		return closeErr
	}
	if len(data) > maxNotices || !utf8.Valid(data) {
		return errors.New("invalid embedded license notice text")
	}
	_, err = out.Write(data)
	return err
}
