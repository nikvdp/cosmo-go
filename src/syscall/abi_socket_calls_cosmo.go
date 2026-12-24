// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/abi"
	"runtime"
	"unsafe"
)

// Linux hosts take numeric socket arguments as they are. Other hosts share
// neither Linux's address families nor its flags, and the BSDs lay out
// addresses, message headers and control messages differently, so there the
// cosmoPortable functions translate AF_INET, AF_INET6 and AF_UNIX path
// addresses and SCM_RIGHTS, and reject everything else.
//
// Everything here may run between entersyscall and exitsyscall, so it must
// not split the stack, allocate or take locks. The linker's limit on nosplit
// frames leaves sendmsg and recvmsg little room.

//go:cgo_import_static sys_sendmsg
func libc_sys_sendmsg_trampoline()

//go:cgo_import_static sys_recvmsg
func libc_sys_recvmsg_trampoline()

// cosmoControlMax bounds the control data sendmsg can translate on the BSDs,
// where it has to be copied to the stack. It has room for 20 descriptors.
const cosmoControlMax = 96

//go:nosplit
func cosmoSocketFamilyOK(family uintptr) bool {
	f := int32(family)
	return socketHostIsLinux() || f == AF_UNIX || f == AF_INET || f == AF_INET6
}

// cosmoSockaddrToHost copies a Linux address to dst in the form libcosmo's
// socket functions take, and returns the length to pass with it. It and
// cosmoSockaddrFromHost copy without slices, because the checks on those need
// more stack than sendmsg and recvmsg have left.
//
//go:nosplit
//go:noinline
func cosmoSockaddrToHost(dst *RawSockaddrAny, name, namelen uintptr) (uintptr, Errno) {
	n := int32(namelen)
	if n < 2 || n > 128 { // sizeof(struct sockaddr_storage)
		return 0, EINVAL
	}
	if name == 0 {
		return 0, EFAULT
	}
	*dst = RawSockaddrAny{}
	buf := (*[SizeofSockaddrAny]byte)(unsafe.Pointer(dst))
	for i := uintptr(0); i < min(uintptr(n), SizeofSockaddrAny); i++ {
		*(*byte)(unsafe.Add(unsafe.Pointer(dst), i)) = *(*byte)(unsafe.Pointer(name + i))
	}
	switch dst.Addr.Family {
	case AF_INET:
		if n >= SizeofSockaddrInet4 {
			return SizeofSockaddrInet4, 0
		}
	case AF_INET6:
		if n >= SizeofSockaddrInet6-4 { // Linux allows Scope_id to be missing
			dst.Addr.Family = uint16(hostAFINET6)
			return SizeofSockaddrInet6, 0
		}
	case AF_UNIX:
		// Unnamed and abstract addresses exist only on Linux.
		if n <= SizeofSockaddrUnix && buf[2] != 0 {
			return SizeofSockaddrUnix, 0
		}
	default:
		return 0, EAFNOSUPPORT
	}
	return 0, EINVAL
}

// cosmoSockaddrFromHost stores an address returned by libcosmo as Linux does:
// it truncates the address to the caller's buffer but stores its full length,
// which is zero if there is no address.
//
//go:nosplit
//go:noinline
func cosmoSockaddrFromHost(name unsafe.Pointer, namelen *uint32, src *RawSockaddrAny) {
	buf := (*[SizeofSockaddrAny]byte)(unsafe.Pointer(src))
	n := 0
	switch src.Addr.Family {
	case AF_INET:
		n = SizeofSockaddrInet4
	case uint16(hostAFINET6):
		src.Addr.Family = AF_INET6
		n = SizeofSockaddrInet6
	case AF_UNIX:
		n = 2
		for n < SizeofSockaddrUnix && buf[n] != 0 {
			n++
		}
		if n > 2 && n < SizeofSockaddrUnix {
			n++ // Linux counts the terminating NUL
		}
	}
	for i, end := uintptr(0), uintptr(min(*namelen, uint32(n))); i < end; i++ {
		*(*byte)(unsafe.Add(name, i)) = *(*byte)(unsafe.Add(unsafe.Pointer(src), i))
	}
	*namelen = uint32(n)
}

