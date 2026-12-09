kind: interop
module: simd
result: pass
commit: 40d83212f
source: 7f59aee386387afedb5340afb3ed49d063198d24e953022790b2445223838467
date: 2026-12-09
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" simd
measure: gonum's blas32 with Go go1.26.11 through internal/goref/simd: 2,000 generated cases of each of 1 reference properties (bulk add, sub and mul), every answer matched, 1s

Interop evidence (decision 0769): std/evidence/simd/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: gonum's blas32 with Go go1.26.11 through internal/goref/simd: 2,000 generated cases of each of 1 reference properties (bulk add, sub and mul), every answer matched
```
