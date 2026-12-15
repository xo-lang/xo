kind: gotests
module: httpproxy
result: pass
commit: b75257c61
source: f7a361a2128dd028ef81c3ccf3dc76e51725afdc4ad021569121cef693993b27
date: 2026-12-15
host: linux/arm64 host 3
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 3" httpproxy
measure: 79 cases from 3 tables of Go's tests (go1.26.11, golang.org/x/net v0.62.0), 2 backends (arm64,llvm), 0 mismatches with Go, 1 element skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/httpproxy/gotests/go) and the module (std/evidence/httpproxy/gotests/main.xo), every result equal, error text included.

- golang.org/x/net/http/httpproxy proxy_test.go UseProxyTests (use): 27 cases, 0 skipped
- golang.org/x/net/http/httpproxy proxy_test.go UseProxyTests (useall): 27 cases, 0 skipped
- golang.org/x/net/http/httpproxy proxy_test.go proxyForURLTests (forurl): 25 cases, 1 skipped

- arm64: 79 cases, 0 mismatches, 1ms
- llvm: 79 cases, 0 mismatches, 1ms
