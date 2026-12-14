kind: interop
module: float16
result: pass
commit: c86f939c9
source: aa4867401d4595c564f1b75283bae708d9ed236973e71df98e6d7f1517944984
date: 2026-12-14
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" float16
measure: github.com/x448/float16 v0.8.4 through internal/goref/float16: 20,000 generated cases of the property test (conversions both ways, rounding and special values), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/float16/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/x448/float16 v0.8.4 through internal/goref/float16: 20,000 generated cases of the property test (conversions both ways, rounding and special values), every answer matched
```
