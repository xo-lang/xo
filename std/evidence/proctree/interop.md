kind: interop
module: proctree
result: pass
commit: 5bc100489
source: 0ec21178f72227ffd8f0f95e774d4b471ca2cb5f8f5f53d5c95eae569f68764e
date: 2026-12-12
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" proctree
measure: Go's os/exec go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (spawn carries generated argument and environment bytes), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/proctree/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's os/exec go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (spawn carries generated argument and environment bytes), every answer matched
```
