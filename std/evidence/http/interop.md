kind: interop
module: http
result: pass
commit: f414b4281
source: f7f61562a083b71fd11a589f4eb551c59bb60cd3297dc2ec8e3498ccdb27408f
date: 2026-12-13
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" http
measure: Go's https CONNECT proxy in front of a Go https target, private CA: the Go client passed 4 cases (no auth, proxy auth, a refused 407); std/http's client leg pending (ds-2's #2087 step 2), 10s

Interop evidence (decision 0769): std/evidence/http/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 4 reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched
interop: Go https target 127.0.0.1:35645 behind Go https CONNECT proxy 127.0.0.1:33359
interop: skip std/evidence/http/interop/proxy/main.xo is not there yet (ds-2's #2087 step 2); the Go side passed 4 cases
measure: Go's https CONNECT proxy in front of a Go https target, private CA: the Go client passed 4 cases (no auth, proxy auth, a refused 407); std/http's client leg pending (ds-2's #2087 step 2)
```
