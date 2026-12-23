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
	const level = 0xffff
	for _, layout := range []struct{ hdr, align int }{{12, 4}, {16, 8}} {
		// These descriptors are not open, because dropping a message closes its.
		const fd = 1 << 30
		first, second := syscall.UnixRights(fd, fd+1, fd+2), syscall.UnixRights(fd+3)
		src := append(bytes.Clone(first), second...)
		var bsd [syscall.CosmoControlMax]byte
		n, errno := syscall.CosmoCmsgToBSD(&bsd, unsafe.Pointer(&src[0]), uintptr(len(src)), layout.hdr, layout.align, level)
		if errno != 0 {
			t.Fatalf("header %d: to BSD: %v", layout.hdr, errno)
		}
		h := *(*syscall.HostCmsghdr)(unsafe.Pointer(&bsd[0]))
		if h != (syscall.HostCmsghdr{Len: uint32(layout.hdr + 12), Level: level, Type: syscall.SCM_RIGHTS}) {
			t.Errorf("header %d: BSD header = %+v", layout.hdr, h)
		}

		// Translate back in place, as recvmsg does. The buffer has room to
		// spare because XNU packs messages more tightly than Linux.
		start := syscall.SizeofCmsghdr - layout.hdr
		buf := make([]byte, len(src)+16)
		copy(buf[start:], bsd[:n])
		m, dropped := syscall.CosmoCmsgFromBSD(buf, start, int(n), layout.hdr, layout.align, level, false)
		if layout.hdr == 16 && (dropped || !bytes.Equal(buf[:m], src)) {
			t.Errorf("round trip = %x, dropped %v; want %x", buf[:m], dropped, src)
		}
		// The padding after a message is unspecified.
		firstLen := syscall.CmsgLen(3 * 4)
		if !bytes.Equal(buf[:firstLen], first[:firstLen]) || !dropped && m != len(src) {
			t.Errorf("header %d: round trip = %x, dropped %v; want %x", layout.hdr, buf[:m], dropped, src)
		}
	}

	var dst [syscall.CosmoControlMax]byte
	big := syscall.UnixRights(make([]int, 21)...)
	if _, errno := syscall.CosmoCmsgToBSD(&dst, unsafe.Pointer(&big[0]), uintptr(len(big)), 16, 8, level); errno != syscall.EMSGSIZE {
		t.Errorf("oversized control data: %v; want EMSGSIZE", errno)
	}
	other := syscall.UnixRights(100)
	(*syscall.Cmsghdr)(unsafe.Pointer(&other[0])).Type = syscall.SCM_CREDENTIALS
	if _, errno := syscall.CosmoCmsgToBSD(&dst, unsafe.Pointer(&other[0]), uintptr(len(other)), 16, 8, level); errno != syscall.EOPNOTSUPP {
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
