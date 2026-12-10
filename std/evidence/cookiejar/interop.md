kind: interop
module: cookiejar
result: pass
commit: c8d39f952
source: 896e03188021ef1ef0b0c48da8a6de7603b0e4e47905924e45efde26fa9854d7
date: 2026-12-10
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" cookiejar
measure: Go's net/http/cookiejar over golang.org/x/net/publicsuffix v0.62.0 through internal/goref/cookiejar: 20,000 generated cases of the property test (Set-Cookie sequences and the cookies each URL gets), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/cookiejar/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http/cookiejar over golang.org/x/net/publicsuffix v0.62.0 through internal/goref/cookiejar: 20,000 generated cases of the property test (Set-Cookie sequences and the cookies each URL gets), every answer matched
```
