## Ports {#ports}

Go now supports Cosmopolitan Libc as an experimental port, with `GOOS=cosmo`
on `GOARCH=amd64` and `GOARCH=arm64`. A build produces one native APE for
the selected architecture and requires external linking with a matching
Cosmopolitan SDK. See the [cgo documentation](/cmd/cgo) for the tested SDK,
toolchain, and loader requirements.
