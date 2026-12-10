kind: gotests
module: archive
result: pass
commit: 0b879d80a
source: 52e73e943fa848d6e38cef79dcead49b2776d02cfc05dd6fae8480b4e1d15f55
date: 2026-12-10
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" archive
measure: 65 cases from 2 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 3 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/archive/gotests/go) and the module (std/evidence/archive/gotests/main.xo), every result equal, error text included.

- archive/tar reader_test.go TestReader.vectors (tar): 33 cases, 0 skipped
- archive/zip reader_test.go tests (zip): 32 cases, 3 skipped

- arm64: 65 cases, 0 mismatches, 5ms
- llvm: 65 cases, 0 mismatches, 6ms
