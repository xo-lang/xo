kind: interop
module: httpproxy
result: pass
commit: 595c746f0
source: 2383aef19523a0e76c18b3b0d5736e36e74e5b95fe2c3c179fc1aef5dd2585fd
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" httpproxy
measure: golang.org/x/net/http/httpproxy v0.62.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (proxy_func answers as golang.org/x/net's httpproxy), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/httpproxy/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/net/http/httpproxy v0.62.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (proxy_func answers as golang.org/x/net's httpproxy), every answer matched
```
