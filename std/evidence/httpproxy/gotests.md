kind: gotests
module: httpproxy
result: pass
commit: 0b772d824
source: 4a2b6438395c345d70b89079bca14f0d8a8f68e2bb0e0b959877188f4b9afd6d
date: 2026-12-12
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" httpproxy
measure: 79 cases from 3 tables of Go's tests (go1.26.11, golang.org/x/net v0.62.0), 2 backends (arm64,llvm), 0 mismatches with Go, 1 element skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/httpproxy/gotests/go) and the module (std/evidence/httpproxy/gotests/main.xo), every result equal, error text included.

- golang.org/x/net/http/httpproxy proxy_test.go UseProxyTests (use): 27 cases, 0 skipped
- golang.org/x/net/http/httpproxy proxy_test.go UseProxyTests (useall): 27 cases, 0 skipped
- golang.org/x/net/http/httpproxy proxy_test.go proxyForURLTests (forurl): 25 cases, 1 skipped

- arm64: 79 cases, 0 mismatches, 4ms
- llvm: 79 cases, 0 mismatches, 4ms
