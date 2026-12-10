kind: gotests
module: csv
result: pass
commit: c8d39f952
source: a310800b0a103f3af3b3eb16dd9402bc54a9e6c6afd7a6e2e6c059f7345db379
date: 2026-12-10
host: linux/arm64 host 2
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 2" csv
measure: 65 cases from 1 table of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 3 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/csv/gotests/go) and the module (std/evidence/csv/gotests/main.xo), every result equal, error text included.

- encoding/csv reader_test.go readTests (read): 65 cases, 3 skipped

- arm64: 65 cases, 0 mismatches, 1ms
- llvm: 65 cases, 0 mismatches, 1ms
