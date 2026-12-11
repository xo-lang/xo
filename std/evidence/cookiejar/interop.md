kind: interop
module: cookiejar
result: pass
commit: 02975987d
source: 095a3aae77ad4034cbc72fb56c06703048585494cda2e8cec6924a433be91268
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" cookiejar
measure: Go's net/http/cookiejar over golang.org/x/net/publicsuffix v0.62.0 through internal/goref/cookiejar: 20,000 generated cases of the property test (Set-Cookie sequences and the cookies each URL gets), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/cookiejar/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http/cookiejar over golang.org/x/net/publicsuffix v0.62.0 through internal/goref/cookiejar: 20,000 generated cases of the property test (Set-Cookie sequences and the cookies each URL gets), every answer matched
```
