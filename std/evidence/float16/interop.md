kind: interop
module: float16
result: pass
commit: 7cda5cadf
source: e404dad83b3ff566c944b9e8e11289f4fb23936843e07453c7efe29a7ddebf2b
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" float16
measure: github.com/x448/float16 v0.8.4 through internal/goref/float16: 20,000 generated cases of the property test (conversions both ways, rounding and special values), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/float16/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/x448/float16 v0.8.4 through internal/goref/float16: 20,000 generated cases of the property test (conversions both ways, rounding and special values), every answer matched
```
