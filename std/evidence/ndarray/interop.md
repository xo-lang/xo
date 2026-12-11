kind: interop
module: ndarray
result: pass
commit: 391c8c3f4
source: 44bcd81c2e17efeabc25766e4983645e14410ed7acc550ced90ca198d2d610c0
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" ndarray
measure: gonum's blas32 with Go go1.26.11 through internal/goref/ndarray: 2,000 generated cases of each of 1 reference properties (elementwise add, sub and mul), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/ndarray/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: gonum's blas32 with Go go1.26.11 through internal/goref/ndarray: 2,000 generated cases of each of 1 reference properties (elementwise add, sub and mul), every answer matched
```
