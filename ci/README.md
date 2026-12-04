# Native library used by Go tests

The Go package links `didcomm/lib/libdidcomm_uniffi.so`. The test workflow
builds this dependency from `esatus/didcomm-rust` at
`69c53f03901db2f79058b7ef1ff9da63c01fb30f`, using Rust 1.100.1 and the adjacent
Cargo lockfile. The lockfile belongs in that source checkout's `uniffi/`
directory. `cargo build --release --locked` prevents an implicit dependency
update during CI.

After copying the resulting shared library into `didcomm/lib/`, run:

```sh
export CGO_ENABLED=1 LD_LIBRARY_PATH="$PWD/didcomm/lib"
go test -mod=mod -race -count=1 -timeout=90s ./...
```

The RustBuffer tests exercise native allocation, binary and UTF-8 round trips,
and freeing buffers. The binding initialization also checks UniFFI checksums.
Updating the native source or Cargo dependencies requires rerunning this suite.
This test build does not change the service Dockerfile or its deployed image.