//go:nosplit
func cosmoCheckNameResult(name, namelen uintptr) Errno {
	if name == 0 {
		return 0
	}
	if namelen == 0 {
		return EFAULT
	}
	if *(*int32)(unsafe.Pointer(namelen)) < 0 {
		return EINVAL
	}
	return 0
}

// cosmoPortableSetName is bind or connect.
//
//go:nosplit
func cosmoPortableSetName(fn, fd, name, namelen uintptr) (r1, r2 uintptr, err Errno) {
	var sa RawSockaddrAny
	n, err := cosmoSockaddrToHost(&sa, name, namelen)
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	r1, r2, err = rawSyscall(fn, fd, uintptr(unsafe.Pointer(&sa)), n)
	runtime.KeepAlive(&sa)
	return
}

// cosmoPortableGetName is accept4, getsockname or getpeername.
//
//go:nosplit
func cosmoPortableGetName(fn, fd, name, namelen, flags uintptr) (r1, r2 uintptr, err Errno) {
	if name == 0 {
		return rawSyscall6(fn, fd, 0, 0, flags, 0, 0)
	}
	if err := cosmoCheckNameResult(name, namelen); err != 0 {
		return ^uintptr(0), 0, err
	}
	var sa RawSockaddrAny
	n := uint32(SizeofSockaddrAny)
	r1, r2, err = rawSyscall6(fn, fd, uintptr(unsafe.Pointer(&sa)), uintptr(unsafe.Pointer(&n)), flags, 0, 0)
	if err == 0 {
		cosmoSockaddrFromHost(unsafe.Pointer(name), (*uint32)(unsafe.Pointer(namelen)), &sa)
	}
	runtime.KeepAlive(&n)
	return
}

//go:nosplit
//go:noinline
func cosmoPortableSendFlags(flags uintptr) (uintptr, Errno) {
	const portable = MSG_OOB | MSG_DONTROUTE | MSG_DONTWAIT | MSG_NOSIGNAL
	const hints = MSG_MORE | MSG_CONFIRM
	if uint32(flags)&^(portable|hints) != 0 {
		return 0, EOPNOTSUPP
	}
	return uintptr(msgFlagsToHost(int(flags & portable))), 0
}

//go:nosplit
//go:noinline
func cosmoPortableRecvFlags(flags uintptr) (uintptr, Errno) {
	const portable = MSG_OOB | MSG_PEEK | MSG_DONTWAIT | MSG_WAITALL
	const ignored = MSG_NOSIGNAL | MSG_CMSG_CLOEXEC // recvmsg handles the latter
	if uint32(flags)&^(portable|ignored) != 0 {
		return 0, EOPNOTSUPP
	}
	return uintptr(msgFlagsToHost(int(flags & portable))), 0
}

//go:nosplit
func cosmoPortableSendto(fd, p, n, flags, name, namelen uintptr) (r1, r2 uintptr, err Errno) {
	flags, err = cosmoPortableSendFlags(flags)
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	if name == 0 {
		return rawSyscall6X(abi.FuncPCABI0(libc_sendto_trampoline), fd, p, n, flags, 0, 0)
	}
	var sa RawSockaddrAny
	namelen, err = cosmoSockaddrToHost(&sa, name, namelen)
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	r1, r2, err = rawSyscall6X(abi.FuncPCABI0(libc_sendto_trampoline), fd, p, n, flags, uintptr(unsafe.Pointer(&sa)), namelen)
	runtime.KeepAlive(&sa)
	return
}

