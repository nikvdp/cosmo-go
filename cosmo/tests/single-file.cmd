@echo off
setlocal
if "%~2"=="" (
  echo usage: single-file.cmd GO.EXE NEW_DIRECTORY [https] 1>&2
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
if /i not "%~3"=="https" goto done
set GOPROXY=https://proxy.golang.org
set GOSUMDB=sum.golang.org
set SSL_CERT_DIR=
set SSL_CERT_FILE=
set GOMODCACHE=%CD%\modules
>>go.mod echo require github.com/atotto/clipboard v0.1.4
>imports.go echo package main
>>imports.go echo import _ "github.com/atotto/clipboard"
"%compiler%" mod tidy || goto fail
if not exist go.sum goto fail
"%compiler%" mod verify || goto fail
set SSL_CERT_FILE=%CD%\missing.pem
set GOMODCACHE=%CD%\untrusted
"%compiler%" mod download github.com/atotto/clipboard@v0.1.4 2>untrusted.txt
if not errorlevel 1 goto fail
setlocal EnableDelayedExpansion
set "failure="
set /p failure=<untrusted.txt
if "!failure:certificate signed by unknown authority=!"=="!failure!" goto fail
echo PASS rejected untrusted certificate
endlocal
:done
popd
exit /b 0
:fail
popd
exit /b 1
