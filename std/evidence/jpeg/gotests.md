kind: gotests
module: jpeg
result: pass
commit: 595c746f0
source: d3c8bcd2894d3b96ed09199c0397ec511f6a4ec3aee289edfe2931a8138b9775
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 2" jpeg
measure: 26 cases from 3 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/jpeg/gotests/go) and the module (std/evidence/jpeg/gotests/main.xo), every result equal, error text included.

- image/jpeg reader_test.go TestDecodeProgressive.testCases (decode): 10 cases, 0 skipped
- image/jpeg reader_test.go TestDecodeProgressive.testCases (decode): 10 cases, 0 skipped
- image/jpeg writer_test.go testCase (encode): 6 cases, 0 skipped

- arm64: 26 cases, 0 mismatches, 18ms
- llvm: 26 cases, 0 mismatches, 17ms
