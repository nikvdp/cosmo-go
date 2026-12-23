package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	rounds  = flag.Int("rounds", 3, "bounded workload rounds")
	fileMiB = flag.Int("file-mib", 32, "large file size in MiB")
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "child-echo":
			childEcho()
			return
		case "child-block":
			for {
				time.Sleep(time.Hour)
			}
		}
	}
	flag.Parse()
	if *rounds < 1 || *rounds > 10000 || *fileMiB < 1 || *fileMiB > 256 {
		fatalf("invalid limits")
	}
	runtime.GOMAXPROCS(1)
	debug.SetMemoryLimit(512 << 20)

	root, err := os.MkdirTemp("", "cosmo-soak-")
	must("tempdir", err)
	defer func() { must("cleanup", os.RemoveAll(root)) }()
	initialFD := fdCount()
	warmedFD := -1
	var baseline runtime.MemStats
	runtime.ReadMemStats(&baseline)
	start := time.Now()

	threadChurn()
	fmt.Printf("PHASE thread-churn PASS threads=%d\n", threadCount())

	largeFile(root, *fileMiB)
	fmt.Printf("PHASE large-file PASS mib=%d\n", *fileMiB)

	for round := 1; round <= *rounds; round++ {
		allocGC(round)
		stackAndPanic(round)
		preemption()
		network(round)
		if round == 1 || round%5 == 0 {
			processes()
		}
		failurePaths(root)
		if round == 1 {
			warmedFD = fdCount()
		}
		if round%10 == 0 {
			runtime.GC()
			fmt.Printf("PROGRESS round=%d goroutines=%d fds=%d\n", round, runtime.NumGoroutine(), fdCount())
		}
	}

	runtime.GC()
	debug.FreeOSMemory()
	var end runtime.MemStats
	runtime.ReadMemStats(&end)
	if got := runtime.NumGoroutine(); got > 4 {
		fatalf("goroutine leak: got %d", got)
	}
	if warmedFD >= 0 {
		if got := fdCount(); got > warmedFD+1 {
			fatalf("descriptor leak after warmup: initial=%d warmed=%d got=%d", initialFD, warmedFD, got)
		}
	}
	fmt.Printf("PHASE cleanup PASS goroutines=%d threads=%d fds=%d heap=%d heap_sys=%d gc=%d\n",
		runtime.NumGoroutine(), threadCount(), fdCount(), end.HeapAlloc, end.HeapSys, end.NumGC-baseline.NumGC)
	fmt.Printf("SOAK PASS rounds=%d elapsed=%s goos=%s goarch=%s\n", *rounds, time.Since(start).Round(time.Millisecond), runtime.GOOS, runtime.GOARCH)
}

func largeFile(root string, mib int) {
	path := filepath.Join(root, "large.bin")
	f, err := os.Create(path)
	must("create large", err)
	chunk := make([]byte, 1<<20)
	for i := range chunk {
		chunk[i] = byte((i*131 + 17) % 251)
	}
	want := crc32.NewIEEE()
	for range mib {
		_, err = f.Write(chunk)
		must("write large", err)
		_, _ = want.Write(chunk)
	}
	must("sync large", f.Sync())
	must("close large", f.Close())

	f, err = os.Open(path)
	must("open large", err)
	got := crc32.NewIEEE()
	_, err = io.Copy(got, f)
	must("read large", err)
	must("close read large", f.Close())
	if got.Sum32() != want.Sum32() {
		fatalf("large file checksum mismatch: got %08x want %08x", got.Sum32(), want.Sum32())
	}
	renamed := filepath.Join(root, "large-renamed.bin")
	must("rename large", os.Rename(path, renamed))
	must("remove large", os.Remove(renamed))
}

func allocGC(round int) {
	blocks := make([][]byte, 64)
	var sum uint64
	for i := range blocks {
		blocks[i] = make([]byte, 256<<10)
		for j := 0; j < len(blocks[i]); j += 4096 {
			v := byte((round + i + j) % 251)
			blocks[i][j] = v
			sum += uint64(v)
		}
	}
	if sum == 0 {
		fatalf("allocation checksum is zero")
	}
	runtime.GC()
	runtime.KeepAlive(blocks)
}

//go:noinline
func grow(depth int, seed uint64) uint64 {
	var frame [1024]byte
	frame[depth%len(frame)] = byte(depth)
	if depth == 0 {
		return seed + uint64(frame[0])
	}
	return grow(depth-1, seed+uint64(frame[depth%len(frame)]))
}

func stackAndPanic(round int) {
	if grow(640, uint64(round)) == 0 {
		fatalf("stack result is zero")
	}
	func() {
		defer func() {
			if recover() == nil {
				fatalf("panic was not recovered")
			}
		}()
		panic("expected")
	}()
}

