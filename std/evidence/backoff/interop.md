kind: interop
module: backoff
result: pass
commit: 7cda5cadf
source: 1490673e0a86031367cf9238ee751597caa3c71eddfd9299619f037af8e7a787
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" backoff
measure: github.com/cenkalti/backoff/v4 v4.3.0 through internal/goref/backoff: 20,000 generated cases of the property test (NextBackOff sequences with Reset and Stop on drawn settings), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/backoff/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/cenkalti/backoff/v4 v4.3.0 through internal/goref/backoff: 20,000 generated cases of the property test (NextBackOff sequences with Reset and Stop on drawn settings), every answer matched
```
