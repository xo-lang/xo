kind: gotests
module: cron
result: pass
commit: be43f0da1
source: 107c6924a5b3337549cc2ecf3d78545c7e7f69aabed4bbb25512eba73d16c880
date: 2026-12-01
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" cron
measure: 96 cases from 4 tables of Go's tests (go1.26.11, github.com/robfig/cron/v3 v3.0.1), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/cron/gotests/go) and the module (std/evidence/cron/gotests/main.xo), every result equal, error text included.

- github.com/robfig/cron/v3 spec_test.go TestActivation.tests (act): 29 cases, 0 skipped
- github.com/robfig/cron/v3 spec_test.go TestNext.runs (next): 58 cases, 0 skipped
- github.com/robfig/cron/v3 spec_test.go TestNextWithTz.runs (nextstd): 4 cases, 0 skipped
- github.com/robfig/cron/v3 parser_test.go TestParseScheduleErrors.tests (perr): 5 cases, 0 skipped

- arm64: 96 cases, 0 mismatches, 4ms
- llvm: 96 cases, 0 mismatches, 4ms