//go:nosplit
func cosmoPortableRecvfrom(fd, p, n, flags, name, namelen uintptr) (r1, r2 uintptr, err Errno) {
	flags, err = cosmoPortableRecvFlags(flags)
	if err == 0 {
		err = cosmoCheckNameResult(name, namelen)
	}
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	var sa RawSockaddrAny
	if hostIsWindows() {
		// Unlike libcosmo's recvfrom, recvmsg writes the source address
		// directly into our buffer even when Winsock reports truncation.
		iov := Iovec{Base: (*byte)(unsafe.Pointer(p)), Len: uint64(n)}
		m := Msghdr{Name: (*byte)(unsafe.Pointer(&sa)), Namelen: SizeofSockaddrAny, Iov: &iov, Iovlen: 1}
		r1, r2, err = rawSyscall(abi.FuncPCABI0(libc_recvmsg_trampoline), fd, uintptr(unsafe.Pointer(&m)), flags)
		if err == EMSGSIZE {
			r1, err = cosmoRecvCapacity(&m), 0
		}
		runtime.KeepAlive(&m)
	} else {
		salen := uint32(SizeofSockaddrAny)
		r1, r2, err = rawSyscall6X(abi.FuncPCABI0(libc_recvfrom_trampoline), fd, p, n, flags, uintptr(unsafe.Pointer(&sa)), uintptr(unsafe.Pointer(&salen)))
		runtime.KeepAlive(&salen)
	}
	if err == 0 && name != 0 {
		cosmoSockaddrFromHost(unsafe.Pointer(name), (*uint32)(unsafe.Pointer(namelen)), &sa)
	}
	return
}

// cosmoCheckMsghdr checks what the hosts would misread rather than reject.
//
//go:nosplit
func cosmoCheckMsghdr(m *Msghdr) Errno {
	if m.Iovlen > 1024 || m.Iovlen > 16 && socketHostOS&hostWindows != 0 {
		return EMSGSIZE // libcosmo drops all but 16 on Windows
	}
	if m.Controllen == 0 {
		m.Control = nil
		return 0
	}
	if socketHostOS&hostWindows != 0 {
		return EOPNOTSUPP
	}
	if m.Controllen > 1<<31-1 {
		return ENOBUFS
	}
	if m.Control == nil {
		return EFAULT
	}
	return 0
}

// cosmoCmsgHdr returns the offset of the data in a BSD control message. The
// messages are aligned to 4 bytes if it is 12 and to 8 bytes if it is 16, so
// the alignment is 8 less than the offset.
//
//go:nosplit
func cosmoCmsgHdr() uintptr {
	if socketHostOS&hostXNU != 0 {
		return 12
	}
	return 16
}

// cosmoCmsgToBSD translates srclen bytes of control messages to dst. It uses
// pointers because a bounds check would need more stack than sendmsg has left.
//
//go:nosplit
//go:noinline
func cosmoCmsgToBSD(dst *[cosmoControlMax]byte, src unsafe.Pointer, srclen, hdr uintptr) (uintptr, Errno) {
	align := hdr - 8
	out := uintptr(0)
	for srclen >= SizeofCmsghdr {
		h := (*Cmsghdr)(src)
		n := uintptr(h.Len)
		if n < SizeofCmsghdr || n > srclen {
			return 0, EINVAL
		}
		if h.Level != SOL_SOCKET || h.Type != SCM_RIGHTS {
			return 0, EOPNOTSUPP
		}
		size := hdr + n - SizeofCmsghdr
		next := out + (size+align-1)&^(align-1)
		if next > cosmoControlMax {
			return 0, EMSGSIZE
		}
		to := unsafe.Add(unsafe.Pointer(dst), out)
		*(*hostCmsghdr)(to) = hostCmsghdr{Len: uint32(size), Level: int32(hostSOLSocket), Type: SCM_RIGHTS}
		for i := uintptr(SizeofCmsghdr); i < n; i++ {
			*(*byte)(unsafe.Add(to, hdr+i-SizeofCmsghdr)) = *(*byte)(unsafe.Add(src, i))
		}
		out = next
		n = (n + 7) &^ 7
		if n >= srclen {
			break
		}
		src = unsafe.Add(src, n)
		srclen -= n
	}
	return out, 0
}

