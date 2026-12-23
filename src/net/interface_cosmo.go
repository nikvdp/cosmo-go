// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"internal/poll"
	"internal/strconv"
	"internal/syscall/unix"
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// An ifreq is libc's struct ifreq, which has the same layout on every host.
type ifreq struct {
	Name [16]byte
	Ifru [24]byte
}

// An ifconf is libc's struct ifconf.
type ifconf struct {
	Len int32
	_   int32
	Req *ifreq
}

// hostInterfaces holds what the interface ioctls report.
type hostInterfaces struct {
	ift   []Interface
	addrs []hostInterfaceAddr
}

type hostInterfaceAddr struct {
	name string // interface name
	addr *IPNet
}

// interfaceMu serializes the interface ioctls. On Windows, libc keeps
// the adapter list in a global that SIOCGIFCONF frees and rebuilds.
var interfaceMu sync.Mutex

// readHostInterfaces lists the interfaces that have an IP address.
//
// SIOCGIFCONF reports only IPv4 addresses, on every host.
// IPv6 addresses come from procfs, so only Linux provides them.
func readHostInterfaces() (*hostInterfaces, error) {
	host := unix.HostOS()
	if host&unix.HostWindows != 0 {
		return readWindowsInterfaces()
	}
	interfaceMu.Lock()
	defer interfaceMu.Unlock()

	hi := new(hostInterfaces)
	if host&(unix.HostXNU|unix.HostOpenBSD|unix.HostFreeBSD|unix.HostNetBSD) != 0 {
		ift, err := readBSDInterfaces()
		if err != nil {
			return nil, err
		}
		hi.ift = ift
	}
	s, err := sysSocket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return nil, err
	}
	defer poll.CloseFunc(s)

	reqs, err := ifreqs(s)
	if err != nil {
		return nil, err
	}
	for _, ifr := range reqs {
		if *(*uint16)(unsafe.Pointer(&ifr.Ifru)) != syscall.AF_INET {
			continue
		}
		name := hi.add(s, ifr)
		ip := IPv4(ifr.Ifru[4], ifr.Ifru[5], ifr.Ifru[6], ifr.Ifru[7])
		// The request still holds the address, which Linux uses
		// to choose among several on the same interface.
		if err := unix.Ioctl(s, syscall.SIOCGIFNETMASK, unsafe.Pointer(&ifr)); err != nil {
			return nil, os.NewSyscallError("ioctl", err)
		}
		mask := IPv4Mask(ifr.Ifru[4], ifr.Ifru[5], ifr.Ifru[6], ifr.Ifru[7])
		hi.addrs = append(hi.addrs, hostInterfaceAddr{name, &IPNet{IP: ip, Mask: mask}})
	}
	hi.addProcIPv6(s, "/proc/net/if_inet6")
	return hi, nil
}

// ifreqs returns the result of SIOCGIFCONF.
func ifreqs(s int) ([]ifreq, error) {
	// On BSD hosts libc does not check the length of the buffer.
	// It converts at most 15000 bytes of records that are each at
	// least 32 bytes long, so 512 entries are always enough there.
	for n := 512; ; n *= 2 {
		buf := make([]ifreq, n)
		size := n * int(unsafe.Sizeof(ifreq{}))
		ifc := ifconf{Len: int32(size), Req: &buf[0]}
		err := unix.Ioctl(s, syscall.SIOCGIFCONF, unsafe.Pointer(&ifc))
		runtime.KeepAlive(buf)
		if err != nil {
			return nil, os.NewSyscallError("ioctl", err)
		}
		// A full buffer may mean that the list was truncated.
		if got := int(ifc.Len) / int(unsafe.Sizeof(ifreq{})); got < n-1 {
			return buf[:got], nil
		}
	}
}

// add records the interface that ifr names, unless it is already known,
// and returns the interface's name.
func interfaceIoctl(s int, ifr ifreq, req int) (ifru [24]byte, ok bool) {
	r := ifreq{Name: ifr.Name}
	err := unix.Ioctl(s, req, unsafe.Pointer(&r))
	return r.Ifru, err == nil
}

func (hi *hostInterfaces) add(s int, ifr ifreq) string {
	name := string(ifr.Name[:])
	for i := range len(name) {
		// On Linux an address label such as "eth0:1" may
		// take the place of the interface name.
		if name[i] == 0 || name[i] == ':' {
			name = name[:i]
			break
		}
	}
	for i := range hi.ift {
		if hi.ift[i].Name == name {
			if hi.ift[i].Flags == 0 {
				if v, ok := interfaceIoctl(s, ifr, syscall.SIOCGIFFLAGS); ok {
					hi.ift[i].Flags = linkFlags(unix.IfFlagsFromHost(uint32(*(*uint16)(unsafe.Pointer(&v)))))
				}
			}
			return name
		}
	}

	ifi := Interface{Name: name}
	get := func(req int) (ifru [24]byte, ok bool) {
		return interfaceIoctl(s, ifr, req)
	}
	// No host is known to support all of these,
	// so leave the fields that are not available as zero.
	if v, ok := get(syscall.SIOCGIFFLAGS); ok {
		ifi.Flags = linkFlags(unix.IfFlagsFromHost(uint32(*(*uint16)(unsafe.Pointer(&v)))))
	}
	if v, ok := get(syscall.SIOCGIFMTU); ok {
		ifi.MTU = int(*(*int32)(unsafe.Pointer(&v)))
	}
	if v, ok := get(syscall.SIOCGIFINDEX); ok {
		ifi.Index = int(*(*int32)(unsafe.Pointer(&v)))
	}
	if v, ok := get(syscall.SIOCGIFHWADDR); ok {
		const sysARPHRD_ETHER = 1 // see linux/if_arp.h
		if *(*uint16)(unsafe.Pointer(&v)) == sysARPHRD_ETHER {
			ifi.HardwareAddr = HardwareAddr(v[2:8:8])
		}
	}
	hi.ift = append(hi.ift, ifi)
	return name
}

