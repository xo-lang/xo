kind: interop
module: httpproxy
result: pass
commit: e96a8edd2
source: b02b2ba3f000b546a302ad509c667e53d8e451137d1939617666e11990b1b923
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" httpproxy
measure: golang.org/x/net/http/httpproxy v0.62.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (proxy_func answers as golang.org/x/net's httpproxy), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/httpproxy/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/net/http/httpproxy v0.62.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (proxy_func answers as golang.org/x/net's httpproxy), every answer matched
```
