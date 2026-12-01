kind: gotests
module: uniclass
result: pass
commit: a0deb0455
source: 69af33c298e32d953cfc9b5b2c755df4044c8dde1a24716c2addac84940410b6
date: 2026-12-01
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" uniclass
measure: 74 cases from 2 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/uniclass/gotests/go) and the module (std/evidence/uniclass/gotests/main.xo), every result equal, error text included.

- unicode script_test.go inCategoryTest (class): 39 cases, 0 skipped
- unicode script_test.go inPropTest (class): 35 cases, 0 skipped

- arm64: 74 cases, 0 mismatches, 4ms
- llvm: 74 cases, 0 mismatches, 4ms
