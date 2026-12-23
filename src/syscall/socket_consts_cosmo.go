// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import _ "unsafe"

//go:cgo_import_static __hostos
//go:linkname socketHostOS __hostos
var socketHostOS int32

const (
	hostLinux   = 1
	hostWindows = 4
	hostXNU     = 8
	hostOpenBSD = 16
	hostFreeBSD = 32
	hostNetBSD  = 64
)

// Cosmopolitan resolves these public C variables to the native host's values
// at process startup. Go continues to expose its fixed Linux/Cosmopolitan ABI
// constants and translates only at the libc boundary.

//go:cgo_import_static AF_INET6
//go:linkname hostAFINET6 AF_INET6
var hostAFINET6 int64

//go:cgo_import_static SOL_SOCKET
//go:linkname hostSOLSocket SOL_SOCKET
var hostSOLSocket int64

//go:cgo_import_static SOCK_CLOEXEC
//go:linkname hostSockCloexec SOCK_CLOEXEC
var hostSockCloexec int64

//go:cgo_import_static SOCK_NONBLOCK
//go:linkname hostSockNonblock SOCK_NONBLOCK
var hostSockNonblock int64

//go:cgo_import_static MSG_CTRUNC
//go:linkname hostMsgCtrunc MSG_CTRUNC
var hostMsgCtrunc int64

//go:cgo_import_static MSG_DONTROUTE
//go:linkname hostMsgDontroute MSG_DONTROUTE
var hostMsgDontroute int64

//go:cgo_import_static MSG_DONTWAIT
//go:linkname hostMsgDontwait MSG_DONTWAIT
var hostMsgDontwait int64

//go:cgo_import_static MSG_NOSIGNAL
//go:linkname hostMsgNosignal MSG_NOSIGNAL
var hostMsgNosignal int64

//go:cgo_import_static MSG_OOB
//go:linkname hostMsgOob MSG_OOB
var hostMsgOob int64

//go:cgo_import_static MSG_PEEK
//go:linkname hostMsgPeek MSG_PEEK
var hostMsgPeek int64

//go:cgo_import_static MSG_TRUNC
//go:linkname hostMsgTrunc MSG_TRUNC
var hostMsgTrunc int64

//go:cgo_import_static MSG_WAITALL
//go:linkname hostMsgWaitall MSG_WAITALL
var hostMsgWaitall int64

//go:cgo_import_static SO_ACCEPTCONN
//go:linkname hostSOAcceptconn SO_ACCEPTCONN
var hostSOAcceptconn int64

//go:cgo_import_static SO_BROADCAST
//go:linkname hostSOBroadcast SO_BROADCAST
var hostSOBroadcast int64

//go:cgo_import_static SO_ERROR
//go:linkname hostSOError SO_ERROR
var hostSOError int64

//go:cgo_import_static SO_KEEPALIVE
//go:linkname hostSOKeepalive SO_KEEPALIVE
var hostSOKeepalive int64

//go:cgo_import_static SO_LINGER
//go:linkname hostSOLinger SO_LINGER
var hostSOLinger int64

//go:cgo_import_static SO_RCVBUF
//go:linkname hostSORcvbuf SO_RCVBUF
var hostSORcvbuf int64

//go:cgo_import_static SO_RCVLOWAT
//go:linkname hostSORcvlowat SO_RCVLOWAT
var hostSORcvlowat int64

//go:cgo_import_static SO_RCVTIMEO
//go:linkname hostSORcvtimeo SO_RCVTIMEO
var hostSORcvtimeo int64

//go:cgo_import_static SO_REUSEADDR
//go:linkname hostSOReuseaddr SO_REUSEADDR
var hostSOReuseaddr int64

//go:cgo_import_static SO_REUSEPORT
//go:linkname hostSOReuseport SO_REUSEPORT
var hostSOReuseport int64

//go:cgo_import_static SO_SNDBUF
//go:linkname hostSOSndbuf SO_SNDBUF
var hostSOSndbuf int64

//go:cgo_import_static SO_SNDLOWAT
//go:linkname hostSOSndlowat SO_SNDLOWAT
var hostSOSndlowat int64

//go:cgo_import_static SO_SNDTIMEO
//go:linkname hostSOSndtimeo SO_SNDTIMEO
var hostSOSndtimeo int64

//go:cgo_import_static SO_TYPE
//go:linkname hostSOType SO_TYPE
var hostSOType int64

//go:cgo_import_static IP_TTL
//go:linkname hostIPTTL IP_TTL
var hostIPTTL int64

//go:cgo_import_static IP_MULTICAST_IF
//go:linkname hostIPMulticastIF IP_MULTICAST_IF
var hostIPMulticastIF int64

//go:cgo_import_static IP_MULTICAST_LOOP
//go:linkname hostIPMulticastLoop IP_MULTICAST_LOOP
var hostIPMulticastLoop int64

//go:cgo_import_static IP_ADD_MEMBERSHIP
//go:linkname hostIPAddMembership IP_ADD_MEMBERSHIP
var hostIPAddMembership int64

