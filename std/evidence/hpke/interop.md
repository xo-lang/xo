kind: interop
module: hpke
result: pass
commit: 5490e2dd4
source: 00fd38f67d6760aa2d4b699ba7810310a066f6cce5d9f622b072507cefd262da
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" hpke
measure: Go's crypto/hpke go1.26.11 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/hpke opens and exports as Go's crypto/hpke), every answer matched, 7s

Interop evidence (decision 0769): std/evidence/hpke/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's crypto/hpke go1.26.11 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/hpke opens and exports as Go's crypto/hpke), every answer matched
```
