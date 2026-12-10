kind: gotests
module: time
result: pass
commit: 4bbdcf201
source: 8ef1b79fe4e191a4225e49127171b656b4a79a67a7cf2c709c95d678191d7298
date: 2026-12-09
host: linux/arm64 host 2
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 2" time
measure: 19 cases from 1 table of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 2 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/time/gotests/go) and the module (std/evidence/time/gotests/main.xo), every result equal, error text included.

- time time_test.go dateTests (date): 19 cases, 2 skipped

- arm64: 19 cases, 0 mismatches, 1ms
- llvm: 19 cases, 0 mismatches, 1ms