//go:cgo_import_static IP_DROP_MEMBERSHIP
//go:linkname hostIPDropMembership IP_DROP_MEMBERSHIP
var hostIPDropMembership int64

//go:cgo_import_static IPV6_V6ONLY
//go:linkname hostIPv6V6Only IPV6_V6ONLY
var hostIPv6V6Only int64

//go:cgo_import_static IPV6_JOIN_GROUP
//go:linkname hostIPv6JoinGroup IPV6_JOIN_GROUP
var hostIPv6JoinGroup int64

//go:cgo_import_static IPV6_LEAVE_GROUP
//go:linkname hostIPv6LeaveGroup IPV6_LEAVE_GROUP
var hostIPv6LeaveGroup int64

//go:cgo_import_static IPV6_MULTICAST_IF
//go:linkname hostIPv6MulticastIF IPV6_MULTICAST_IF
var hostIPv6MulticastIF int64

//go:cgo_import_static IPV6_MULTICAST_LOOP
//go:linkname hostIPv6MulticastLoop IPV6_MULTICAST_LOOP
var hostIPv6MulticastLoop int64

//go:cgo_import_static IPV6_UNICAST_HOPS
//go:linkname hostIPv6UnicastHops IPV6_UNICAST_HOPS
var hostIPv6UnicastHops int64

//go:cgo_import_static TCP_KEEPCNT
//go:linkname hostTCPKeepcnt TCP_KEEPCNT
var hostTCPKeepcnt int64

//go:cgo_import_static TCP_KEEPIDLE
//go:linkname hostTCPKeepidle TCP_KEEPIDLE
var hostTCPKeepidle int64

//go:cgo_import_static TCP_KEEPINTVL
//go:linkname hostTCPKeepintvl TCP_KEEPINTVL
var hostTCPKeepintvl int64

//go:cgo_import_static SIOCGIFCONF
//go:linkname hostSIOCGIFCONF SIOCGIFCONF
var hostSIOCGIFCONF uint64

//go:cgo_import_static SIOCGIFNETMASK
//go:linkname hostSIOCGIFNETMASK SIOCGIFNETMASK
var hostSIOCGIFNETMASK uint64

//go:cgo_import_static SIOCGIFFLAGS
//go:linkname hostSIOCGIFFLAGS SIOCGIFFLAGS
var hostSIOCGIFFLAGS uint64

//go:cgo_import_static SIOCGIFMTU
//go:linkname hostSIOCGIFMTU SIOCGIFMTU
var hostSIOCGIFMTU uint64

//go:cgo_import_static SIOCGIFINDEX
//go:linkname hostSIOCGIFINDEX SIOCGIFINDEX
var hostSIOCGIFINDEX uint64

//go:cgo_import_static SIOCGIFHWADDR
//go:linkname hostSIOCGIFHWADDR SIOCGIFHWADDR
var hostSIOCGIFHWADDR uint64

//go:cgo_import_static IFF_UP
//go:linkname hostIFFUp IFF_UP
var hostIFFUp int64

//go:cgo_import_static IFF_BROADCAST
//go:linkname hostIFFBroadcast IFF_BROADCAST
var hostIFFBroadcast int64

//go:cgo_import_static IFF_LOOPBACK
//go:linkname hostIFFLoopback IFF_LOOPBACK
var hostIFFLoopback int64

//go:cgo_import_static IFF_POINTOPOINT
//go:linkname hostIFFPointopoint IFF_POINTOPOINT
var hostIFFPointopoint int64

//go:cgo_import_static IFF_RUNNING
//go:linkname hostIFFRunning IFF_RUNNING
var hostIFFRunning int64

//go:cgo_import_static IFF_MULTICAST
//go:linkname hostIFFMulticast IFF_MULTICAST
var hostIFFMulticast int64

func socketFamilyToHost(family int) int {
	if family == AF_INET6 {
		return int(hostAFINET6)
	}
	return family
}
func socketFamilyFromHost(family uint16) uint16 {
	if family == uint16(hostAFINET6) {
		return AF_INET6
	}
	return family
}

func socketHostIsLinux() bool { return socketHostOS&hostLinux != 0 }
func socketHostIsBSD() bool {
	return socketHostOS&(hostXNU|hostOpenBSD|hostFreeBSD|hostNetBSD) != 0
}

func socketTypeToHost(typ int) int {
	host := typ & ^(SOCK_NONBLOCK | SOCK_CLOEXEC)
	if typ&SOCK_NONBLOCK != 0 {
		host |= int(hostSockNonblock)
	}
	if typ&SOCK_CLOEXEC != 0 {
		host |= int(hostSockCloexec)
	}
	return host
}

func msgFlagsToHost(flags int) int {
	table := [...]struct {
		goValue   int
		hostValue *int64
	}{
		{MSG_OOB, &hostMsgOob}, {MSG_PEEK, &hostMsgPeek},
		{MSG_DONTROUTE, &hostMsgDontroute}, {MSG_DONTWAIT, &hostMsgDontwait},
		{MSG_NOSIGNAL, &hostMsgNosignal}, {MSG_WAITALL, &hostMsgWaitall},
		{MSG_TRUNC, &hostMsgTrunc}, {MSG_CTRUNC, &hostMsgCtrunc},
	}
	out := flags & MSG_CMSG_CLOEXEC
	for _, x := range table {
		if flags&x.goValue != 0 {
			out |= int(*x.hostValue)
		}
	}
	return out
}