// cosmoCmsgFromBSD translates in place the n bytes of BSD control messages
// that start SizeofCmsghdr-hdr bytes into buf to Linux ones at the start of
// buf. It drops messages that have no translation or do not fit and reports
// whether there were any.
//
//go:nosplit
//go:noinline
func cosmoCmsgFromBSD(buf []byte, n, hdr int, cloexec bool) (int, bool) {
	align := hdr - 8
	src, dst := SizeofCmsghdr-hdr, 0
	end := min(src+n, len(buf))
	dropped := false
	for end-src >= hdr {
		h := *(*hostCmsghdr)(unsafe.Pointer(&buf[src]))
		size := int(h.Len)
		if size < hdr {
			break
		}
		if size > end-src {
			size = end - src
			dropped = true
		}
		if h.Level != int32(hostSOLSocket) || h.Type != SCM_RIGHTS {
			dropped = true
			src += (size + align - 1) &^ (align - 1)
			continue
		}
		fds := buf[src+hdr : src+hdr+(size-hdr)&^3]
		fits := dst+SizeofCmsghdr <= src+hdr
		for i := 0; i < len(fds); i += 4 {
			fd := uintptr(*(*int32)(unsafe.Pointer(&fds[i])))
			if !fits {
				rawSyscall(abi.FuncPCABI0(libc_close_trampoline), fd, 0, 0)
			} else if cloexec {
				rawSyscall(abi.FuncPCABI0(libc_fcntl_trampoline), fd, F_SETFD, FD_CLOEXEC)
			}
		}
		if fits {
			copy(buf[dst+SizeofCmsghdr:], fds)
			*(*Cmsghdr)(unsafe.Pointer(&buf[dst])) = Cmsghdr{Len: uint64(SizeofCmsghdr + len(fds)), Level: SOL_SOCKET, Type: SCM_RIGHTS}
			dst = min((dst+SizeofCmsghdr+len(fds)+7)&^7, len(buf))
		} else {
			dropped = true
		}
		src += (size + align - 1) &^ (align - 1)
	}
	return dst, dropped
}

//go:nosplit
func cosmoPortableSendmsg(fd, msg, flags uintptr) (r1, r2 uintptr, err Errno) {
	flags, err = cosmoPortableSendFlags(flags)
	if err == 0 && msg == 0 {
		err = EFAULT
	}
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	m := *(*Msghdr)(unsafe.Pointer(msg))
	if err = cosmoCheckMsghdr(&m); err != 0 {
		return ^uintptr(0), 0, err
	}
	var sa RawSockaddrAny
	if m.Name == nil {
		m.Namelen = 0
	} else {
		n, err := cosmoSockaddrToHost(&sa, uintptr(unsafe.Pointer(m.Name)), uintptr(m.Namelen))
		if err != 0 {
			return ^uintptr(0), 0, err
		}
		m.Name, m.Namelen = (*byte)(unsafe.Pointer(&sa)), uint32(n)
	}
	fn := abi.FuncPCABI0(libc_sendmsg_trampoline)
	var control [cosmoControlMax]byte
	if socketHostIsBSD() {
		// The BSD header has 32-bit lengths where Linux's are 64-bit, which
		// is the same for the small values allowed here.
		fn = abi.FuncPCABI0(libc_sys_sendmsg_trampoline)
		if m.Name != nil {
			// A BSD address starts with a length byte and a family byte. The
			// kernel sets the length byte itself.
			buf := (*[SizeofSockaddrAny]byte)(unsafe.Pointer(&sa))
			if sa.Addr.Family == AF_UNIX {
				m.Namelen = 2
				for buf[m.Namelen] != 0 {
					m.Namelen++
				}
				if m.Namelen >= 2+104 { // sizeof(sun_path)
					return ^uintptr(0), 0, EINVAL
				}
			}
			buf[0], buf[1] = 0, byte(sa.Addr.Family)
		}
		if m.Control != nil {
			n, err := cosmoCmsgToBSD(&control, unsafe.Pointer(m.Control), uintptr(m.Controllen), cosmoCmsgHdr())
			if err != 0 {
				return ^uintptr(0), 0, err
			}
			m.Control, m.Controllen = (*byte)(unsafe.Pointer(&control)), uint64(n)
		}
	}
	// rawSyscall needs less stack than rawSyscall6X. Like read and write, no
	// host transfers enough bytes for the 32-bit error check to matter.
	r1, r2, err = rawSyscall(fn, fd, uintptr(unsafe.Pointer(&m)), flags)
	runtime.KeepAlive(&m)
	runtime.KeepAlive(&sa)
	runtime.KeepAlive(&control)
	return
}

