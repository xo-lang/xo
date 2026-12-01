kind: gotests
module: timego
result: pass
commit: be43f0da1
source: 18286cfdf4a0b961af25b0361d5e4352b04064ce75db51643864ae2ed4d39de3
date: 2026-12-01
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" timego
measure: 192 cases from 8 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/timego/gotests/go) and the module (std/evidence/timego/gotests/main.xo), every result equal, error text included.

- time format_test.go formatTests (format): 29 cases, 0 skipped
- time format_test.go parseTests (parse): 68 cases, 0 skipped
- time format_test.go rubyTests (parse): 4 cases, 0 skipped
- time format_test.go parseErrorTests (parse): 36 cases, 0 skipped
- time format_test.go secondsTimeZoneOffsetTests (parse): 9 cases, 0 skipped
- time format_test.go dayOutOfRangeTests (ansic): 27 cases, 0 skipped
- time format_test.go monthOutOfRangeTests (month): 3 cases, 0 skipped
- time format_test.go longFractionalDigitsTests (rfc3339): 16 cases, 0 skipped

- arm64: 192 cases, 0 mismatches, 4ms
- llvm: 192 cases, 0 mismatches, 6ms
