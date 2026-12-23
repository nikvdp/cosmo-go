// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import "unsafe"

// BSD kernels use a 12-byte cmsghdr. XNU aligns records to four bytes;
// the other 64-bit BSD ABIs align them to a machine word. Go exposes the
// Linux/Cosmopolitan 16-byte header on every host.
type hostCmsghdr struct {
	Len   uint32
	Level int32
	Type  int32
}

func hostCmsgAlign(n int) int {
	a := sizeofPtr
	if socketHostOS&hostXNU != 0 {
		a = 4
	}
	return (n + a - 1) & ^(a - 1)
}

func cmsgToHost(src []byte) ([]byte, error) {
	if len(src) == 0 || !socketHostIsBSD() {
		return src, nil
	}
	const goHeader = SizeofCmsghdr
	hostData := hostCmsgAlign(int(unsafe.Sizeof(hostCmsghdr{})))
	need := 0
	for off := 0; off+goHeader <= len(src); {
		h := (*Cmsghdr)(unsafe.Pointer(&src[off]))
		n := int(h.Len)
		if n < goHeader || n > len(src)-off {
			return nil, EINVAL
		}
		if h.Level != SOL_SOCKET || h.Type != SCM_RIGHTS {
			return nil, EOPNOTSUPP
		}
		need += hostCmsgAlign(hostData + n - goHeader)
		off += cmsgAlignOf(n)
	}
	out := make([]byte, need)
	inOff, outOff := 0, 0
	for inOff+goHeader <= len(src) {
		h := (*Cmsghdr)(unsafe.Pointer(&src[inOff]))
		dataLen := int(h.Len) - goHeader
		hh := (*hostCmsghdr)(unsafe.Pointer(&out[outOff]))
		hh.Len = uint32(hostData + dataLen)
		hh.Level = int32(hostSOLSocket)
		hh.Type = SCM_RIGHTS
		copy(out[outOff+hostData:], src[inOff+goHeader:inOff+goHeader+dataLen])
		inOff += cmsgAlignOf(int(h.Len))
		outOff += hostCmsgAlign(int(hh.Len))
	}
	return out, nil
}

func closeRights(data []byte) {
	for len(data) >= 4 {
		Close(int(*(*int32)(unsafe.Pointer(&data[0]))))
		data = data[4:]
	}
}

func cmsgFromHost(dst, src []byte, cloexec bool) (n int, flags int, err error) {
	if !socketHostIsBSD() {
		copy(dst, src)
		return len(src), 0, nil
	}
	hostData := hostCmsgAlign(int(unsafe.Sizeof(hostCmsghdr{})))
	for off := 0; off+hostData <= len(src); {
		h := (*hostCmsghdr)(unsafe.Pointer(&src[off]))
		hlen := int(h.Len)
		if hlen < hostData || hlen > len(src)-off {
			return n, flags, EINVAL
		}
		data := src[off+hostData : off+hlen]
		if h.Level != int32(hostSOLSocket) || h.Type != SCM_RIGHTS {
			off += hostCmsgAlign(hlen)
			continue
		}
		goLen := SizeofCmsghdr + len(data)
		space := cmsgAlignOf(goLen)
		if n+goLen > len(dst) {
			closeRights(data)
			flags |= MSG_CTRUNC
			off += hostCmsgAlign(hlen)
			continue
		}
		gh := (*Cmsghdr)(unsafe.Pointer(&dst[n]))
		gh.Len = uint64(goLen)
		gh.Level = SOL_SOCKET
		gh.Type = SCM_RIGHTS
		copy(dst[n+SizeofCmsghdr:n+goLen], data)
		if cloexec {
			for d := data; len(d) >= 4; d = d[4:] {
				fd := int(*(*int32)(unsafe.Pointer(&d[0])))
				if _, e := fcntlHost(fd, F_SETFD, FD_CLOEXEC); e != nil {
					closeRights(data)
					return n, flags, e
				}
			}
		}
		if n+space <= len(dst) {
			n += space
		} else {
			n += goLen
		}
		off += hostCmsgAlign(hlen)
	}
	return n, flags, nil
}
