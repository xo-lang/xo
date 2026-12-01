kind: gotests
module: htmlparse
result: pass
commit: be43f0da1
source: 73ea3215f34e049f1cc26719336c27cdf243aeeca7c053c98aa619a31e7f1a65
date: 2026-12-01
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" htmlparse
measure: 251 cases from 4 tables of Go's tests (go1.26.11, golang.org/x/net v0.62.0), 2 backends (arm64,llvm), 0 mismatches with Go, 2 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/htmlparse/gotests/go) and the module (std/evidence/htmlparse/gotests/main.xo), every result equal, error text included.

- golang.org/x/net/html token_test.go tokenTests (render): 116 cases, 1 skipped
- golang.org/x/net/html token_test.go tokenTests (noscript): 116 cases, 1 skipped
- golang.org/x/net/html escape_test.go unescapeTests (render): 16 cases, 0 skipped
- golang.org/x/net/html parse_test.go TestParseFragmentForeignContentTemplates.srcs (render): 3 cases, 0 skipped

- arm64: 251 cases, 0 mismatches, 4ms
- llvm: 251 cases, 0 mismatches, 5ms
