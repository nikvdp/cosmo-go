// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package net

import (
	"internal/syscall/unix"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	ifTypeEthernet     = 6
	ifTypeTokenRing    = 9
	ifTypePPP          = 23
	ifTypeLoopback     = 24
	ifTypeATM          = 37
	ifTypeIEEE80211    = 71
	ifTypeTunnel       = 131
	ifTypeIEEE1394     = 144
	ifOperStatusUp     = 1
	maxAdapterAddrSize = 8
)

type adapterSocketAddress struct {
	addr *syscall.RawSockaddrAny
	len  int32
	_    uint32
}

type adapterUnicastAddress struct {
	length, flags                    uint32
	next                             *adapterUnicastAddress
	address                          adapterSocketAddress
	prefixOrigin, suffixOrigin       uint32
	dadState                         uint32
	validLifetime, preferredLifetime uint32
	leaseLifetime                    uint32
	onLinkPrefixLength               uint8
}

type adapterMulticastAddress struct {
	length, flags uint32
	next          *adapterMulticastAddress
	address       adapterSocketAddress
}

type adapterAddress struct {
	length, ifIndex uint32
	next            *adapterAddress
	adapterName     *byte
	firstUnicast    *adapterUnicastAddress
	firstAnycast    unsafe.Pointer
	firstMulticast  *adapterMulticastAddress
	firstDNS        unsafe.Pointer
	dnsSuffix       *uint16
	description     *uint16
	friendlyName    *uint16
	physicalAddress [maxAdapterAddrSize]byte
	physicalLen     uint32
	flags, mtu      uint32
	ifType          uint32
	operStatus      uint32
	ipv6IfIndex     uint32
	zoneIndices     [16]uint32
}

func utf16String(p *uint16) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), uintptr(n)*2)) != 0 {
		n++
	}
	return string(utf16.Decode(unsafe.Slice(p, n)))
}

func readWindowsInterfaces() (*hostInterfaces, error) {
	buf, err := unix.WindowsAdapterAddresses()
	if err != nil {
		return nil, err
	}
	hi := new(hostInterfaces)
	for aa := (*adapterAddress)(unsafe.Pointer(&buf[0])); aa != nil; aa = aa.next {
		index := aa.ifIndex
		if index == 0 {
			index = aa.ipv6IfIndex
		}
		if index == 0 {
			continue
		}
		ifi := Interface{Index: int(index), Name: utf16String(aa.friendlyName)}
		if aa.operStatus == ifOperStatusUp {
			ifi.Flags |= FlagUp | FlagRunning
		}
		switch aa.ifType {
		case ifTypeEthernet, ifTypeTokenRing, ifTypeIEEE80211, ifTypeIEEE1394:
			ifi.Flags |= FlagBroadcast | FlagMulticast
		case ifTypePPP, ifTypeTunnel:
			ifi.Flags |= FlagPointToPoint | FlagMulticast
		case ifTypeLoopback:
			ifi.Flags |= FlagLoopback | FlagMulticast
		case ifTypeATM:
			ifi.Flags |= FlagBroadcast | FlagPointToPoint | FlagMulticast
		}
		if aa.mtu == ^uint32(0) {
			ifi.MTU = -1
		} else {
			ifi.MTU = int(aa.mtu)
		}
		if aa.physicalLen > 0 && aa.physicalLen <= maxAdapterAddrSize {
			ifi.HardwareAddr = append(HardwareAddr(nil), aa.physicalAddress[:aa.physicalLen]...)
		}
		hi.ift = append(hi.ift, ifi)
		for ua := aa.firstUnicast; ua != nil; ua = ua.next {
			if ua.address.addr == nil {
				continue
			}
			family := ua.address.addr.Addr.Family
			var ip IP
			bits := 0
			switch family {
			case syscall.AF_INET:
				sa := (*syscall.RawSockaddrInet4)(unsafe.Pointer(ua.address.addr))
				ip = IPv4(sa.Addr[0], sa.Addr[1], sa.Addr[2], sa.Addr[3])
				bits = 8 * IPv4len
			case uint16(unix.HostAFINET6()):
				sa := (*syscall.RawSockaddrInet6)(unsafe.Pointer(ua.address.addr))
				ip = append(IP(nil), sa.Addr[:]...)
				bits = 8 * IPv6len
			}
			if ip != nil && int(ua.onLinkPrefixLength) <= bits {
				hi.addrs = append(hi.addrs, hostInterfaceAddr{ifi.Name, &IPNet{IP: ip, Mask: CIDRMask(int(ua.onLinkPrefixLength), bits)}})
			}
		}
	}
	return hi, nil
}

func windowsMulticastAddrs(ifi *Interface) []Addr {
	buf, err := unix.WindowsAdapterAddresses()
	if err != nil {
		return nil
	}
	var ifat []Addr
	for aa := (*adapterAddress)(unsafe.Pointer(&buf[0])); aa != nil; aa = aa.next {
		index := aa.ifIndex
		if index == 0 {
			index = aa.ipv6IfIndex
		}
		if ifi != nil && ifi.Index != int(index) {
			continue
		}
		for ma := aa.firstMulticast; ma != nil; ma = ma.next {
			if ma.address.addr == nil {
				continue
			}
			var ip IP
			switch ma.address.addr.Addr.Family {
			case syscall.AF_INET:
				sa := (*syscall.RawSockaddrInet4)(unsafe.Pointer(ma.address.addr))
				ip = IPv4(sa.Addr[0], sa.Addr[1], sa.Addr[2], sa.Addr[3])
			case uint16(unix.HostAFINET6()):
				sa := (*syscall.RawSockaddrInet6)(unsafe.Pointer(ma.address.addr))
				ip = append(IP(nil), sa.Addr[:]...)
			}
			if ip != nil {
				ifat = append(ifat, &IPAddr{IP: ip})
			}
		}
	}
	return ifat
}
