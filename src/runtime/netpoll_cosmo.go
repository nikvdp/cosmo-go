// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

// This is based on the AIX implementation. Cosmopolitan libc provides poll
// on every host operating system, but not epoll or kqueue.
//
// Unlike on AIX, pfds holds only descriptors that netpollarm has armed and
// that have not become ready since. poll reports POLLHUP and POLLERR even
// for a descriptor with no requested events, so keeping an idle descriptor
// in the set would make a blocking netpoll spin once its peer hung up.
//
// On Windows hosts libc can block on at most 63 descriptors at a time.
// With more than that it checks them every 33ms, which bounds how quickly
// netpoll notices an event or a wakeup.

//go:cgo_import_static poll
//go:cgo_import_static socket
//go:cgo_import_static bind
//go:cgo_import_static getsockname
//go:cgo_import_static connect

//go:linkname libc_poll poll
//go:linkname libc_socket socket
//go:linkname libc_bind bind
//go:linkname libc_getsockname getsockname
//go:linkname libc_connect connect

var (
	libc_poll,
	libc_socket,
	libc_bind,
	libc_getsockname,
	libc_connect byte
)

// The poll event bits differ between hosts.
// libc sets these variables before it calls main.

//go:cgo_import_static POLLIN
//go:cgo_import_static POLLOUT
//go:cgo_import_static POLLERR
//go:cgo_import_static POLLHUP
//go:cgo_import_static POLLNVAL

//go:linkname libc_POLLIN POLLIN
//go:linkname libc_POLLOUT POLLOUT
//go:linkname libc_POLLERR POLLERR
//go:linkname libc_POLLHUP POLLHUP
//go:linkname libc_POLLNVAL POLLNVAL

var (
	libc_POLLIN,
	libc_POLLOUT,
	libc_POLLERR,
	libc_POLLHUP,
	libc_POLLNVAL int16
)

// pollfd is libc's struct pollfd.
type pollfd struct {
	fd      int32
	events  int16
	revents int16
}

//go:nosplit
func poll(pfds *pollfd, npfds uintptr, timeout int32) (int32, int32) {
	r, _, err := syscall_rawSyscall(uintptr(unsafe.Pointer(&libc_poll)), uintptr(unsafe.Pointer(pfds)), npfds, uintptr(timeout))
	KeepAlive(pfds)
	return int32(r), int32(err)
}

var (
	// mtxset protects pfds, pds and pollDesc.user, and is held across poll.
	// To change them, acquire mtxpoll, wake the poller, then acquire mtxset.
	// Holding mtxpoll keeps the poller from starting another poll first.
	mtxpoll mutex
	mtxset  mutex

	// pfds[0] is the read side of the wakeup descriptor.
	// pds[i] is the pollDesc for pfds[i], and pds[i].user is i.
	// The user field of a pollDesc that is not in pds is 0.
	pfds []pollfd
	pds  []*pollDesc

	rdwake int32
	wrwake int32

	// pollBlocked is 1 if a thread is in a blocking poll and has not been
	// woken by netpollwakeup. It is only set to 1 with mtxpoll held.
	pollBlocked atomic.Uint32

	netpollWakeSig atomic.Uint32 // used to avoid duplicate calls of netpollBreak
)

func netpollinit() {
	var errno int32
	if hostIsWindows() {
		rdwake, errno = netpollWakeSocket()
		wrwake = rdwake
	} else {
		rdwake, wrwake, errno = nonblockingPipe()
	}
	if errno != 0 {
		println("runtime: netpollinit failed with", errno)
		throw("runtime: netpollinit failed")
	}

	pfds = make([]pollfd, 1, 128)
	pfds[0] = pollfd{fd: rdwake, events: libc_POLLIN}
	pds = make([]*pollDesc, 1, 128)
}

