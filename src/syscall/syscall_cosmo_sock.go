// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"unsafe"
)

//sys socketHost(domain int, typ int, proto int) (fd int, err error) = socket
//sys socketpairHost(domain int, typ int, proto int, fd *[2]int32) (err error) = socketpair
//sys bindHost(fd int, addr unsafe.Pointer, addrlen _Socklen) (err error) = bind
//sys connectHost(fd int, addr unsafe.Pointer, addrlen _Socklen) (err error) = connect
//sys listenHost(fd int, backlog int) (err error) = listen
//sys accept4Host(fd int, rsa *RawSockaddrAny, addrlen *_Socklen, flags int) (nfd int, err error) = accept4
//sys getsockoptHost(fd int, level int, opt int, val unsafe.Pointer, vallen *_Socklen) (err error) = getsockopt
//sys setsockoptHost(fd int, level int, opt int, val unsafe.Pointer, vallen uintptr) (err error) = setsockopt
//sys recvfromHost(fd int, p []byte, flags int, from *RawSockaddrAny, fromlen *_Socklen) (n int, err error) = recvfrom
//sys sendtoHost(fd int, p []byte, flags int, to unsafe.Pointer, addrlen _Socklen) (n int, err error) = sendto
//sys shutdownHost(fd int, how int) (err error) = shutdown
//sys recvmsgHost(fd int, msg *Msghdr, flags int) (n int, err error) = recvmsg
//sys sendmsgHost(fd int, msg *Msghdr, flags int) (n int, err error) = sendmsg
//sys getpeernameHost(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error) = getpeername
//sys getsocknameHost(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error) = getsockname
//sys ioctlHost(fd int, req uintptr, arg unsafe.Pointer) (err error) = ioctl

// Cosmopolitan's public name wrappers normalize AF_UNIX lengths using
// strlen, which makes an unnamed address indistinguishable from an empty
// Linux abstract address. Use the raw host calls on Linux so callers retain
// the kernel's actual sockaddr length.
//
//go:cgo_import_static __sys_getpeername
func libc___sys_getpeername_trampoline()

//go:cgo_import_static __sys_getsockname
func libc___sys_getsockname_trampoline()

func rawSocketName(fn uintptr, fd int, rsa *RawSockaddrAny, addrlen *_Socklen) error {
	_, _, errno := syscall(fn, uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(addrlen)))
	if errno != 0 {
		return errnoErr(errno)
	}
	return nil
}

func (sa *SockaddrInet4) sockaddr() (unsafe.Pointer, _Socklen, error) {
	if sa.Port < 0 || sa.Port > 0xffff {
		return nil, 0, EINVAL
	}
	sa.raw.Family = AF_INET
	p := (*[2]byte)(unsafe.Pointer(&sa.raw.Port))
	p[0], p[1] = byte(sa.Port>>8), byte(sa.Port)
	sa.raw.Addr = sa.Addr
	return unsafe.Pointer(&sa.raw), SizeofSockaddrInet4, nil
}

func (sa *SockaddrInet6) sockaddr() (unsafe.Pointer, _Socklen, error) {
	if sa.Port < 0 || sa.Port > 0xffff {
		return nil, 0, EINVAL
	}
	sa.raw.Family = uint16(socketFamilyToHost(AF_INET6))
	p := (*[2]byte)(unsafe.Pointer(&sa.raw.Port))
	p[0], p[1] = byte(sa.Port>>8), byte(sa.Port)
	sa.raw.Scope_id = sa.ZoneId
	sa.raw.Addr = sa.Addr
	return unsafe.Pointer(&sa.raw), SizeofSockaddrInet6, nil
}

func (sa *SockaddrUnix) sockaddr() (unsafe.Pointer, _Socklen, error) {
	n := len(sa.Name)
	if n == 0 || n >= len(sa.raw.Path) {
		return nil, 0, EINVAL
	}
	if sa.Name[0] == '@' || sa.Name[0] == 0 {
		if !socketHostIsLinux() {
			return nil, 0, EINVAL
		}
		sa.raw.Path[0] = 0
	} else {
		sa.raw.Path[0] = int8(sa.Name[0])
	}
	for i := 1; i < n; i++ {
		sa.raw.Path[i] = int8(sa.Name[i])
	}
	sa.raw.Family = AF_UNIX
	// Libcosmo requires at least sizeof(struct sockaddr), then uses the NUL
	// terminator to determine the portable AF_UNIX length.
	return unsafe.Pointer(&sa.raw), SizeofSockaddrUnix, nil
}

func anyToSockaddr(rsa *RawSockaddrAny) (Sockaddr, error) {
	return anyToSockaddrLen(rsa, SizeofSockaddrAny)
}

