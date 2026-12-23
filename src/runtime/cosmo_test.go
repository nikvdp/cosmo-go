// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package runtime_test

import (
	"internal/goos"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"syscall"
	"testing"
	"time"
)

const cosmoTestChild = "GO_RUNTIME_COSMO_TEST_CHILD"

func TestCosmoPlatform(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Fatalf("runtime.GOOS = %q, want linux", runtime.GOOS)
	}
	if goos.GOOS != "cosmo" {
		t.Fatalf("internal/goos.GOOS = %q, want cosmo", goos.GOOS)
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("runtime/debug.ReadBuildInfo returned no build information")
	}
	buildGOOS := ""
	for _, setting := range info.Settings {
		if setting.Key == "GOOS" {
			buildGOOS = setting.Value
			break
		}
	}
	if buildGOOS != "cosmo" {
		t.Fatalf("build info GOOS = %q, want cosmo", buildGOOS)
	}
	if os.Getenv(cosmoTestChild) == "1" {
		os.Exit(23)
	}

	t.Run("SchedulerAndStack", testCosmoSchedulerAndStack)
	t.Run("Arm64MediatedSyscall", testCosmoArm64MediatedSyscall)
	t.Run("Signal", testCosmoSignal)
	t.Run("Filesystem", testCosmoFilesystem)
	t.Run("LoopbackTCP", testCosmoLoopbackTCP)
	t.Run("Process", testCosmoProcess)
}

func testCosmoArm64MediatedSyscall(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64 only")
	}
	if got := runTestProg(t, "testprog", "CosmoArm64MediatedSyscall"); got != "OK\n" {
		t.Fatalf("mediated syscall probe output = %q, want %q", got, "OK\n")
	}
}

//go:noinline
func cosmoGrowStack(depth int) int {
	var frame [1024]byte
	for i := range frame {
		frame[i] = byte(depth + i)
	}
	n := int(frame[0]) + int(frame[len(frame)-1])
	if depth != 0 {
		n += cosmoGrowStack(depth - 1)
	}
	runtime.KeepAlive(&frame)
	return n
}

func testCosmoSchedulerAndStack(t *testing.T) {
	const (
		workers = 32
		depth   = 96
	)
	wantStack := 0
	for d := 0; d <= depth; d++ {
		wantStack += int(byte(d)) + int(byte(d+1023))
	}
	if got := cosmoGrowStack(depth); got != wantStack {
		t.Fatalf("stack growth result = %d, want %d", got, wantStack)
	}

	done := make(chan int)
	for i := 0; i < workers; i++ {
		go func(v int) {
			runtime.Gosched()
			done <- v
		}(i)
	}
	got := 0
	for range workers {
		got += <-done
	}
	want := workers * (workers - 1) / 2
	if got != want {
		t.Fatalf("goroutine sum = %d, want %d", got, want)
	}
}

func testCosmoSignal(t *testing.T) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGUSR1)
	defer signal.Stop(ch)
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGUSR1); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-ch:
		if got != syscall.SIGUSR1 {
			t.Fatalf("received signal %v, want %v", got, syscall.SIGUSR1)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for SIGUSR1")
	}
}

func testCosmoFilesystem(t *testing.T) {
	root, err := os.MkdirTemp("", "runtime-cosmo-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)

	dir := filepath.Join(root, "dir")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	oldName := filepath.Join(dir, "old")
	newName := filepath.Join(dir, "new")
	const content = "cosmo filesystem\n"
	if err := os.WriteFile(oldName, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(oldName, newName); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(newName)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != content {
		t.Fatalf("file content = %q, want %q", got, content)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "new" {
		t.Fatalf("directory entries = %v, want [new]", entries)
	}
	if err := os.Remove(newName); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("Stat removed directory: %v, want not exist", err)
	}
}

func testCosmoLoopbackTCP(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if err := ln.(*net.TCPListener).SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	serverErr := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			serverErr <- err
			return
		}
		buf := make([]byte, 4)
		if _, err := io.ReadFull(conn, buf); err != nil {
			serverErr <- err
			return
		}
		if string(buf) != "ping" {
			serverErr <- &cosmoTestError{"server read", string(buf), "ping"}
			return
		}
		_, err = conn.Write([]byte("pong"))
		serverErr <- err
	}()

	conn, err := net.DialTimeout("tcp4", ln.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "pong" {
		t.Fatalf("client read = %q, want pong", buf)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}

type cosmoTestError struct {
	op   string
	got  string
	want string
}

func (e *cosmoTestError) Error() string {
	return e.op + " = " + e.got + ", want " + e.want
}

func testCosmoProcess(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestCosmoPlatform$")
	cmd.Env = append(os.Environ(), cosmoTestChild+"=1")
	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 23 {
		t.Fatalf("child exit = %v, output %q; want exit status 23", err, out)
	}
}
