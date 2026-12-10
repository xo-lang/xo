kind: gotests
module: cli
result: pass
commit: c8d39f952
source: 4ba751e4a9898878f24bae34f1b1780bcaf3300f77cc8ad8eab6e3e3cef4112c
date: 2026-12-10
host: linux/arm64 host 2
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 2" cli
measure: 5 cases from 1 table of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/cli/gotests/go) and the module (std/evidence/cli/gotests/main.xo), every result equal, error text included.

- flag flag_test.go TestExitCode.tests (exit): 5 cases, 0 skipped

- arm64: 5 cases, 0 mismatches, 1ms
- llvm: 5 cases, 0 mismatches, 1ms