func anyToSockaddrLen(rsa *RawSockaddrAny, addrlen _Socklen) (Sockaddr, error) {
	family := socketFamilyFromHost(rsa.Addr.Family)
	switch family {
	case AF_UNIX:
		pp := (*RawSockaddrUnix)(unsafe.Pointer(rsa))
		sa := new(SockaddrUnix)
		pathlen := int(addrlen) - int(unsafe.Offsetof(pp.Path))
		if pathlen <= 0 {
			return sa, nil
		}
		if pathlen > len(pp.Path) {
			pathlen = len(pp.Path)
		}
		if pp.Path[0] == 0 {
			if !socketHostIsLinux() {
				return sa, nil
			}
			sa.Name = "@"
			for n := 1; n < pathlen && pp.Path[n] != 0; n++ {
				sa.Name += string(byte(pp.Path[n]))
			}
			return sa, nil
		}
		n := 0
		for n < pathlen && pp.Path[n] != 0 {
			n++
		}
		sa.Name = string(unsafe.Slice((*byte)(unsafe.Pointer(&pp.Path[0])), n))
		return sa, nil
	case AF_INET:
		pp := (*RawSockaddrInet4)(unsafe.Pointer(rsa))
		p := (*[2]byte)(unsafe.Pointer(&pp.Port))
		return &SockaddrInet4{Port: int(p[0])<<8 | int(p[1]), Addr: pp.Addr}, nil
	case AF_INET6:
		pp := (*RawSockaddrInet6)(unsafe.Pointer(rsa))
		p := (*[2]byte)(unsafe.Pointer(&pp.Port))
		return &SockaddrInet6{Port: int(p[0])<<8 | int(p[1]), ZoneId: pp.Scope_id, Addr: pp.Addr}, nil
	}
	return nil, EAFNOSUPPORT
}

func cmsgAlignOf(salen int) int { return (salen + sizeofPtr - 1) & ^(sizeofPtr - 1) }

func recvmsgRaw(fd int, p, oob []byte, flags int, rsa *RawSockaddrAny) (n, oobn, recvflags int, err error) {
	var msg Msghdr
	msg.Name = (*byte)(unsafe.Pointer(rsa))
	msg.Namelen = SizeofSockaddrAny
	var iov Iovec
	// libcosmo's BSD recvmsg veneer needs a family in msg_name before it
	// can translate the Linux-shaped output buffer. Query into a separate
	// object and seed only the family, leaving the caller's output untouched.
	if socketHostIsBSD() && rsa != nil {
		var local RawSockaddrAny
		localLen := _Socklen(SizeofSockaddrAny)
		if err = getsocknameHost(fd, &local, &localLen); err != nil {
			return
		}
		rsa.Addr.Family = local.Addr.Family
	}
	if len(p) > 0 {
		iov.Base = &p[0]
		iov.SetLen(len(p))
	}
	var dummy byte
	if len(oob) > 0 && socketHostOS&hostWindows != 0 {
		return 0, 0, 0, EOPNOTSUPP
	}
	var hostOOB []byte
	if len(oob) > 0 {
		if len(p) == 0 {
			iov.Base = &dummy
			iov.SetLen(1)
		}
		hostOOB = oob
		if socketHostIsBSD() {
			hostOOB = make([]byte, len(oob))
		}
		msg.Control = &hostOOB[0]
		msg.SetControllen(len(hostOOB))
	}
	msg.Iov, msg.Iovlen = &iov, 1
	cloexec := flags&MSG_CMSG_CLOEXEC != 0
	hostFlags := msgFlagsToHost(flags)
	if socketHostIsBSD() {
		hostFlags = msgFlagsToHost(flags &^ MSG_CMSG_CLOEXEC)
	}
	n, err = recvmsgHost(fd, &msg, hostFlags)
	if hostIsWindows() && err == EMSGSIZE {
		return int(cosmoRecvCapacity(&msg)), 0, MSG_TRUNC, nil
	}
	if err != nil {
		return
	}
	recvflags = msgFlagsFromHost(int(msg.Flags))
	if len(oob) > 0 {
		if msg.Controllen > uint64(len(hostOOB)) {
			msg.Controllen = uint64(len(hostOOB))
			recvflags |= MSG_CTRUNC
		}
		if socketHostIsBSD() {
			hostOOBN, hostExtra, convErr := cmsgFromHost(oob, hostOOB[:msg.Controllen], cloexec)
			oobn = hostOOBN
			recvflags |= hostExtra
			if convErr != nil {
				err = convErr
			}
		} else {
			oobn = int(msg.Controllen)
		}
	}
	return
}

func sendmsgN(fd int, p, oob []byte, ptr unsafe.Pointer, salen _Socklen, flags int) (n int, err error) {
	if len(oob) > 0 && socketHostOS&hostWindows != 0 {
		return 0, EOPNOTSUPP
	}
	var msg Msghdr
	msg.Name, msg.Namelen = (*byte)(ptr), uint32(salen)
	var iov Iovec
	if len(p) > 0 {
		iov.Base = &p[0]
		iov.SetLen(len(p))
	}
	var dummy byte
	if len(oob) > 0 {
		if len(p) == 0 {
			iov.Base = &dummy
			iov.SetLen(1)
		}
		hostOOB, convErr := cmsgToHost(oob)
		if convErr != nil {
			return 0, convErr
		}
		msg.Control = &hostOOB[0]
		msg.SetControllen(len(hostOOB))
	}
	msg.Iov, msg.Iovlen = &iov, 1
	n, err = sendmsgHost(fd, &msg, msgFlagsToHost(flags))
	if err == nil && len(oob) > 0 && len(p) == 0 {
		n = 0
	}
	return
}

