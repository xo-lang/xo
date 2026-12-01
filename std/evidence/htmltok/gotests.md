kind: gotests
module: htmltok
result: pass
commit: a0deb0455
source: 77e6acbc9c11dd1b8587d9c9156b904db0539a8bc4c73ed4848124c86f6f9754
date: 2026-12-01
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" htmltok
measure: 248 cases from 3 tables of Go's tests (go1.26.11, golang.org/x/net v0.62.0), 2 backends (arm64,llvm), 0 mismatches with Go, 2 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/htmltok/gotests/go) and the module (std/evidence/htmltok/gotests/main.xo), every result equal, error text included.

- golang.org/x/net/html token_test.go tokenTests (tokens): 116 cases, 1 skipped
- golang.org/x/net/html token_test.go tokenTests (raw): 116 cases, 1 skipped
- golang.org/x/net/html escape_test.go unescapeTests (unescape): 16 cases, 0 skipped

- arm64: 248 cases, 0 mismatches, 4ms
- llvm: 248 cases, 0 mismatches, 4ms
