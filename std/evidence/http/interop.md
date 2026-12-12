kind: interop
module: http
result: pass
commit: 96b00d4f8
source: 9a0c4008c612e96922115ceabb7a5773bcb1a01e4eb642ca25291ece1f40e28d
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" http
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched, 15s

Interop evidence (decision 0769): std/evidence/http/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched
```
