kind: interop
module: ndarray
result: pass
commit: 44e33845f
source: 2ae78a90505beea12b5ccacb20c6a59326309c1b99c2e1e6f550086b7759ca70
date: 2026-12-09
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" ndarray
measure: gonum's blas32 with Go go1.26.11 through internal/goref/ndarray: 2,000 generated cases of each of 1 reference properties (elementwise add, sub and mul), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/ndarray/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: gonum's blas32 with Go go1.26.11 through internal/goref/ndarray: 2,000 generated cases of each of 1 reference properties (elementwise add, sub and mul), every answer matched
```
