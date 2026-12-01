kind: gotests
module: time
result: pass
commit: be43f0da1
source: d0d13573432eb13e356ca39969a91ad1c5c9ac7f4f5b6458dd5c284b96e6019c
date: 2026-12-01
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" time
measure: 19 cases from 1 table of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 2 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/time/gotests/go) and the module (std/evidence/time/gotests/main.xo), every result equal, error text included.

- time time_test.go dateTests (date): 19 cases, 2 skipped

- arm64: 19 cases, 0 mismatches, 6ms
- llvm: 19 cases, 0 mismatches, 4ms