func bind(fd int, addr unsafe.Pointer, n _Socklen) error         { return bindHost(fd, addr, n) }
func connect(fd int, addr unsafe.Pointer, n _Socklen) error      { return connectHost(fd, addr, n) }
func getpeername(fd int, rsa *RawSockaddrAny, n *_Socklen) error {
	if socketHostIsLinux() {
		return rawSocketName(abi.FuncPCABI0(libc___sys_getpeername_trampoline), fd, rsa, n)
	}
	return getpeernameHost(fd, rsa, n)
}
func getsockname(fd int, rsa *RawSockaddrAny, n *_Socklen) error {
	if socketHostIsLinux() {
		return rawSocketName(abi.FuncPCABI0(libc___sys_getsockname_trampoline), fd, rsa, n)
	}
	return getsocknameHost(fd, rsa, n)
}
func recvfrom(fd int, p []byte, flags int, rsa *RawSockaddrAny, n *_Socklen) (int, error) {
	if hostIsWindows() {
		iov := Iovec{Base: unsafe.SliceData(p), Len: uint64(len(p))}
		msg := Msghdr{Name: (*byte)(unsafe.Pointer(rsa)), Namelen: uint32(*n), Iov: &iov, Iovlen: 1}
		count, err := recvmsgHost(fd, &msg, msgFlagsToHost(flags))
		*n = _Socklen(msg.Namelen)
		if err == EMSGSIZE {
			return int(cosmoRecvCapacity(&msg)), nil
		}
		return count, err
	}
	return recvfromHost(fd, p, msgFlagsToHost(flags), rsa, n)
}
func sendto(fd int, p []byte, flags int, addr unsafe.Pointer, n _Socklen) error {
	_, err := sendtoHost(fd, p, msgFlagsToHost(flags), addr, n)
	return err
}

func socket(domain, typ, proto int) (int, error) {
	return socketHost(socketFamilyToHost(domain), socketTypeToHost(typ), proto)
}
func socketpair(domain, typ, proto int, fd *[2]int32) error {
	return socketpairHost(socketFamilyToHost(domain), socketTypeToHost(typ), proto, fd)
}

func Accept(fd int) (int, Sockaddr, error) { return Accept4(fd, 0) }
func Accept4(fd, flags int) (nfd int, sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	n := _Socklen(SizeofSockaddrAny)
	nfd, err = accept4Host(fd, &rsa, &n, socketTypeToHost(flags))
	if err != nil {
		return
	}
	sa, err = anyToSockaddrLen(&rsa, n)
	if err != nil {
		Close(nfd)
		nfd = 0
	}
	return
}
func Getsockname(fd int) (Sockaddr, error) {
	var rsa RawSockaddrAny
	n := _Socklen(SizeofSockaddrAny)
	if err := getsockname(fd, &rsa, &n); err != nil {
		return nil, err
	}
	return anyToSockaddrLen(&rsa, n)
}
func Listen(fd, backlog int) error { return listenHost(fd, backlog) }
func Shutdown(fd, how int) error   { return shutdownHost(fd, how) }

func getsockopt(fd, level, opt int, val unsafe.Pointer, n *_Socklen) error {
	level, opt = sockoptToHost(level, opt)
	return getsockoptHost(fd, level, opt, val, n)
}
func setsockopt(fd, level, opt int, val unsafe.Pointer, n uintptr) error {
	level, opt = sockoptToHost(level, opt)
	return setsockoptHost(fd, level, opt, val, n)
}

func Ioctl(fd int, req int, arg uintptr) error {
	return ioctlHost(fd, ioctlToHost(uintptr(req)), unsafe.Pointer(arg))
}

func IoctlGetTermios(fd int, req int) (*Termios, error) {
	if req != TCGETS {
		return nil, EINVAL
	}
	var host libcTermios
	if err := tcgetattrLibc(fd, &host); err != nil {
		return nil, err
	}
	var value Termios
	termiosFromLibc(&value, &host)
	return &value, nil
}

func IoctlSetTermios(fd int, req int, value *Termios) error {
	if req != TCSETSF || value == nil {
		return EINVAL
	}
	var host libcTermios
	termiosToLibc(&host, value)
	return tcsetattrLibc(fd, 2, &host)
}

func IoctlGetWinsize(fd int, req int) (*Winsize, error) {
	if req != TIOCGWINSZ {
		return nil, EINVAL
	}
	var value Winsize
	if err := ioctlHost(fd, uintptr(hostTIOCGWinsz), unsafe.Pointer(&value)); err != nil {
		return nil, err
	}
	return &value, nil
}
