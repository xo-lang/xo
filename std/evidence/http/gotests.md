kind: gotests
module: http
result: pass
commit: 595c746f0
source: 8e5b17a20c82fc2e0220e5f56560c93bbfd67b5a6197b94b73da059e85e5c17a
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 2" http
measure: 244 cases from 5 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 1 element skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/http/gotests/go) and the module (std/evidence/http/gotests/main.xo), every result equal, error text included.

- net/url url_test.go urltests (parse_url): 61 cases, 0 skipped
- net/url url_test.go TestParseErrors.tests (parse_url): 44 cases, 0 skipped
- net/url url_test.go TestParseStrictIpv6.tests (parse_url): 3 cases, 0 skipped
- net/url url_test.go parseRequestURLTests (parse_url): 43 cases, 1 skipped
- net/url url_test.go resolveReferenceTests (parse_url): 93 cases, 0 skipped

- arm64: 244 cases, 0 mismatches, 7ms
- llvm: 244 cases, 0 mismatches, 7ms
