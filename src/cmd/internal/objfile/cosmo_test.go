// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objfile

import (
	"archive/zip"
	"debug/elf"
	"encoding/binary"
	"os"
	"testing"
)

func TestCosmoSymbols(t *testing.T) {
	const name = "main.main"
	const elfOffset = 128
	data := make([]byte, cosmoSymbolsHeaderSize+8+4+1+len(name)+1)
	binary.LittleEndian.PutUint32(data, cosmoSymbolsMagic)
	binary.LittleEndian.PutUint32(data[4:], cosmoSymbolsABI)
	binary.LittleEndian.PutUint64(data[8:], 1)
	binary.LittleEndian.PutUint64(data[16:], uint64(len(data)))
	binary.LittleEndian.PutUint64(data[32:], 0x1000)
	binary.LittleEndian.PutUint32(data[cosmoSymbolsHeaderSize:], 0x1234)
	binary.LittleEndian.PutUint32(data[cosmoSymbolsHeaderSize+4:], 0x1243)
	names := cosmoSymbolsHeaderSize + 8
	nameBase := names + 4
	binary.LittleEndian.PutUint32(data[64:], uint32(names))
	binary.LittleEndian.PutUint32(data[68:], uint32(nameBase))
	binary.LittleEndian.PutUint32(data[names:], 1)
	copy(data[nameBase+1:], name)

	path := t.TempDir() + "/test.com"
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	header := make([]byte, elfOffset+64+56)
	copy(header, cosmoAPEMagic)
	copy(header[elfOffset:], "\x7fELF")
	header[elfOffset+4] = byte(elf.ELFCLASS64)
	header[elfOffset+5] = byte(elf.ELFDATA2LSB)
	binary.LittleEndian.PutUint16(header[elfOffset+16:], uint16(elf.ET_EXEC))
	binary.LittleEndian.PutUint16(header[elfOffset+18:], uint16(elf.EM_X86_64))
	binary.LittleEndian.PutUint64(header[elfOffset+32:], 64)
	binary.LittleEndian.PutUint16(header[elfOffset+54:], 56)
	binary.LittleEndian.PutUint16(header[elfOffset+56:], 1)
	load := header[elfOffset+64:]
	binary.LittleEndian.PutUint32(load, uint32(elf.PT_LOAD))
	binary.LittleEndian.PutUint32(load[4:], uint32(elf.PF_R|elf.PF_X))
	binary.LittleEndian.PutUint64(load[8:], 0)
	binary.LittleEndian.PutUint64(load[16:], 0x1000)
	binary.LittleEndian.PutUint64(load[32:], uint64(len(header)))
	binary.LittleEndian.PutUint64(load[40:], uint64(len(header)))
	binary.LittleEndian.PutUint64(load[48:], 4096)
	if _, err := f.Write(header); err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create(".symtab.amd64")
	if err == nil {
		_, err = w.Write(data)
	}
	if err == nil {
		// The symbol table of the other architecture must be ignored.
		w, err = zw.Create(".symtab.arm64")
	}
	if err == nil {
		_, err = w.Write([]byte("arm64"))
	}
	if err == nil {
		_, err = zw.Create(".cosmo")
	}
	if err == nil {
		err = zw.Close()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatal(err)
	}

	obj, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer obj.Close()
	syms, err := obj.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	if len(syms) != 1 {
		t.Fatalf("got %d symbols, want 1", len(syms))
	}
	if got := syms[0]; got.Name != name || got.Addr != 0x2234 || got.Size != 16 {
		t.Fatalf("got %#v, want %s at %#x size %d", got, name, 0x2234, 16)
	}
	if got := obj.GOARCH(); got != "amd64" {
		t.Fatalf("GOARCH = %q, want amd64", got)
	}
}

func TestCosmoSymbolsRequireAPE(t *testing.T) {
	path := t.TempDir() + "/symbols.zip"
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	if _, err = zw.Create(".symtab.amd64"); err == nil {
		_, err = zw.Create(".cosmo")
	}
	if err == nil {
		err = zw.Close()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("Open accepted a ZIP asset as a Cosmopolitan executable")
	}
}