// netpollWakeSocket returns a non-blocking loopback UDP socket connected to
// itself. On Windows hosts libc's poll blocks on sockets, and while doing so
// checks pipes only every 33ms, so a pipe would delay every wakeup.
func netpollWakeSocket() (fd, errno int32) {
	const (
		_AF_INET    = 2
		_SOCK_DGRAM = 2
	)
	// On Windows hosts libc's SOCK_NONBLOCK and SOCK_CLOEXEC
	// are the same as O_NONBLOCK and O_CLOEXEC.
	r, _, err := syscall_rawSyscall(uintptr(unsafe.Pointer(&libc_socket)), _AF_INET, _SOCK_DGRAM|_O_NONBLOCK|_O_CLOEXEC, 0)
	if err != 0 {
		return -1, int32(err)
	}
	// struct sockaddr_in
	sa := struct {
		family uint16
		port   uint16
		addr   [4]byte
		zero   [8]byte
	}{family: _AF_INET, addr: [4]byte{127, 0, 0, 1}}
	salen := uint32(unsafe.Sizeof(sa))
	_, _, err = syscall_rawSyscall(uintptr(unsafe.Pointer(&libc_bind)), r, uintptr(unsafe.Pointer(&sa)), uintptr(salen))
	if err == 0 {
		_, _, err = syscall_rawSyscall(uintptr(unsafe.Pointer(&libc_getsockname)), r, uintptr(unsafe.Pointer(&sa)), uintptr(unsafe.Pointer(&salen)))
	}
	if err == 0 {
		_, _, err = syscall_rawSyscall(uintptr(unsafe.Pointer(&libc_connect)), r, uintptr(unsafe.Pointer(&sa)), uintptr(salen))
	}
	KeepAlive(&sa)
	KeepAlive(&salen)
	if err != 0 {
		closefd(int32(r))
		return -1, int32(err)
	}
	return int32(r), 0
}

func netpollIsPollDescriptor(fd uintptr) bool {
	return fd == uintptr(rdwake) || fd == uintptr(wrwake)
}

// netpollwakeup wakes a blocked poll so that the caller can acquire mtxset.
// The caller must hold mtxpoll.
func netpollwakeup() {
	if pollBlocked.CompareAndSwap(1, 0) {
		var b byte
		write(uintptr(wrwake), unsafe.Pointer(&b), 1)
	}
}

func netpollopen(fd uintptr, pd *pollDesc) int32 {
	// Some hosts cannot poll some devices. Report that now, as epoll and
	// kqueue do, so that package os falls back to blocking I/O.
	pfd := pollfd{fd: int32(fd), events: libc_POLLIN | libc_POLLOUT}
	n, errno := poll(&pfd, 1, 0)
	if n < 0 && errno != _EINTR {
		return errno
	}
	if n > 0 && pfd.revents&libc_POLLNVAL != 0 {
		return _EPERM
	}

	// pd is not in pds, so nothing else uses pd.user.
	pd.user = 0
	return 0
}

func netpollclose(fd uintptr) int32 {
	lock(&mtxpoll)
	netpollwakeup()

	lock(&mtxset)
	unlock(&mtxpoll)

	for i := 1; i < len(pfds); i++ {
		if pfds[i].fd == int32(fd) {
			netpolldisarm(i)
			break
		}
	}
	unlock(&mtxset)
	return 0
}

func netpollarm(pd *pollDesc, mode int) {
	lock(&mtxpoll)
	netpollwakeup()

	lock(&mtxset)
	unlock(&mtxpoll)

	if pd.user == 0 {
		pd.user = uint32(len(pfds))
		pfds = append(pfds, pollfd{fd: int32(pd.fd)})
		pds = append(pds, pd)
	}
	switch mode {
	case 'r':
		pfds[pd.user].events |= libc_POLLIN
	case 'w':
		pfds[pd.user].events |= libc_POLLOUT
	}
	unlock(&mtxset)
}

