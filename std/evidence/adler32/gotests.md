kind: gotests
module: adler32
result: pass
commit: dd979a3f8
source: 54f72531a5f1f9d4871ed16ac339b5540fa4923d347798343fae5b9fd33b15c3
date: 2026-12-17
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" adler32
measure: 32 cases from 1 table of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 11 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/adler32/gotests/go) and the module (std/evidence/adler32/gotests/main.xo), every result equal, error text included.

- hash/adler32 adler32_test.go golden (sum): 32 cases, 11 skipped

- arm64: 32 cases, 0 mismatches, 151ms
- llvm: 32 cases, 0 mismatches, 131ms