func preemption() {
	var stop atomic.Bool
	var count atomic.Uint64
	done := make(chan struct{})
	go func() {
		for !stop.Load() {
			count.Add(1)
		}
		close(done)
	}()
	t := time.NewTimer(20 * time.Millisecond)
	<-t.C
	stop.Store(true)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		fatalf("preemption worker did not stop")
	}
	if count.Load() == 0 {
		fatalf("preemption worker made no progress")
	}
}
func threadChurn() {
	const workers = 8
	ready := make(chan struct{}, workers)
	release := make(chan struct{})
	done := make(chan struct{}, workers)
	for range workers {
		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			ready <- struct{}{}
			<-release
			done <- struct{}{}
		}()
	}
	for range workers {
		select {
		case <-ready:
		case <-time.After(5 * time.Second):
			fatalf("locked OS thread did not start")
		}
	}
	if n := threadCount(); n >= 0 && n < workers {
		fatalf("thread churn did not create enough threads: got %d", n)
	}
	close(release)
	for range workers {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			fatalf("locked OS thread did not exit")
		}
	}
}

func network(round int) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	must("listen tcp", err)
	const conns = 12
	var serverErr atomic.Value
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer ln.Close()
		for range conns {
			c, acceptErr := ln.Accept()
			if acceptErr != nil {
				serverErr.Store(acceptErr)
				return
			}
			_ = c.SetDeadline(time.Now().Add(2 * time.Second))
			_, copyErr := io.CopyN(c, c, 32)
			_ = c.Close()
			if copyErr != nil {
				serverErr.Store(copyErr)
				return
			}
		}
	}()
	for i := range conns {
		c, err := net.DialTimeout("tcp4", ln.Addr().String(), time.Second)
		must("dial tcp", err)
		payload := fmt.Sprintf("%08d%08d%016d", round, i, round+i)
		must("tcp deadline", c.SetDeadline(time.Now().Add(2*time.Second)))
		_, err = io.WriteString(c, payload)
		must("tcp write", err)
		got := make([]byte, len(payload))
		_, err = io.ReadFull(c, got)
		must("tcp read", err)
		must("tcp close", c.Close())
		if string(got) != payload {
			fatalf("tcp mismatch")
		}
	}
	wg.Wait()
	if v := serverErr.Load(); v != nil {
		fatalf("tcp server: %v", v)
	}

	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	must("listen udp", err)
	defer pc.Close()
	must("udp deadline", pc.SetDeadline(time.Now().Add(2*time.Second)))
	go func() {
		buf := make([]byte, 64)
		n, addr, err := pc.ReadFrom(buf)
		if err == nil {
			_, _ = pc.WriteTo(buf[:n], addr)
		}
	}()
	uc, err := net.DialTimeout("udp4", pc.LocalAddr().String(), time.Second)
	must("dial udp", err)
	defer uc.Close()
	must("udp client deadline", uc.SetDeadline(time.Now().Add(2*time.Second)))
	payload := []byte("udp-" + strconv.Itoa(round))
	_, err = uc.Write(payload)
	must("udp write", err)
	got := make([]byte, len(payload))
	_, err = io.ReadFull(uc, got)
	must("udp read", err)
	if !bytes.Equal(got, payload) {
		fatalf("udp mismatch")
	}
}

func processes() {
	exe, err := os.Executable()
	must("executable", err)
	cmd := exec.Command(exe, "child-echo", "a", "b")
	cmd.Env = append(os.Environ(), "SOAK_CHILD=ok")
	cmd.Stdin = strings.NewReader("child-input\n")
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	must("child echo", cmd.Run())
	if out.String() != "child-output:a,b:ok:child-input\n" || errOut.String() != "child-stderr\n" {
		fatalf("child I/O mismatch stdout=%q stderr=%q", out.String(), errOut.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd = exec.CommandContext(ctx, exe, "child-block")
	err = cmd.Run()
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) || err == nil {
		fatalf("child cancellation: context=%v err=%v", ctx.Err(), err)
	}
}

func childEcho() {
	if len(os.Args) != 4 {
		os.Exit(91)
	}
	in, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		os.Exit(92)
	}
	fmt.Printf("child-output:%s:%s:%s", strings.Join(os.Args[2:], ","), os.Getenv("SOAK_CHILD"), in)
	fmt.Fprintln(os.Stderr, "child-stderr")
}

func failurePaths(root string) {
	if _, err := os.Open(filepath.Join(root, "missing")); !errors.Is(err, os.ErrNotExist) {
		fatalf("missing file error: %v", err)
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	must("failure listen", err)
	addr := ln.Addr().String()
	must("failure listener close", ln.Close())
	c, err := net.DialTimeout("tcp4", addr, 50*time.Millisecond)
	if c != nil {
		_ = c.Close()
	}
	if err == nil {
		fatalf("closed port unexpectedly connected")
	}
}

func threadCount() int {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return -1
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if value, ok := strings.CutPrefix(line, "Threads:"); ok {
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err == nil {
				return n
			}
		}
	}
	return -1
}

func fdCount() int {
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return -1
	}
	return len(entries)
}

func must(op string, err error) {
	if err != nil {
		fatalf("%s: %v", op, err)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "SOAK FAIL: "+format+"\n", args...)
	os.Exit(1)
}
