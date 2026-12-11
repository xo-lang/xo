kind: interop
module: http
result: pass
commit: 0b772d824
source: 928914946a874f133fdfca3e60b93f9ea4a5e4a83fc2e18fb215acfc30f65aa8
date: 2026-12-11
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" http
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/http/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched
```
