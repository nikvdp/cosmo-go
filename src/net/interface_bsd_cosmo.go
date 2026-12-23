// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package net

import (
	"internal/byteorder"
	"internal/syscall/unix"
)

type routeInterface struct {
	index int
	mtu   int
	name  string
	addr  HardwareAddr
	flags uint32
}

func readBSDInterfaces() ([]Interface, error) {
	buf, err := unix.RouteRIB()
	if err != nil {
		return nil, err
	}
	host := unix.HostOS()
	var version, ifinfo byte = 5, 0xe
	bodyOff := 0
	indexOff, flagsOff, mtuOff := 12, 8, 24
	switch {
	case host&unix.HostXNU != 0:
		bodyOff = 0x70
	case host&unix.HostFreeBSD != 0:
		bodyOff = 0xa8
	case host&unix.HostNetBSD != 0:
		version, ifinfo = 4, 0x14
		bodyOff = 0x98
	case host&unix.HostOpenBSD != 0:
		indexOff, flagsOff, mtuOff = 6, 16, 28
	default:
		return nil, nil
	}
	var ift []Interface
	for len(buf) >= 4 {
		n := int(byteorder.LEUint16(buf[:2]))
		if n < 4 || n > len(buf) {
			break
		}
		msg := buf[:n]
		buf = buf[n:]
		if msg[2] != version || msg[3] != ifinfo {
			continue
		}
		bo := bodyOff
		if host&unix.HostOpenBSD != 0 {
			if len(msg) < 6 {
				continue
			}
			bo = int(byteorder.LEUint16(msg[4:6]))
		}
		if bo < 0 || bo+8 > len(msg) || indexOff+2 > len(msg) || flagsOff+4 > len(msg) || mtuOff+4 > len(msg) {
			continue
		}
		link := msg[bo:]
		nameLen, addrLen := int(link[5]), int(link[6])
		if link[1] != 18 || nameLen == 0 || 8+nameLen+addrLen > len(link) {
			continue
		}
		r := routeInterface{
			index: int(byteorder.LEUint16(msg[indexOff : indexOff+2])),
			mtu:   int(byteorder.LEUint32(msg[mtuOff : mtuOff+4])),
			name:  string(link[8 : 8+nameLen]),
			flags: unix.IfFlagsFromHost(byteorder.LEUint32(msg[flagsOff : flagsOff+4])),
		}
		if r.index <= 0 {
			continue
		}
		if addrLen > 0 {
			r.addr = append(HardwareAddr(nil), link[8+nameLen:8+nameLen+addrLen]...)
		}
		ift = append(ift, Interface{Index: r.index, MTU: r.mtu, Name: r.name, HardwareAddr: r.addr, Flags: linkFlags(r.flags)})
	}
	return ift, nil
}
