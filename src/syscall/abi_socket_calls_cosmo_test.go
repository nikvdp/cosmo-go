// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall_test

import (
	"bytes"
	"syscall"
	"testing"
	"unsafe"
)

func TestCosmoCmsgBSD(t *testing.T) {
	level := syscall.CosmoHostSOLSocket()
	for _, hdr := range []int{12, 16} {
		// These descriptors are not open, because dropping a message closes its.
		const fd = 1 << 30
		first, second := syscall.UnixRights(fd, fd+1, fd+2), syscall.UnixRights(fd+3)
		src := append(bytes.Clone(first), second...)
		var bsd [syscall.CosmoControlMax]byte
		n, errno := syscall.CosmoCmsgToBSD(&bsd, unsafe.Pointer(&src[0]), uintptr(len(src)), uintptr(hdr))
		if errno != 0 {
			t.Fatalf("header %d: to BSD: %v", hdr, errno)
		}
		h := *(*syscall.HostCmsghdr)(unsafe.Pointer(&bsd[0]))
		if h != (syscall.HostCmsghdr{Len: uint32(hdr + 12), Level: level, Type: syscall.SCM_RIGHTS}) {
			t.Errorf("header %d: BSD header = %+v", hdr, h)
		}

		// Translate back in place, as recvmsg does. The buffer has room to
		// spare because XNU packs messages more tightly than Linux.
		buf := make([]byte, len(src)+16)
		copy(buf[syscall.SizeofCmsghdr-hdr:], bsd[:n])
		m, dropped := syscall.CosmoCmsgFromBSD(buf, int(n), hdr, false)
		if hdr == 16 && (dropped || !bytes.Equal(buf[:m], src)) {
			t.Errorf("round trip = %x, dropped %v; want %x", buf[:m], dropped, src)
		}
		// The padding after a message is unspecified.
		firstLen := syscall.CmsgLen(3 * 4)
		if !bytes.Equal(buf[:firstLen], first[:firstLen]) || !dropped && m != len(src) {
			t.Errorf("header %d: round trip = %x, dropped %v; want %x", hdr, buf[:m], dropped, src)
		}
	}

	var dst [syscall.CosmoControlMax]byte
	big := syscall.UnixRights(make([]int, 21)...)
	if _, errno := syscall.CosmoCmsgToBSD(&dst, unsafe.Pointer(&big[0]), uintptr(len(big)), 16); errno != syscall.EMSGSIZE {
		t.Errorf("oversized control data: %v; want EMSGSIZE", errno)
	}
	other := syscall.UnixRights(100)
	(*syscall.Cmsghdr)(unsafe.Pointer(&other[0])).Type = syscall.SCM_CREDENTIALS
	if _, errno := syscall.CosmoCmsgToBSD(&dst, unsafe.Pointer(&other[0]), uintptr(len(other)), 16); errno != syscall.EOPNOTSUPP {
		t.Errorf("credentials: %v; want EOPNOTSUPP", errno)
	}
}

func TestCosmoSockaddrToHostErrors(t *testing.T) {
	var dst syscall.RawSockaddrAny
	in4 := syscall.RawSockaddrInet4{Family: syscall.AF_INET}
	netlink := syscall.RawSockaddrNetlink{Family: syscall.AF_NETLINK}
	abstract := syscall.RawSockaddrUnix{Family: syscall.AF_UNIX, Path: [108]int8{0, 'a'}}
	for _, test := range []struct {
		name string
		p    uintptr
		n    uintptr
		want syscall.Errno
	}{
		{"short", addr(&in4), 8, syscall.EINVAL},
		{"no family", addr(&in4), 1, syscall.EINVAL},
		{"nil", 0, 16, syscall.EFAULT},
		{"netlink", addr(&netlink), syscall.SizeofSockaddrNetlink, syscall.EAFNOSUPPORT},
		{"abstract", addr(&abstract), 4, syscall.EINVAL},
	} {
		if _, errno := syscall.CosmoSockaddrToHost(&dst, test.p, test.n); errno != test.want {
			t.Errorf("%s: %v; want %v", test.name, errno, test.want)
		}
	}
}

