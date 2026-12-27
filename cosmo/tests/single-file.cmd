@echo off
setlocal
if "%~2"=="" (
  echo usage: single-file.cmd GO.COM NEW_DIRECTORY 1>&2
  exit /b 2
)
set "compiler=%~f1"
mkdir "%~2" || exit /b 1
pushd "%~2" || exit /b 1
set GOENV=off
set GOPROXY=off
set GOARCH=
set GOOS=
set GOROOT=
set GOFLAGS=
set COSMOPOLITAN_INIT_ZIPOS=
>go.mod echo module example.org/probe
>>go.mod echo go 1.28
>main.go echo package main
>>main.go echo import ("fmt"; "runtime")
>>main.go echo func main() { fmt.Println("PASS", runtime.GOARCH) }
"%compiler%" tool compile -V=full || goto fail
"%compiler%" build -o probe.com . || goto fail
.\probe.com >result.txt || goto fail
set "result="
set /p result=<result.txt
if not "%result%"=="PASS amd64" goto fail
type result.txt
popd
exit /b 0
:fail
popd
exit /b 1
