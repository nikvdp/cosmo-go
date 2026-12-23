// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objfile

import (
	"archive/zip"
	"bytes"
	"debug/dwarf"
	"debug/elf"
	"debug/gosym"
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
	r      io.ReaderAt
	data   []byte
	goArch string
	loads  []cosmoLoad
}

type cosmoLoad struct {
	off, vaddr, filesz, memsz uint64
	executable                 bool
}

func openCosmo(r io.ReaderAt) (rawFile, error) {
	s, ok := r.(interface{ Stat() (os.FileInfo, error) })
	loads, arch, ok := cosmoAPELoads(r)
	if !ok {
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
	symArch := ""
	hasCosmoMarker := false
	for _, f := range zr.File {
		switch f.Name {
		case ".cosmo":
			hasCosmoMarker = true
		case ".symtab.amd64":
			symtab, symArch = f, "amd64"
		case ".symtab.arm64":
			symtab, symArch = f, "arm64"
		}
	}
	if !hasCosmoMarker || symtab == nil {
		return nil, errors.New("Cosmopolitan symbol table not found")
	}
	if symArch != arch {
		return nil, errors.New("Cosmopolitan symbol table architecture mismatch")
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
	return &cosmoFile{r: r, data: data, goArch: arch, loads: loads}, nil
}

func cosmoAPELoads(r io.ReaderAt) ([]cosmoLoad, string, bool) {
	const scanSize = 1 << 20
	buf := make([]byte, scanSize)
	n, err := r.ReadAt(buf, 0)
	if err != nil && err != io.EOF {
		return nil, "", false
	}
	buf = buf[:n]
	if !bytes.HasPrefix(buf, []byte(cosmoAPEMagic)) {
		return nil, "", false
	}
	for len(buf) >= 64 {
		i := bytes.Index(buf, []byte("\x7fELF"))
		if i < 0 || i+64 > len(buf) {
			return nil, "", false
		}
		h := buf[i:]
		machine := elf.Machine(binary.LittleEndian.Uint16(h[18:20]))
		phoff := binary.LittleEndian.Uint64(h[32:40])
		phentsize := binary.LittleEndian.Uint16(h[54:56])
		phnum := binary.LittleEndian.Uint16(h[56:58])
		var arch string
		switch machine {
		case elf.EM_X86_64:
			arch = "amd64"
		case elf.EM_AARCH64:
			arch = "arm64"
		}
		if h[4] == byte(elf.ELFCLASS64) && h[5] == byte(elf.ELFDATA2LSB) &&
			elf.Type(binary.LittleEndian.Uint16(h[16:18])) == elf.ET_EXEC && arch != "" &&
			phoff >= 64 && phentsize == 56 && phnum > 0 && phnum <= 128 &&
			phoff+uint64(phentsize)*uint64(phnum) <= uint64(len(h)) {
			loads := make([]cosmoLoad, 0, phnum)
			for j := uint16(0); j < phnum; j++ {
				p := h[phoff+uint64(j)*uint64(phentsize):]
				if elf.ProgType(binary.LittleEndian.Uint32(p)) != elf.PT_LOAD {
					continue
				}
				load := cosmoLoad{
					off:        binary.LittleEndian.Uint64(p[8:]),
					vaddr:      binary.LittleEndian.Uint64(p[16:]),
					filesz:     binary.LittleEndian.Uint64(p[32:]),
					memsz:      binary.LittleEndian.Uint64(p[40:]),
					executable: binary.LittleEndian.Uint32(p[4:])&uint32(elf.PF_X) != 0,
				}
				if load.off+load.filesz < load.off || load.vaddr+load.memsz < load.vaddr {
					return nil, "", false
				}
				loads = append(loads, load)
			}
			if len(loads) > 0 {
				if arch == "amd64" {
					if peLoads, ok := cosmoPELoads(r); ok {
						loads = peLoads
					}
				}
				return loads, arch, true
			}
		}
		buf = h[4:]
	}
	return nil, "", false
}

func cosmoPELoads(r io.ReaderAt) ([]cosmoLoad, bool) {
	raw, err := openPE(r)
	if err != nil {
		return nil, false
	}
	f := raw.(*peFile)
	imageBase, err := f.imageBase()
	if err != nil {
		return nil, false
	}
	loads := make([]cosmoLoad, 0, len(f.pe.Sections))
	for _, section := range f.pe.Sections {
		if section.Size == 0 {
			continue
		}
		memsz := uint64(section.VirtualSize)
		if memsz < uint64(section.Size) {
			memsz = uint64(section.Size)
		}
		loads = append(loads, cosmoLoad{
			off:        uint64(section.Offset),
			vaddr:      imageBase + uint64(section.VirtualAddress),
			filesz:     uint64(section.Size),
			memsz:      memsz,
			executable: section.Characteristics&0x20000000 != 0,
		})
	}
	return loads, len(loads) > 0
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
	addrBase := binary.LittleEndian.Uint64(f.data[32:])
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
		addr := addrBase + uint64(x)
		code := '?'
		for _, load := range f.loads {
			if load.vaddr <= addr && addr < load.vaddr+load.memsz {
				if load.executable {
					code = 'T'
				} else {
					code = 'D'
				}
				break
			}
		}
		syms = append(syms, Sym{
			Name: string(f.data[start:end]),
			Addr: addr,
			Size: int64(y-x) + 1,
			Code: code,
		})
	}
	return syms, nil
}

func (f *cosmoFile) PCToLine(pc uint64) (string, int, *gosym.Func) {
	table, err := f.lineTable()
	if err != nil {
		return "", 0, nil
	}
	return table.PCToLine(pc)
}

func (f *cosmoFile) lineTable() (*gosym.Table, error) {
	textStart, pclntab, err := f.pcln()
	if err != nil {
		return nil, err
	}
	return gosym.NewTable(nil, gosym.NewLineTable(pclntab, textStart))
}

func (f *cosmoFile) pcln() (uint64, []byte, error) {
	const maxPCLnTabSize = 256 << 20
	for _, load := range f.loads {
		if load.filesz < 8 {
			continue
		}
		n := load.filesz
		if n > maxPCLnTabSize {
			n = maxPCLnTabSize
		}
		data := make([]byte, n)
		if _, err := f.r.ReadAt(data, int64(load.off)); err != nil {
			return 0, nil, err
		}
		for off := 0; off+8 <= len(data); off += 4 {
			if binary.LittleEndian.Uint32(data[off:]) != 0xfffffff1 || data[off+4] != 0 || data[off+5] != 0 || data[off+6] != 1 || data[off+7] != 8 {
				continue
			}
			table, err := gosym.NewTable(nil, gosym.NewLineTable(data[off:], 0))
			if err != nil || len(table.Funcs) == 0 {
				continue
			}
			if textStart, ok := f.inferTextStart(table); ok {
				return textStart, data[off:], nil
			}
		}
	}
	return 0, nil, errors.New("runtime.pclntab not found")
}

func (f *cosmoFile) inferTextStart(table *gosym.Table) (uint64, bool) {
	syms, err := f.symbols()
	if err != nil {
		return 0, false
	}
	byName := make(map[string]uint64, len(syms))
	for _, sym := range syms {
		byName[sym.Name] = sym.Addr
	}
	for _, fn := range table.Funcs {
		addr, ok := byName[fn.Name]
		if !ok {
			continue
		}
		base := addr - fn.Entry
		matches := 0
		for _, candidate := range table.Funcs {
			candidateAddr, ok := byName[candidate.Name]
			if ok && candidateAddr >= candidate.Entry && candidateAddr-candidate.Entry == base {
				matches++
				if matches == 2 {
					return base, true
				}
			}
		}
	}
	return 0, false
}

func (f *cosmoFile) text() (uint64, []byte, error) {
	for _, load := range f.loads {
		if !load.executable || load.filesz == 0 {
			continue
		}
		data := make([]byte, load.filesz)
		if _, err := f.r.ReadAt(data, int64(load.off)); err != nil {
			return 0, nil, err
		}
		return load.vaddr, data, nil
	}
	return 0, nil, errors.New("text not available in Cosmopolitan APE")
}

func (f *cosmoFile) goarch() string { return f.goArch }

func (f *cosmoFile) loadAddress() (uint64, error) {
	return binary.LittleEndian.Uint64(f.data[32:]), nil
}

func (f *cosmoFile) dwarf() (*dwarf.Data, error) {
	return nil, errors.New("DWARF not available in Cosmopolitan symbol archive")
}
