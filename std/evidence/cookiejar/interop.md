kind: interop
module: cookiejar
result: pass
commit: ffcffe825
source: d2f0e16e842c947d6b4269bc216385d9494ed85858cc9d4be4c9f5b2eaa850da
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" cookiejar
measure: Go's net/http/cookiejar over golang.org/x/net/publicsuffix v0.62.0 through internal/goref/cookiejar: 20,000 generated cases of the property test (Set-Cookie sequences and the cookies each URL gets), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/cookiejar/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http/cookiejar over golang.org/x/net/publicsuffix v0.62.0 through internal/goref/cookiejar: 20,000 generated cases of the property test (Set-Cookie sequences and the cookies each URL gets), every answer matched
```
