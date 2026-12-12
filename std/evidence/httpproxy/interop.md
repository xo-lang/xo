kind: interop
module: httpproxy
result: pass
commit: 0b772d824
source: 4a2b6438395c345d70b89079bca14f0d8a8f68e2bb0e0b959877188f4b9afd6d
date: 2026-12-12
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" httpproxy
measure: golang.org/x/net/http/httpproxy v0.62.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (proxy_func answers as golang.org/x/net's httpproxy), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/httpproxy/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/net/http/httpproxy v0.62.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (proxy_func answers as golang.org/x/net's httpproxy), every answer matched
```
