@echo off
setlocal
if "%~3"=="" (
  echo usage: check.cmd TRUST_BINARY FIXTURE_DIRECTORY LOOPBACK_HTTPS_URL 1>&2
  exit /b 2
)
set "binary=%~f1"
set "fixtures=%~f2"
set "url=%~3"
set SSL_CERT_FILE=
set SSL_CERT_DIR=
set GODEBUG=
"%binary%" self-test || exit /b 1
"%binary%" check https://proxy.golang.org/ proxy.golang.org system ok || exit /b 1
"%binary%" check "%url%" valid.testing.golang.invalid "file:%fixtures%\root.pem" ok || exit /b 1
"%binary%" check "%url%" expired.testing.golang.invalid "file:%fixtures%\root.pem" expired || exit /b 1
"%binary%" check "%url%" wrong.testing.golang.invalid "file:%fixtures%\root.pem" hostname || exit /b 1
"%binary%" check "%url%" untrusted-leaf.testing.golang.invalid "file:%fixtures%\root.pem" unknown || exit /b 1
set "SSL_CERT_FILE=%fixtures%\untrusted.pem"
set "SSL_CERT_DIR=%fixtures%\missing"
"%binary%" check "%url%" valid.testing.golang.invalid system unknown || exit /b 1
"%binary%" check https://proxy.golang.org/ proxy.golang.org system unknown || exit /b 1
"%binary%" check "%url%" valid.testing.golang.invalid "file:%fixtures%\root.pem" ok || exit /b 1
set SSL_CERT_FILE=
set SSL_CERT_DIR=
set GODEBUG=x509usefallbackroots=1
"%binary%" check "%url%" valid.testing.golang.invalid "fallback:%fixtures%\root.pem" ok || exit /b 1
set GODEBUG=
exit /b 0
