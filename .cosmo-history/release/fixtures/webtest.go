package main

import (
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "strings"
 "syscall"
 "time"
)

func main() {
 app, want := os.Args[1], os.Args[2]
 cmd:=exec.Command(app,os.Args[3:]...)
 cmd.Stdout,cmd.Stderr=os.Stdout,os.Stderr
 if err:=cmd.Start(); err!=nil {panic(err)}
 defer cmd.Process.Kill()
 client:=http.Client{Timeout:time.Second*3}
 for range 30 {
  resp,err:=client.Get("http://127.0.0.1:18181/get?proof=cosmo")
  if err!=nil {time.Sleep(time.Second);continue}
  b,err:=io.ReadAll(resp.Body);resp.Body.Close()
  fmt.Println(resp.Status,string(b))
  if err!=nil || resp.StatusCode!=200 || !strings.Contains(string(b),want){panic("wrong response")}
  if err=cmd.Process.Signal(syscall.SIGTERM);err!=nil {panic(err)}
  if err=cmd.Wait();err!=nil {panic(err)}
  fmt.Println("SERVER-EXIT=0")
  return
 }
 panic("server not ready")
}
