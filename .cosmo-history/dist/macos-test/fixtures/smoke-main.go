// Smoke checks one GOOS=cosmo binary on whatever host runs it.
//
//	printf 'input-line\n' | COSMO_SMOKE_ENV=env-ok ./smoke alpha beta
//	./smoke --exit 23
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var failed bool

func check(name string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", name, err)
		failed = true
		return
	}
	fmt.Println("ok", name)
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--exit" {
		code, err := strconv.Atoi(os.Args[2])
		if err != nil {
			panic(err)
		}
		os.Exit(code)
	}
	if len(os.Args) == 4 && os.Args[1] == "--exit" && os.Args[2] == "23" && os.Args[3] == "child-argv" {
		in, err := io.ReadAll(os.Stdin)
		if err != nil || string(in) != "child-stdin\n" || os.Getenv("COSMO_CHILD_ENV") != "child-env" {
			fmt.Fprintf(os.Stderr, "child setup: input=%q env=%q err=%v\n", in, os.Getenv("COSMO_CHILD_ENV"), err)
			os.Exit(24)
		}
		fmt.Println("child-stdout-ok")
		fmt.Fprintln(os.Stderr, "child-stderr-ok")
		os.Exit(23)
	}
	fmt.Printf("runtime %s/%s %s\n", runtime.GOOS, runtime.GOARCH, runtime.Version())
	check("args", args())
	check("env", env())
	check("stdin", stdin())
	check("goroutines", goroutines())
	check("gc", gc())
	check("runtime", platform())
	check("timer", timer())
	check("file", file())
	check("interfaces", interfaces())
	check("tcp", tcp())
	check("udp", udp())
	if len(os.Args) == 4 && os.Args[3] == "--exec" {
		check("exec", execEcho())
	}
	if len(os.Args) == 4 && os.Args[3] == "--selfexec" {
		check("selfexec", selfExec())
	}
	if len(os.Args) == 4 && os.Args[3] == "--symlink" {
		check("symlink", symlink())
	}
	if len(os.Args) == 4 && os.Args[3] == "--rights" {
		check("rights", unixRights())
	}
	check("panic", recovered())
	if failed {
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "stderr-ok")
	fmt.Println("SMOKE PASS")
}

func args() error {
	if len(os.Args) < 3 || len(os.Args) > 4 || os.Args[1] != "alpha" || os.Args[2] != "beta" {
		return fmt.Errorf("got %q", os.Args[1:])
	}
	if len(os.Args) == 4 && os.Args[3] != "--exec" && os.Args[3] != "--selfexec" && os.Args[3] != "--symlink" && os.Args[3] != "--rights" {
		return fmt.Errorf("got %q", os.Args[1:])
	}
	return nil
}
func platform() error {
	if runtime.GOOS != "cosmo" {
		return fmt.Errorf("GOOS %q", runtime.GOOS)
	}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return fmt.Errorf("GOARCH %q", runtime.GOARCH)
	}
	return nil
}

func env() error {
	if v := os.Getenv("COSMO_SMOKE_ENV"); v != "env-ok" {
		return fmt.Errorf("got %q", v)
	}
	return nil
}

func stdin() error {
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return err
	}
	if line != "input-line\n" {
		return fmt.Errorf("got %q", line)
	}
	return nil
}

func goroutines() error {
	var wg sync.WaitGroup
	ch := make(chan int)
	for i := range 1000 {
		wg.Go(func() { ch <- i })
	}
	go func() { wg.Wait(); close(ch) }()
	sum := 0
	for v := range ch {
		sum += v
	}
	if sum != 499500 {
		return fmt.Errorf("sum %d", sum)
	}
	return nil
}

func gc() error {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	var keep [16][]byte
	for i := range 4096 {
		keep[i%len(keep)] = make([]byte, 64<<10)
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(&keep)
	if after.NumGC == before.NumGC {
		return fmt.Errorf("no collection ran")
	}
	return nil
}

func timer() error {
	start := time.Now()
	time.Sleep(20 * time.Millisecond)
	if d := time.Since(start); d < 20*time.Millisecond || d > 5*time.Second {
		return fmt.Errorf("slept %v", d)
	}
	if y := start.Year(); y < 2024 {
		return fmt.Errorf("wall clock year %d", y)
	}
	return nil
}

func file() error {
	root, err := os.MkdirTemp("", "smoke")
	if err != nil {
		return err
	}
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0o700); err != nil {
		return err
	}
	old := filepath.Join(nested, "a")
	name := filepath.Join(nested, "ab")
	if err := os.WriteFile(old, []byte("data"), 0o600); err != nil {
		return err
	}
	if err := os.Rename(old, name); err != nil {
		return err
	}
	got, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	list, err := os.ReadDir(nested)
	if err != nil {
		return err
	}
	if string(got) != "data" || len(list) != 1 || list[0].Name() != "ab" {
		return fmt.Errorf("read %q, dir %v", got, list)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		return fmt.Errorf("stat of renamed file: %v", err)
	}
	if err := os.Remove(name); err != nil {
		return err
	}
	if err := os.Remove(nested); err != nil {
		return err
	}
	if err := os.Remove(root); err != nil {
		return err
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		return fmt.Errorf("removed root still present: %v", err)
	}
	return nil
}