func TestCosmoTruncatedDatagram(t *testing.T) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)
	if err := syscall.Bind(fd, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}); err != nil {
		t.Fatal(err)
	}
	local, err := syscall.Getsockname(fd)
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"recvfrom", "recvmsg"} {
		if err := syscall.Sendto(fd, []byte("ping"), 0, local); err != nil {
			t.Fatal(err)
		}
		var buf [2]byte
		var n, flags int
		var from syscall.Sockaddr
		if op == "recvfrom" {
			n, from, err = syscall.Recvfrom(fd, buf[:], 0)
		} else {
			n, _, flags, from, err = syscall.Recvmsg(fd, buf[:], nil, 0)
			if flags&syscall.MSG_TRUNC == 0 {
				t.Errorf("recvmsg flags = %#x; want MSG_TRUNC", flags)
			}
		}
		sa, ok := from.(*syscall.SockaddrInet4)
		want := local.(*syscall.SockaddrInet4)
		if err != nil || n != 2 || string(buf[:]) != "pi" || !ok || sa.Port != want.Port || sa.Addr != want.Addr {
			t.Errorf("%s = %d, %q, %v, %v; want 2, pi from %v", op, n, buf, from, err, want)
		}
	}
}

// TestCosmoPortableSocket runs on every host the calls that the dispatcher
// makes only on non-Linux ones.
func TestCosmoPortableSocket(t *testing.T) {
	for _, test := range []struct {
		name   string
		family int
		sa     syscall.RawSockaddrAny
		salen  uint32
	}{
		{"inet", syscall.AF_INET, rawAny(syscall.RawSockaddrInet4{Family: syscall.AF_INET, Addr: [4]byte{127, 0, 0, 1}}), syscall.SizeofSockaddrInet4},
		{"inet6", syscall.AF_INET6, rawAny(syscall.RawSockaddrInet6{Family: syscall.AF_INET6, Addr: [16]byte{15: 1}}), syscall.SizeofSockaddrInet6},
	} {
		t.Run(test.name, func(t *testing.T) {
			s, err := syscall.Socket(test.family, syscall.SOCK_DGRAM, 0)
			if err != nil {
				t.Skip(err)
			}
			defer syscall.Close(s)
			fd, sa := uintptr(s), &test.sa
			if errno := syscall.CosmoPortableBind(fd, unsafe.Pointer(sa), uintptr(test.salen)); errno == syscall.EADDRNOTAVAIL {
				t.Skip("no loopback address")
			} else if errno != 0 {
				t.Fatalf("bind: %v", errno)
			}
			n := new(uint32)
			*n = syscall.SizeofSockaddrAny
			if errno := syscall.CosmoPortableGetsockname(fd, unsafe.Pointer(sa), n); errno != 0 || *n != test.salen || sa.Addr.Family != uint16(test.family) {
				t.Fatalf("getsockname = %v, length %d, %v", sa, *n, errno)
			}

			msg, buf := []byte("ping"), make([]byte, 8)
			want4 := func(name string) func(r, _ uintptr, errno syscall.Errno) {
				return func(r, _ uintptr, errno syscall.Errno) {
					t.Helper()
					if r != 4 || errno != 0 {
						t.Fatalf("%s = %d, %v; want 4", name, int(r), errno)
					}
				}
			}
			from := new(syscall.RawSockaddrAny)
			check := func(name string, n uint32) {
				t.Helper()
				if *from != *sa || n != test.salen || string(buf[:4]) != "ping" {
					t.Fatalf("%s = %q from %v, length %d; want %v, %d", name, buf[:4], from, n, sa, test.salen)
				}
				clear(buf)
				*from = syscall.RawSockaddrAny{}
			}
			*n = syscall.SizeofSockaddrAny
			want4("sendto")(syscall.CosmoPortableSendto(fd, addr(&msg[0]), 4, 0, addr(sa), uintptr(test.salen)))
			want4("recvfrom")(syscall.CosmoPortableRecvfrom(fd, addr(&buf[0]), 8, 0, addr(from), addr(n)))
			check("recvfrom", *n)

			iov := &syscall.Iovec{Base: &msg[0], Len: 4}
			hdr := &syscall.Msghdr{Name: (*byte)(unsafe.Pointer(sa)), Namelen: test.salen, Iov: iov, Iovlen: 1}
			want4("sendmsg")(syscall.CosmoPortableSendmsg(fd, addr(hdr), 0))
			iov.Base = &buf[0]
			hdr = &syscall.Msghdr{Name: (*byte)(unsafe.Pointer(from)), Namelen: syscall.SizeofSockaddrAny, Iov: iov, Iovlen: 1}
			want4("recvmsg")(syscall.CosmoPortableRecvmsg(fd, addr(hdr), 0))
			check("recvmsg", hdr.Namelen)

			if _, _, errno := syscall.CosmoPortableSendto(fd, addr(&msg[0]), 4, syscall.MSG_FASTOPEN, 0, 0); errno != syscall.EOPNOTSUPP {
				t.Errorf("sendto with an unsupported flag: %v; want EOPNOTSUPP", errno)
			}
		})
	}
}

// rawAny returns the address sa padded to a RawSockaddrAny.
func rawAny[T any](sa T) (any syscall.RawSockaddrAny) {
	*(*T)(unsafe.Pointer(&any)) = sa
	return
}
