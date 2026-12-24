package main
import (
 "fmt"
 "io"
 "net/http"
 "os"
 "strings"
 "time"
)
func main() {
 client:=http.Client{Timeout:3*time.Second}
 for range 30 {
  resp,err:=client.Get("http://127.0.0.1:18181/get?proof=cosmo")
  if err!=nil { time.Sleep(time.Second);continue }
  b,err:=io.ReadAll(resp.Body); resp.Body.Close()
  fmt.Println(resp.Status,string(b))
  if err!=nil || resp.StatusCode!=200 || !strings.Contains(string(b),os.Args[1]) {os.Exit(1)}
  return
 }
 panic("no HTTP response")
}
