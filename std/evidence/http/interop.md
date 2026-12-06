kind: interop
module: http
result: pass
commit: 4aaf1ef62
source: 9a2183ce3bce95f5b2d9738cdad96d8b628a4ff95dbdc8e218b03b7c213ba089
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" http
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched, 10s

Interop evidence (decision 0769): std/evidence/http/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched
```
