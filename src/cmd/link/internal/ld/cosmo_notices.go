// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"

	"cmd/internal/cosmonotices"
)

// addCosmoNotices extends apelink's ZIP32 archive, leaving the executable
// images and existing local ZIP records untouched. Only its directory moves.
func addCosmoNotices(name string) error {
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	// apelink itself limits ZIP-bearing images to less than 2 GiB.
	if st.Size() >= 1<<31 {
		return fmt.Errorf("Cosmo notice archive exceeds ZIP32 image limit")
	}
	start := st.Size()
	var directory []byte
	var count uint16
	r, err := zip.NewReader(f, st.Size())
	if err == nil {
		for _, entry := range r.File {
			if entry.Name == cosmonotices.Path {
				return fmt.Errorf("Cosmo executable already contains %s", cosmonotices.Path)
			}
		}
		// apelink writes an absolute-offset, comment-free ZIP32 directory.
		var end [22]byte
		if _, err := f.ReadAt(end[:], st.Size()-int64(len(end))); err != nil {
			return err
		}
		get := binary.LittleEndian
		count = get.Uint16(end[10:12])
		size := int64(get.Uint32(end[12:16]))
		start = int64(get.Uint32(end[16:20]))
		if get.Uint32(end[:4]) != 0x06054b50 || get.Uint16(end[4:6]) != 0 ||
			get.Uint16(end[6:8]) != 0 || get.Uint16(end[8:10]) != count ||
			get.Uint16(end[20:22]) != 0 || count >= 65534 || int(count) != len(r.File) ||
			start+size != st.Size()-int64(len(end)) {
			return fmt.Errorf("unsupported Cosmo ZIP directory")
		}
		for _, entry := range r.File {
			offset, err := entry.DataOffset()
			if err != nil {
				return err
			}
			if offset < 0 || offset > start || entry.CompressedSize64 > uint64(start-offset) {
				return fmt.Errorf("Cosmo ZIP entry %q overlaps its directory", entry.Name)
			}
		}
		directory = make([]byte, size)
		if _, err := f.ReadAt(directory, start); err != nil {
			return err
		}
	} else if err == zip.ErrFormat {
		// A stripped APE may have no ZIP at all. A damaged existing footer,
		// however, must not be silently hidden by a new empty archive.
		tail := make([]byte, min(st.Size(), 65557))
		if _, err := f.ReadAt(tail, st.Size()-int64(len(tail))); err != nil {
			return err
		}
		if bytes.Contains(tail, []byte("PK\x05\x06")) {
			return fmt.Errorf("malformed Cosmo ZIP archive: %w", err)
		}
	} else {
		return err
	}

	var compressed bytes.Buffer
	z, err := flate.NewWriter(&compressed, flate.BestCompression)
	if err != nil {
		return err
	}
	if _, err := z.Write(cosmonotices.Runtime); err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	var addition bytes.Buffer
	w := zip.NewWriter(&addition)
	w.SetOffset(start)
	h := zip.FileHeader{
		Name: cosmonotices.Path, Method: zip.Deflate,
		CRC32:              crc32.ChecksumIEEE(cosmonotices.Runtime),
		CompressedSize64:   uint64(compressed.Len()),
		UncompressedSize64: uint64(len(cosmonotices.Runtime)),
	}
	// ZIPOS needs sizes in the local header, without a trailing descriptor.
	out, err := w.CreateRaw(&h)
	if err != nil {
		return err
	}
	if _, err := compressed.WriteTo(out); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	data := addition.Bytes()
	end := data[len(data)-22:]
	put := binary.LittleEndian
	localSize := int64(put.Uint32(end[16:20])) - start
	central := data[localSize : len(data)-22]
	finalSize := start + localSize + int64(len(directory)+len(central)+len(end))
	if finalSize >= 1<<31 {
		return fmt.Errorf("Cosmo notice archive exceeds ZIP32 image limit")
	}
	put.PutUint16(end[8:10], count+1)
	put.PutUint16(end[10:12], count+1)
	put.PutUint32(end[12:16], uint32(len(directory)+len(central)))
	put.PutUint32(end[16:20], uint32(start+localSize))
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return err
	}
	for _, part := range [][]byte{data[:localSize], directory, central, end} {
		if _, err := f.Write(part); err != nil {
			return err
		}
	}
	if err := f.Truncate(finalSize); err != nil {
		return err
	}
	return f.Close()
}
