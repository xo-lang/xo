kind: interop
module: htmltok
result: pass
commit: 393e88930
source: 77e6acbc9c11dd1b8587d9c9156b904db0539a8bc4c73ed4848124c86f6f9754
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" htmltok
measure: golang.org/x/net/html v0.62.0 through internal/goref/htmltok: 20,000 generated cases of the property test (token streams of generated and mutated HTML), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/htmltok/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/net/html v0.62.0 through internal/goref/htmltok: 20,000 generated cases of the property test (token streams of generated and mutated HTML), every answer matched
```
