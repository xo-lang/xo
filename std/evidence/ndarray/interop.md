kind: interop
module: ndarray
result: pass
commit: f1568a713
source: 72abc43ff69fbbe79b0c1b27162b35f08bcfdc80f551221df2a27b11e6570fd0
date: 2026-12-09
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" ndarray
measure: gonum's blas32 with Go go1.26.11 through internal/goref/ndarray: 2,000 generated cases of each of 1 reference properties (elementwise add, sub and mul), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/ndarray/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: gonum's blas32 with Go go1.26.11 through internal/goref/ndarray: 2,000 generated cases of each of 1 reference properties (elementwise add, sub and mul), every answer matched
```
