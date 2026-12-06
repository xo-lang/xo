kind: interop
module: hpke
result: pass
commit: e96a8edd2
source: fe5b18835b7ceb5cb22da5471136f8d9ffeb59dc0fee432b71aeb9131c78478c
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" hpke
measure: Go's crypto/hpke go1.26.11 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/hpke opens and exports as Go's crypto/hpke), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/hpke/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's crypto/hpke go1.26.11 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/hpke opens and exports as Go's crypto/hpke), every answer matched
```
