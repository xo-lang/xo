kind: gotests
module: rate
result: pass
commit: 928b051b4
source: eede7c3d501b5b87715b454ed321faf04dd5b4afd759c33507da498fbf2ebc01
date: 2026-12-05
host: linux/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64" rate
measure: 12 cases from 1 table of Go's tests (go1.26.11, golang.org/x/time v0.16.0), 2 backends (arm64,llvm), 0 mismatches with Go, 1 element skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/rate/gotests/go) and the module (std/evidence/rate/gotests/main.xo), every result equal, error text included.

- golang.org/x/time/rate rate_test.go TestEvery.cases (every): 12 cases, 1 skipped

- arm64: 12 cases, 0 mismatches, 1ms
- llvm: 12 cases, 0 mismatches, 1ms
