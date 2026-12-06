kind: interop
module: http
result: pass
commit: 966fb0507
source: e5aa3748d9e8cffdf3185e7e9ab56266eb21c7ec356ceda515ce9f862c85089f
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" http
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/http/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched
```
