kind: interop
module: quant
result: pass
commit: e40845618
source: 51afce66afcc09cfe56970354f5c128c8964f9532cf4057b0d17450209358e36
date: 2026-12-18
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" quant
measure: Python's ml_dtypes 0.5.4 tables through internal/goref/quant with Go go1.26.11: 2,000 generated cases of each of 1 reference properties (float8 decode), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/quant/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Python's ml_dtypes 0.5.4 tables through internal/goref/quant with Go go1.26.11: 2,000 generated cases of each of 1 reference properties (float8 decode), every answer matched
```