func symlink() error {
	root, err := os.MkdirTemp("", "smoke-link")
	if err != nil {
		return err
	}
	target := filepath.Join(root, "target")
	link := filepath.Join(root, "link")
	if err := os.WriteFile(target, []byte("linked"), 0o600); err != nil {
		return err
	}
	if err := os.Symlink("target", link); err != nil {
		return err
	}
	got, err := os.ReadFile(link)
	if err != nil {
		return err
	}
	dest, err := os.Readlink(link)
	if err != nil {
		return err
	}
	if string(got) != "linked" || dest != "target" {
		return fmt.Errorf("read %q, link %q", got, dest)
	}
	if err := os.Remove(link); err != nil {
		return err
	}
	if err := os.Remove(target); err != nil {
		return err
	}
	if err := os.Remove(root); err != nil {
		return err
	}
	return nil
}


func interfaces() error {
	ifaces, err := net.Interfaces()
	if err != nil {
		return err
	}
	loopbackAddr := false
	for _, ifi := range ifaces {
		if ifi.Index <= 0 {
			return fmt.Errorf("interface %q index %d", ifi.Name, ifi.Index)
		}
		byIndex, err := net.InterfaceByIndex(ifi.Index)
		if err != nil || byIndex.Name != ifi.Name {
			return fmt.Errorf("index lookup %d: interface=%v err=%v", ifi.Index, byIndex, err)
		}
		byName, err := net.InterfaceByName(ifi.Name)
		if err != nil || byName.Index != ifi.Index {
			return fmt.Errorf("name lookup %q: interface=%v err=%v", ifi.Name, byName, err)
		}
		addrs, err := ifi.Addrs()
		if err != nil {
			return fmt.Errorf("addresses for %q: %w", ifi.Name, err)
		}
		if ifi.Flags&net.FlagLoopback != 0 && len(addrs) > 0 {
			loopbackAddr = true
		}
	}
	if !loopbackAddr {
		return fmt.Errorf("no loopback interface address")
	}
	return nil
}
func tcp() error {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer l.Close()
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		io.Copy(c, c)
	}()
	c, err := net.DialTimeout("tcp", l.Addr().String(), 5*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(c, "ping"); err != nil {
		return err
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(c, buf); err != nil {
		return err
	}
	if string(buf) != "ping" {
		return fmt.Errorf("echo %q", buf)
	}
	return nil
}


func udp() error {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	client, err := net.DialUDP("udp4", nil, c.LocalAddr().(*net.UDPAddr))
	if err != nil {
		return err
	}
	defer client.Close()
	if _, err := client.Write([]byte("pong")); err != nil {
		return err
	}
	buf := make([]byte, 4)
	n, from, err := c.ReadFromUDP(buf)
	if err != nil {
		return err
	}
	if n != 4 || string(buf) != "pong" || from == nil {
		return fmt.Errorf("datagram n=%d from=%v data=%q", n, from, buf)
	}
	return nil
}


func unixRights() error {
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		return fmt.Errorf("socketpair: %w", err)
	}
	defer syscall.Close(pair[0])
	defer syscall.Close(pair[1])
	f, err := os.CreateTemp("", "smoke-rights")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.WriteString("rights-ok"); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Seek(0, 0); err != nil {
		f.Close()
		return err
	}
	if err := syscall.Sendmsg(pair[0], []byte("x"), syscall.UnixRights(int(f.Fd())), nil, 0); err != nil {
		f.Close()
		return fmt.Errorf("sendmsg: %w", err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	data := make([]byte, 1)
	oob := make([]byte, syscall.CmsgSpace(4))
	_, oobn, _, _, err := syscall.Recvmsg(pair[1], data, oob, 0)
	if err != nil {
		return fmt.Errorf("recvmsg: %w", err)
	}
	msgs, err := syscall.ParseSocketControlMessage(oob[:oobn])
	if err != nil || len(msgs) != 1 {
		return fmt.Errorf("parse control messages=%d: %w", len(msgs), err)
	}
	fds, err := syscall.ParseUnixRights(&msgs[0])
	if err != nil || len(fds) != 1 {
		return fmt.Errorf("parse rights fds=%v: %w", fds, err)
	}
	received := os.NewFile(uintptr(fds[0]), "received-rights")
	if received == nil {
		syscall.Close(fds[0])
		return fmt.Errorf("received nil file")
	}
	defer received.Close()
	got, err := io.ReadAll(received)
	if err != nil {
		return fmt.Errorf("read received fd: %w", err)
	}
	if string(got) != "rights-ok" {
		return fmt.Errorf("received %q", got)
	}
	return nil
}
func execEcho() error {
	out, err := exec.Command("/bin/echo", "child-ok").Output()
	if err != nil {
		return err
	}
	if string(out) != "child-ok\n" {
		return fmt.Errorf("echo output %q", out)
	}
	if strings.TrimSpace(string(out)) != "child-ok" {
		return fmt.Errorf("trimmed echo output %q", out)
	}
	return nil
}

func selfExec() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(exe) {
		return fmt.Errorf("executable path is not absolute: %q", exe)
	}
	cmd := exec.Command(exe, "--exit", "23", "child-argv")
	cmd.Env = append(os.Environ(), "COSMO_CHILD_ENV=child-env")
	cmd.Stdin = strings.NewReader("child-stdin\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return fmt.Errorf("child error %v", err)
	}
	if code := exitErr.ExitCode(); code != 23 {
		return fmt.Errorf("child exit code %d; stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if stdout.String() != "child-stdout-ok\n" || stderr.String() != "child-stderr-ok\n" {
		return fmt.Errorf("child stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	return nil
}
// recovered faults on a nil pointer, which needs working signal delivery.
func recovered() (err error) {
	defer func() {
		if recover() == nil {
			err = fmt.Errorf("nil dereference did not panic")
		}
	}()
	var p *int
	fmt.Println(*p)
	return nil
}
