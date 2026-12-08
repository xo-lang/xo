kind: gotests
module: path
result: pass
commit: 0c63be223
source: ce2f3e38e58e62eddd6bc3738cf0504b8b3ac4361a0e251b4fc9a9e6c9f9716e
date: 2026-12-08
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" path
measure: 170 cases from 8 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/path/gotests/go) and the module (std/evidence/path/gotests/main.xo), every result equal, error text included.

- path path_test.go cleantests (clean): 36 cases, 0 skipped
- path path_test.go cleantests (clean): 36 cases, 0 skipped
- path path_test.go splittests (split): 5 cases, 0 skipped
- path path_test.go exttests (ext): 5 cases, 0 skipped
- path path_test.go basetests (base): 11 cases, 0 skipped
- path path_test.go dirtests (dir): 13 cases, 0 skipped
- path path_test.go isAbsTests (abs): 8 cases, 0 skipped
- path match_test.go matchTests (match): 56 cases, 0 skipped

- arm64: 170 cases, 0 mismatches, 6ms
- llvm: 170 cases, 0 mismatches, 7ms
