// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objfile

import (
	"archive/zip"
	"bytes"
	"debug/dwarf"
	"debug/elf"
	"encoding/binary"
	"errors"
	"io"
	"os"
)

const (
	cosmoAPEMagic          = "MZqFpD='"
	cosmoSymbolsMagic      = 0x544d5953 // SYMT
	cosmoSymbolsABI        = 1
	cosmoSymbolsHeaderSize = 72
	maxCosmoSymbolsSize    = 256 << 20
)

type cosmoFile struct {
	data   []byte
	goArch string
}

func openCosmo(r io.ReaderAt) (rawFile, error) {
	s, ok := r.(interface{ Stat() (os.FileInfo, error) })
	if !ok || !isCosmoAPE(r) {
		return nil, errors.New("not a Cosmopolitan APE")
	}
	fi, err := s.Stat()
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(r, fi.Size())
	if err != nil {
		return nil, err
	}
	var symtab *zip.File
	var arch string
	hasCosmoMarker := false
	for _, f := range zr.File {
		switch f.Name {
		case ".cosmo":
			hasCosmoMarker = true
		case ".symtab.amd64":
			symtab, arch = f, "amd64"
		case ".symtab.arm64":
			symtab, arch = f, "arm64"
		}
	}
	if !hasCosmoMarker || symtab == nil {
		return nil, errors.New("Cosmopolitan symbol table not found")
	}
	if symtab.UncompressedSize64 > maxCosmoSymbolsSize {
		return nil, errors.New("Cosmopolitan symbol table is too large")
	}
	rc, err := symtab.Open()
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(rc, maxCosmoSymbolsSize+1))
	closeErr := rc.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if uint64(len(data)) != symtab.UncompressedSize64 {
		return nil, errors.New("corrupt Cosmopolitan symbol table")
	}
	if err := validCosmoSymbols(data); err != nil {
		return nil, err
	}
	return &cosmoFile{data: data, goArch: arch}, nil
}

func isCosmoAPE(r io.ReaderAt) bool {
	const scanSize = 1 << 20
	buf := make([]byte, scanSize)
	n, err := r.ReadAt(buf, 0)
	if err != nil && err != io.EOF {
		return false
	}
	buf = buf[:n]
	if !bytes.HasPrefix(buf, []byte(cosmoAPEMagic)) {
		return false
	}
	for len(buf) >= 64 {
		i := bytes.Index(buf, []byte("\x7fELF"))
		if i < 0 || i+64 > len(buf) {
			return false
		}
		h := buf[i:]
		machine := elf.Machine(binary.LittleEndian.Uint16(h[18:20]))
		phoff := binary.LittleEndian.Uint64(h[32:40])
		phentsize := binary.LittleEndian.Uint16(h[54:56])
		phnum := binary.LittleEndian.Uint16(h[56:58])
		if h[4] == byte(elf.ELFCLASS64) && h[5] == byte(elf.ELFDATA2LSB) &&
			elf.Type(binary.LittleEndian.Uint16(h[16:18])) == elf.ET_EXEC &&
			(machine == elf.EM_X86_64 || machine == elf.EM_AARCH64) &&
			phoff >= 64 && phentsize == 56 && phnum > 0 && phnum <= 128 &&
			phoff+uint64(phentsize)*uint64(phnum) <= uint64(len(h)) {
			return true
		}
		buf = h[4:]
	}
	return false
}

func validCosmoSymbols(data []byte) error {
	if len(data) < cosmoSymbolsHeaderSize {
		return errors.New("short Cosmopolitan symbol table")
	}
	if binary.LittleEndian.Uint32(data) != cosmoSymbolsMagic || binary.LittleEndian.Uint32(data[4:]) != cosmoSymbolsABI {
		return errors.New("invalid Cosmopolitan symbol table")
	}
	count := binary.LittleEndian.Uint64(data[8:])
	size := binary.LittleEndian.Uint64(data[16:])
	names := uint64(binary.LittleEndian.Uint32(data[64:]))
	nameBase := uint64(binary.LittleEndian.Uint32(data[68:]))
	if size != uint64(len(data)) || count > (size-cosmoSymbolsHeaderSize)/8 || names < cosmoSymbolsHeaderSize+count*8 || names > size || count > (size-names)/4 || nameBase < names+count*4 || nameBase >= size {
		return errors.New("corrupt Cosmopolitan symbol table")
	}
	return nil
}

func (f *cosmoFile) symbols() ([]Sym, error) {
	count := binary.LittleEndian.Uint64(f.data[8:])
	addrBase := binary.LittleEndian.Uint64(f.data[40:])
	names := uint64(binary.LittleEndian.Uint32(f.data[64:]))
	nameBase := uint64(binary.LittleEndian.Uint32(f.data[68:]))
	syms := make([]Sym, 0, count)
	for i := uint64(0); i < count; i++ {
		off := cosmoSymbolsHeaderSize + i*8
		x := binary.LittleEndian.Uint32(f.data[off:])
		y := binary.LittleEndian.Uint32(f.data[off+4:])
		nameOff := uint64(binary.LittleEndian.Uint32(f.data[names+i*4:]))
		start := nameBase + nameOff
		if start >= uint64(len(f.data)) || y < x {
			return nil, errors.New("corrupt Cosmopolitan symbol table")
		}
		end := start
		for end < uint64(len(f.data)) && f.data[end] != 0 {
			end++
		}
		if end == uint64(len(f.data)) {
			return nil, errors.New("corrupt Cosmopolitan symbol table")
		}
		syms = append(syms, Sym{
			Name: string(f.data[start:end]),
			Addr: addrBase + uint64(x),
			Size: int64(y-x) + 1,
			Code: '?',
		})
	}
	return syms, nil
}

func (f *cosmoFile) pcln() (uint64, []byte, error) {
	return 0, nil, errors.New("pcln table not available in Cosmopolitan symbol archive")
}

func (f *cosmoFile) text() (uint64, []byte, error) {
	return 0, nil, errors.New("text not available in Cosmopolitan symbol archive")
}

func (f *cosmoFile) goarch() string { return f.goArch }

func (f *cosmoFile) loadAddress() (uint64, error) {
	return binary.LittleEndian.Uint64(f.data[40:]), nil
}

func (f *cosmoFile) dwarf() (*dwarf.Data, error) {
	return nil, errors.New("DWARF not available in Cosmopolitan symbol archive")
}
