kind: interop
module: http
result: pass
commit: 595c746f0
source: 8e5b17a20c82fc2e0220e5f56560c93bbfd67b5a6197b94b73da059e85e5c17a
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" http
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched, 12s

Interop evidence (decision 0769): std/evidence/http/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched
```
