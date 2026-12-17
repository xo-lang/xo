kind: interop
module: http
result: pass
commit: f7864a916
source: 64bcb7dd99dcfc2db2e59b3fbf4c699766365fa833ff53ffb0204b791d1b2ce6
date: 2026-12-17
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" http
measure: Go's https CONNECT proxy in front of a Go https target, private CA: the Go client passed 4 cases (no auth, proxy auth, a refused 407); std/http's client leg pending (ds-2's #2087 step 2), 15s

Interop evidence (decision 0769): std/evidence/http/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http go1.26.11 through internal/goref/http: 20,000 generated cases of each of 5 reference properties (HTTP/1.1 requests, responses, both head field blocks, and chunked bodies and trailers), every answer matched
interop: Go https target 127.0.0.1:37015 behind Go https CONNECT proxy 127.0.0.1:44601
interop: skip std/evidence/http/interop/proxy/main.xo is not there yet (ds-2's #2087 step 2); the Go side passed 4 cases
measure: Go's https CONNECT proxy in front of a Go https target, private CA: the Go client passed 4 cases (no auth, proxy auth, a refused 407); std/http's client leg pending (ds-2's #2087 step 2)
```