func msgFlagsFromHost(flags int) int {
	table := [...]struct {
		goValue   int
		hostValue *int64
	}{
		{MSG_OOB, &hostMsgOob}, {MSG_PEEK, &hostMsgPeek},
		{MSG_DONTROUTE, &hostMsgDontroute}, {MSG_DONTWAIT, &hostMsgDontwait},
		{MSG_NOSIGNAL, &hostMsgNosignal}, {MSG_WAITALL, &hostMsgWaitall},
		{MSG_TRUNC, &hostMsgTrunc}, {MSG_CTRUNC, &hostMsgCtrunc},
	}
	out := 0
	for _, x := range table {
		if v := int(*x.hostValue); v != -1 && flags&v != 0 {
			out |= x.goValue
		}
	}
	return out
}

func sockoptToHost(level, opt int) (int, int) {
	if level == SOL_SOCKET {
		level = int(hostSOLSocket)
		switch opt {
		case SO_ACCEPTCONN:
			opt = int(hostSOAcceptconn)
		case SO_BROADCAST:
			opt = int(hostSOBroadcast)
		case SO_ERROR:
			opt = int(hostSOError)
		case SO_KEEPALIVE:
			opt = int(hostSOKeepalive)
		case SO_LINGER:
			opt = int(hostSOLinger)
		case SO_RCVBUF:
			opt = int(hostSORcvbuf)
		case SO_RCVLOWAT:
			opt = int(hostSORcvlowat)
		case SO_RCVTIMEO:
			opt = int(hostSORcvtimeo)
		case SO_REUSEADDR:
			opt = int(hostSOReuseaddr)
		case SO_REUSEPORT:
			opt = int(hostSOReuseport)
		case SO_SNDBUF:
			opt = int(hostSOSndbuf)
		case SO_SNDLOWAT:
			opt = int(hostSOSndlowat)
		case SO_SNDTIMEO:
			opt = int(hostSOSndtimeo)
		case SO_TYPE:
			opt = int(hostSOType)
		}
	} else if level == IPPROTO_IP {
		switch opt {
		case IP_TTL:
			opt = int(hostIPTTL)
		case IP_MULTICAST_IF:
			opt = int(hostIPMulticastIF)
		case IP_MULTICAST_LOOP:
			opt = int(hostIPMulticastLoop)
		case IP_ADD_MEMBERSHIP:
			opt = int(hostIPAddMembership)
		case IP_DROP_MEMBERSHIP:
			opt = int(hostIPDropMembership)
		}
	} else if level == IPPROTO_IPV6 {
		switch opt {
		case IPV6_V6ONLY:
			opt = int(hostIPv6V6Only)
		case IPV6_JOIN_GROUP:
			opt = int(hostIPv6JoinGroup)
		case IPV6_LEAVE_GROUP:
			opt = int(hostIPv6LeaveGroup)
		case IPV6_MULTICAST_IF:
			opt = int(hostIPv6MulticastIF)
		case IPV6_MULTICAST_LOOP:
			opt = int(hostIPv6MulticastLoop)
		case IPV6_UNICAST_HOPS:
			opt = int(hostIPv6UnicastHops)
		}
	} else if level == IPPROTO_TCP {
		switch opt {
		case TCP_KEEPCNT:
			opt = int(hostTCPKeepcnt)
		case TCP_KEEPIDLE:
			opt = int(hostTCPKeepidle)
		case TCP_KEEPINTVL:
			opt = int(hostTCPKeepintvl)
		}
	}
	return level, opt
}

func ioctlToHost(req uintptr) uintptr {
	switch req {
	case SIOCGIFCONF:
		return uintptr(hostSIOCGIFCONF)
	case SIOCGIFNETMASK:
		return uintptr(hostSIOCGIFNETMASK)
	case SIOCGIFFLAGS:
		return uintptr(hostSIOCGIFFLAGS)
	case SIOCGIFMTU:
		return uintptr(hostSIOCGIFMTU)
	case SIOCGIFINDEX:
		return uintptr(hostSIOCGIFINDEX)
	case SIOCGIFHWADDR:
		return uintptr(hostSIOCGIFHWADDR)
	}
	return req
}

//go:linkname ifFlagsFromHost

func ifFlagsFromHost(flags uint32) uint32 {
	var out uint32
	for _, x := range [...]struct {
		goValue   uint32
		hostValue *int64
	}{
		{IFF_UP, &hostIFFUp}, {IFF_BROADCAST, &hostIFFBroadcast},
		{IFF_LOOPBACK, &hostIFFLoopback}, {IFF_POINTOPOINT, &hostIFFPointopoint},
		{IFF_RUNNING, &hostIFFRunning}, {IFF_MULTICAST, &hostIFFMulticast},
	} {
		if v := uint32(*x.hostValue); v != ^uint32(0) && flags&v != 0 {
			out |= x.goValue
		}
	}
	return out
}