// addProcIPv6 records the IPv6 addresses listed in the named file,
// which has the format of Linux's /proc/net/if_inet6.
// Not having the file is not an error.
func (hi *hostInterfaces) addProcIPv6(s int, file string) {
	fd, err := open(file)
	if err != nil {
		return
	}
	defer fd.close()
	for line, ok := fd.readLine(); ok; line, ok = fd.readLine() {
		// Address, index, prefix length, scope, flags, name.
		// The numbers are in hexadecimal.
		f := getFields(line)
		if len(f) != 6 || len(f[0]) != 2*IPv6len || len(f[5]) >= len(ifreq{}.Name) {
			continue
		}
		ip := make(IP, IPv6len)
		valid := true
		for i := range ip {
			b, ok := xtoi2(f[0][2*i:2*i+2], 0)
			ip[i] = b
			valid = valid && ok
		}
		ones, err := strconv.ParseUint(f[2], 16, 8)
		if !valid || err != nil || ones > 8*IPv6len {
			continue
		}
		var ifr ifreq
		copy(ifr.Name[:], f[5])
		name := hi.add(s, ifr)
		mask := CIDRMask(int(ones), 8*IPv6len)
		hi.addrs = append(hi.addrs, hostInterfaceAddr{name, &IPNet{IP: ip, Mask: mask}})
	}
}

// If the ifindex is zero, interfaceTable returns mappings of all
// network interfaces. Otherwise it returns a mapping of a specific
// interface.
//
// Only Linux and FreeBSD hosts report interface indexes.
// Elsewhere Index is zero and lookups by index find nothing.
func interfaceTable(ifindex int) ([]Interface, error) {
	hi, err := readHostInterfaces()
	if err != nil {
		return nil, err
	}
	if ifindex == 0 {
		return hi.ift, nil
	}
	for _, ifi := range hi.ift {
		if ifi.Index == ifindex {
			return []Interface{ifi}, nil
		}
	}
	return nil, nil
}

func linkFlags(rawFlags uint32) Flags {
	var f Flags
	if rawFlags&syscall.IFF_UP != 0 {
		f |= FlagUp
	}
	if rawFlags&syscall.IFF_RUNNING != 0 {
		f |= FlagRunning
	}
	if rawFlags&syscall.IFF_BROADCAST != 0 {
		f |= FlagBroadcast
	}
	if rawFlags&syscall.IFF_LOOPBACK != 0 {
		f |= FlagLoopback
	}
	if rawFlags&syscall.IFF_POINTOPOINT != 0 {
		f |= FlagPointToPoint
	}
	if rawFlags&syscall.IFF_MULTICAST != 0 {
		f |= FlagMulticast
	}
	return f
}

// If the ifi is nil, interfaceAddrTable returns addresses for all
// network interfaces. Otherwise it returns addresses for a specific
// interface.
func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	hi, err := readHostInterfaces()
	if err != nil {
		return nil, err
	}
	var ifat []Addr
	for _, a := range hi.addrs {
		// Compare names because the index may not be known.
		if ifi == nil || ifi.Name == a.name {
			ifat = append(ifat, a.addr)
		}
	}
	return ifat, nil
}

// interfaceMulticastAddrTable returns addresses for a specific interface.
func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	switch host := unix.HostOS(); {
	case host&unix.HostWindows != 0:
		return windowsMulticastAddrs(ifi), nil
	case host&unix.HostLinux != 0:
		return append(parseProcNetIGMP("/proc/net/igmp", ifi), parseProcNetIGMP6("/proc/net/igmp6", ifi)...), nil
	}
	// OpenBSD and NetBSD do not expose multicast route clones through
	// their routing MIBs. XNU and FreeBSD need host routing-message parsing.
	return nil, nil
}

func parseProcNetIGMP(path string, ifi *Interface) []Addr {
	fd, err := open(path)
	if err != nil {
		return nil
	}
	defer fd.close()
	var ifmat []Addr
	var name string
	fd.readLine()
	b := make([]byte, IPv4len)
	for l, ok := fd.readLine(); ok; l, ok = fd.readLine() {
		f := splitAtBytes(l, " :\r\t\n")
		if len(f) < 4 {
			continue
		}
		switch {
		case l[0] != ' ' && l[0] != '\t':
			name = f[1]
		case len(f[0]) == 8 && (ifi == nil || name == ifi.Name):
			for i := 0; i+1 < len(f[0]); i += 2 {
				b[i/2], _ = xtoi2(f[0][i:i+2], 0)
			}
			i := *(*uint32)(unsafe.Pointer(&b[0]))
			ifmat = append(ifmat, &IPAddr{IP: IPv4(byte(i>>24), byte(i>>16), byte(i>>8), byte(i))})
		}
	}
	return ifmat
}

func parseProcNetIGMP6(path string, ifi *Interface) []Addr {
	fd, err := open(path)
	if err != nil {
		return nil
	}
	defer fd.close()
	var ifmat []Addr
	b := make(IP, IPv6len)
	for l, ok := fd.readLine(); ok; l, ok = fd.readLine() {
		f := splitAtBytes(l, " \r\t\n")
		if len(f) < 6 || ifi != nil && f[1] != ifi.Name {
			continue
		}
		for i := 0; i+1 < len(f[2]); i += 2 {
			b[i/2], _ = xtoi2(f[2][i:i+2], 0)
		}
		ifmat = append(ifmat, &IPAddr{IP: append(IP(nil), b...)})
	}
	return ifmat
}