// netpolldisarm removes entry i from pfds and pds,
// replacing it with the last entry.
// The caller must hold mtxset.
func netpolldisarm(i int) {
	last := len(pfds) - 1
	pds[i].user = 0
	if i != last {
		pfds[i] = pfds[last]
		pds[i] = pds[last]
		pds[i].user = uint32(i)
	}
	pfds = pfds[:last]
	pds = pds[:last]
}

// netpollBreak interrupts a poll.
func netpollBreak() {
	// Failing to cas indicates there is an in-flight wakeup, so we're done here.
	if !netpollWakeSig.CompareAndSwap(0, 1) {
		return
	}

	var b byte
	write(uintptr(wrwake), unsafe.Pointer(&b), 1)
}

// netpoll checks for ready network connections.
// Returns a list of goroutines that become runnable,
// and a delta to add to netpollWaiters.
// This must never return an empty list with a non-zero delta.
//
// delay < 0: blocks indefinitely
// delay == 0: does not block, just polls
// delay > 0: block for up to that many nanoseconds
//
//go:nowritebarrierrec
func netpoll(delay int64) (gList, int32) {
	var timeout int32
	if delay < 0 {
		timeout = -1
	} else if delay == 0 {
		timeout = 0
	} else if delay < 1e6 {
		timeout = 1
	} else if delay < 1e15 {
		timeout = int32(delay / 1e6)
	} else {
		// An arbitrary cap on how long to wait for a timer.
		// 1e9 ms == ~11.5 days.
		timeout = 1e9
	}
retry:
	lock(&mtxpoll)
	if delay == 0 && pollBlocked.Load() != 0 {
		// Another thread is blocked in poll holding mtxset.
		// It will handle any events.
		unlock(&mtxpoll)
		return gList{}, 0
	}
	lock(&mtxset)
	if delay != 0 {
		pollBlocked.Store(1)
	}
	unlock(&mtxpoll)

	n, errno := poll(&pfds[0], uintptr(len(pfds)), timeout)
	if delay != 0 {
		pollBlocked.Store(0)
	}
	if n < 0 {
		if errno != _EINTR {
			println("runtime: poll failed with", errno, "len(pfds)=", len(pfds))
			throw("runtime: netpoll failed")
		}
		unlock(&mtxset)
		// If a timed sleep was interrupted, just return to
		// recalculate how long we should sleep now.
		if timeout >= 0 {
			return gList{}, 0
		}
		goto retry
	}

	if n > 0 && pfds[0].revents != 0 {
		if pfds[0].revents&libc_POLLIN == 0 {
			println("runtime: netpoll: wakeup descriptor ready for", pfds[0].revents)
			throw("runtime: netpoll: wakeup descriptor ready for something unexpected")
		}
		if delay != 0 {
			// A wakeup could be picked up by a non-blocking poll.
			// Only clear the wakeup if blocking.
			var b byte
			for read(rdwake, noescape(unsafe.Pointer(&b)), 1) == 1 {
			}
			netpollWakeSig.Store(0)
		}
		n--
	}

	var toRun gList
	delta := int32(0)
	fail := libc_POLLHUP | libc_POLLERR | libc_POLLNVAL
	for i := 1; i < len(pfds) && n > 0; {
		pfd := &pfds[i]
		if pfd.revents == 0 {
			i++
			continue
		}
		n--

		var mode int32
		if pfd.revents&(libc_POLLIN|fail) != 0 {
			mode += 'r'
			pfd.events &^= libc_POLLIN
		}
		if pfd.revents&(libc_POLLOUT|fail) != 0 {
			mode += 'w'
			pfd.events &^= libc_POLLOUT
		}
		pd := pds[i]
		pd.setEventErr(pfd.revents&(libc_POLLERR|libc_POLLNVAL) != 0, 0)
		if pfd.events == 0 {
			// This moves an entry that has not been checked to i.
			netpolldisarm(i)
		} else {
			i++
		}
		if mode != 0 {
			delta += netpollready(&toRun, pd, mode)
		}
	}
	unlock(&mtxset)
	return toRun, delta
}
