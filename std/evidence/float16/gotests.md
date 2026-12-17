kind: gotests
module: float16
result: pass
commit: 68f3361fc
source: 7406ddd9cb8a60f04d3da838ecce0ef4da2a1fe843d96fe79352561a2417e548
date: 2026-12-17
host: linux/arm64 host 4
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 4" float16
measure: 456 cases from 2 tables of Go's tests (go1.26.11, github.com/x448/float16 v0.8.4), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/float16/gotests/go) and the module (std/evidence/float16/gotests/main.xo), every result equal, error text included.

- github.com/x448/float16 float16_test.go wantF32toF16bits (f32to16): 228 cases, 0 skipped
- github.com/x448/float16 float16_test.go wantF32toF16bits (f16to32): 228 cases, 0 skipped

- arm64: 456 cases, 0 mismatches, 1ms
- llvm: 456 cases, 0 mismatches, 1ms
