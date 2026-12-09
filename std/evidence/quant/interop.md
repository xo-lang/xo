kind: interop
module: quant
result: pass
commit: 40d83212f
source: 1c32d10670a776f9158efd66fc64b47bdec4d27f8ef48f19fc3703b5d65307b0
date: 2026-12-09
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" quant
measure: Python's ml_dtypes 0.5.4 tables through internal/goref/quant with Go go1.26.11: 2,000 generated cases of each of 1 reference properties (float8 decode), every answer matched, 1s

Interop evidence (decision 0769): std/evidence/quant/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Python's ml_dtypes 0.5.4 tables through internal/goref/quant with Go go1.26.11: 2,000 generated cases of each of 1 reference properties (float8 decode), every answer matched
```
