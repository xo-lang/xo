kind: interop
module: deque
result: pass
commit: 906460de9
source: f17015181d59f9bb234d9c0e9dbd788aaa75883cc549df60d555ea829cb6c49a
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" deque
measure: Go's container/list go1.26.11 through internal/goref/deque: 20,000 generated cases of the property test (operation sequences on both ends and their answers), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/deque/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's container/list go1.26.11 through internal/goref/deque: 20,000 generated cases of the property test (operation sequences on both ends and their answers), every answer matched
```