//go:nosplit
func cosmoPortableRecvmsg(fd, msg, flags uintptr) (r1, r2 uintptr, err Errno) {
	hostFlags, err := cosmoPortableRecvFlags(flags)
	if err == 0 && msg == 0 {
		err = EFAULT
	}
	if err != 0 {
		return ^uintptr(0), 0, err
	}
	user := (*Msghdr)(unsafe.Pointer(msg))
	size := user.Controllen
	r1, r2, err = cosmoRecvmsgHost(fd, user, hostFlags)
	if err != 0 {
		return
	}
	user.Flags = int32(msgFlagsFromHost(int(user.Flags)))
	if user.Controllen != 0 && socketHostIsBSD() {
		n, dropped := cosmoCmsgFromBSD(unsafe.Slice(user.Control, int(size)), int(user.Controllen), int(cosmoCmsgHdr()), flags&MSG_CMSG_CLOEXEC != 0)
		user.Controllen = uint64(n)
		if dropped {
			user.Flags |= MSG_CTRUNC
		}
	}
	return
}

// cosmoRecvmsgHost receives a message and translates everything but the flags
// and the control data. On the BSDs it leaves SizeofCmsghdr minus the size of
// their header free before the control data, so that the first message can
// grow to Linux's header size in place.
//
//go:nosplit
//go:noinline
func cosmoRecvmsgHost(fd uintptr, user *Msghdr, flags uintptr) (r1, r2 uintptr, err Errno) {
	m := *user
	m.Flags = 0
	if err = cosmoCheckMsghdr(&m); err != 0 {
		return ^uintptr(0), 0, err
	}
	var sa RawSockaddrAny
	if m.Name == nil {
		m.Namelen = 0
	} else if int32(m.Namelen) < 0 {
		return ^uintptr(0), 0, EINVAL
	} else {
		m.Name, m.Namelen = (*byte)(unsafe.Pointer(&sa)), SizeofSockaddrAny
	}
	fn := abi.FuncPCABI0(libc_recvmsg_trampoline)
	if socketHostIsBSD() {
		// Call the kernel directly: libcosmo's recvmsg does not return the
		// flags or the control length on the BSDs.
		fn = abi.FuncPCABI0(libc_sys_recvmsg_trampoline)
		start := SizeofCmsghdr - cosmoCmsgHdr()
		if m.Controllen <= uint64(start) {
			m.Control, m.Controllen = nil, 0
		} else {
			m.Control = (*byte)(unsafe.Add(unsafe.Pointer(m.Control), start))
			m.Controllen -= uint64(start)
		}
	}
	r1, r2, err = rawSyscall(fn, fd, uintptr(unsafe.Pointer(&m)), flags)
	if hostIsWindows() && err == EMSGSIZE {
		// WSARecvFrom filled the buffers and discarded the datagram tail.
		// libcosmo reports the error but not the transferred byte count.
		r1, err = cosmoRecvCapacity(&m), 0
		m.Flags = int32(hostMsgTrunc)
	}
	if err != 0 {
		return
	}
	if socketHostIsBSD() {
		cosmoRecvmsgFromBSD(&m, &sa)
	}
	user.Flags, user.Controllen = m.Flags, m.Controllen
	if user.Name != nil {
		cosmoSockaddrFromHost(unsafe.Pointer(user.Name), &user.Namelen, &sa)
	}
	runtime.KeepAlive(&m)
	runtime.KeepAlive(&sa)
	return
}

// BSD places the flags after a 32-bit control length and stores the
// address family in the second byte, after the sockaddr length.
//
//go:nosplit
func cosmoRecvmsgFromBSD(m *Msghdr, sa *RawSockaddrAny) {
	m.Flags = int32(m.Controllen >> 32)
	m.Controllen = uint64(uint32(m.Controllen))
	if sa != nil {
		sa.Addr.Family = uint16((*[2]byte)(unsafe.Pointer(sa))[1])
	}
}

// Match the byte limit in libcosmo's __iovec2nt. cosmoCheckMsghdr has
// already checked that the vector fits in the Winsock buffer array.
//
//go:nosplit
func cosmoRecvCapacity(m *Msghdr) uintptr {
	const limit = 0x7ffff000
	var n uintptr
	for i := uintptr(0); i < uintptr(m.Iovlen); i++ {
		v := (*Iovec)(unsafe.Add(unsafe.Pointer(m.Iov), i*unsafe.Sizeof(Iovec{})))
		n += min(uintptr(v.Len), limit-n)
	}
	return n
}

