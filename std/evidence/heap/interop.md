kind: interop
module: heap
result: pass
commit: f7ee6fc14
source: 1e1b1421a2c28d503cbc891ebfc88b50e62b61ded512409dbbf6d69076545408
date: 2026-12-17
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" heap
measure: Go's container/heap go1.26.11 through internal/goref/heap: 20,000 generated cases of the property test (push, pop, fix and remove sequences, order and answers), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/heap/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's container/heap go1.26.11 through internal/goref/heap: 20,000 generated cases of the property test (push, pop, fix and remove sequences, order and answers), every answer matched
```
