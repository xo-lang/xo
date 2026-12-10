kind: gotests
module: charset
result: pass
commit: c8d39f952
source: 4d2081ffec2411695149d5f663c86a74cf384004e18f6de3e1e716dc8c85257e
date: 2026-12-10
host: linux/arm64 host 2
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 2" charset
measure: 14 cases from 4 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/charset/gotests/go) and the module (std/evidence/charset/gotests/main.xo), every result equal, error text included.

- unicode/utf16 utf16_test.go encodeTests (encode): 3 cases, 0 skipped
- unicode/utf16 utf16_test.go encodeTests (decode): 3 cases, 0 skipped
- unicode/utf16 utf16_test.go decodeTests (decode): 4 cases, 0 skipped
- unicode/utf16 utf16_test.go decodeTests (encode): 4 cases, 0 skipped

- arm64: 14 cases, 0 mismatches, 1ms
- llvm: 14 cases, 0 mismatches, 1ms