//go:nosplit
func cosmoCallSocket(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !cosmoSocketFamilyOK(a1) {
		return ^uintptr(0), 0, EAFNOSUPPORT
	}
	return rawSyscall(abi.FuncPCABI0(libc_socket_trampoline), uintptr(socketFamilyToHost(int(a1))), uintptr(socketTypeToHost(int(a2))), a3)
}

//go:nosplit
func cosmoCallSocketpair(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !cosmoSocketFamilyOK(a1) {
		return ^uintptr(0), 0, EAFNOSUPPORT
	}
	return rawSyscall6(abi.FuncPCABI0(libc_socketpair_trampoline), uintptr(socketFamilyToHost(int(a1))), uintptr(socketTypeToHost(int(a2))), a3, a4, 0, 0)
}

//go:nosplit
func cosmoCallBind(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return cosmoPortableSetName(abi.FuncPCABI0(libc_bind_trampoline), a1, a2, a3)
	}
	return rawSyscall(abi.FuncPCABI0(libc_bind_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallConnect(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return cosmoPortableSetName(abi.FuncPCABI0(libc_connect_trampoline), a1, a2, a3)
	}
	return rawSyscall(abi.FuncPCABI0(libc_connect_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallListen(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_listen_trampoline), a1, a2, 0)
}

//go:nosplit
func cosmoCallAccept4(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	flags := uintptr(socketTypeToHost(int(a4)))
	if !socketHostIsLinux() {
		return cosmoPortableGetName(abi.FuncPCABI0(libc_accept4_trampoline), a1, a2, a3, flags)
	}
	return rawSyscall6(abi.FuncPCABI0(libc_accept4_trampoline), a1, a2, a3, flags, 0, 0)
}

//go:nosplit
func cosmoCallGetsockname(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return cosmoPortableGetName(abi.FuncPCABI0(libc_getsockname_trampoline), a1, a2, a3, 0)
	}
	// Like the typed Getsockname, keep the kernel's Unix address length.
	return rawSyscall(abi.FuncPCABI0(libc___sys_getsockname_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallGetpeername(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return cosmoPortableGetName(abi.FuncPCABI0(libc_getpeername_trampoline), a1, a2, a3, 0)
	}
	return rawSyscall(abi.FuncPCABI0(libc___sys_getpeername_trampoline), a1, a2, a3)
}

//go:nosplit
func cosmoCallSendto(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	if !socketHostIsLinux() {
		return cosmoPortableSendto(a1, a2, a3, a4, a5, a6)
	}
	return rawSyscall6X(abi.FuncPCABI0(libc_sendto_trampoline), a1, a2, a3, a4, a5, a6)
}

//go:nosplit
func cosmoCallRecvfrom(a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	if !socketHostIsLinux() {
		return cosmoPortableRecvfrom(a1, a2, a3, a4, a5, a6)
	}
	// Linux ignores the length if there is no address, but libc stores through
	// it, even if it is nil, when the message has no source address.
	var n uint32
	if a5 == 0 {
		a6 = uintptr(unsafe.Pointer(&n))
	}
	r1, r2, err = rawSyscall6X(abi.FuncPCABI0(libc_recvfrom_trampoline), a1, a2, a3, a4, a5, a6)
	runtime.KeepAlive(&n)
	return
}

//go:nosplit
func cosmoCallSetsockopt(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	level, opt := sockoptToHost(int(a2), int(a3))
	return rawSyscall6(abi.FuncPCABI0(libc_setsockopt_trampoline), a1, uintptr(level), uintptr(opt), a4, a5, 0)
}

//go:nosplit
func cosmoCallGetsockopt(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	level, opt := sockoptToHost(int(a2), int(a3))
	return rawSyscall6(abi.FuncPCABI0(libc_getsockopt_trampoline), a1, uintptr(level), uintptr(opt), a4, a5, 0)
}

//go:nosplit
func cosmoCallShutdown(a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, Errno) {
	return rawSyscall(abi.FuncPCABI0(libc_shutdown_trampoline), a1, a2, 0)
}
