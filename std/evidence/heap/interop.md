kind: interop
module: heap
result: pass
commit: 662b55b4d
source: e168e8eed85b199d9a02ee6d0c6f1982fb69cc99d3569c5740a630a5882a0cf0
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" heap
measure: Go's container/heap go1.26.11 through internal/goref/heap: 20,000 generated cases of the property test (push, pop, fix and remove sequences, order and answers), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/heap/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's container/heap go1.26.11 through internal/goref/heap: 20,000 generated cases of the property test (push, pop, fix and remove sequences, order and answers), every answer matched
```
