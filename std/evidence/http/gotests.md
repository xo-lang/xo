kind: gotests
module: http
result: pass
commit: b75257c61
source: dbc38831f081a31d6249a525c4ee1953064679c8ad653bc52ad2ef838f8222c0
date: 2026-12-15
host: linux/arm64 host 2
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 2" http
measure: 244 cases from 5 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 1 element skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/http/gotests/go) and the module (std/evidence/http/gotests/main.xo), every result equal, error text included.

- net/url url_test.go urltests (parse_url): 61 cases, 0 skipped
- net/url url_test.go TestParseErrors.tests (parse_url): 44 cases, 0 skipped
- net/url url_test.go TestParseStrictIpv6.tests (parse_url): 3 cases, 0 skipped
- net/url url_test.go parseRequestURLTests (parse_url): 43 cases, 1 skipped
- net/url url_test.go resolveReferenceTests (parse_url): 93 cases, 0 skipped

- arm64: 244 cases, 0 mismatches, 1ms
- llvm: 244 cases, 0 mismatches, 1ms
