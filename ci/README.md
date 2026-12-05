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

## Non-security lint maintenance

The checked-in UniFFI Go binding has local Go-compatibility and style changes.
If the binding is regenerated, retain the defined `RustBuffer` type and C-boundary
conversions, omit unused receiver names, and use lower-case diagnostic sentences.
Run the native round-trip tests above after regeneration; the ABI and callback
contracts must remain unchanged.

Connection-manager error sentinels use `Err...` names. The earlier `ERROR_...`
names remain aliases of the same values so existing callers and comparisons work.
The unused Cassandra group helper and redundant address/dereference expressions
have been removed. No linter check is disabled.

Six diagnostic strings in the signed-token helpers now start with lower-case
letters. Only their wording changes; signing, validation, control flow and error
handling remain unchanged.

The unfiltered Staticcheck 0.8.2 run on Go 1.26.11 still reports two existing
unused-error diagnostics (SA4006) in `cmd/api/message.go` and
`mediator/peerdid.go`. Their remediation is outside this non-security cleanup.
Staticcheck therefore still exits nonzero; no check is filtered or disabled.
The full Go race suite is a separate check and passes.
