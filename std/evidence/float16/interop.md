kind: interop
module: float16
result: pass
commit: 68f3361fc
source: 7406ddd9cb8a60f04d3da838ecce0ef4da2a1fe843d96fe79352561a2417e548
date: 2026-12-17
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" float16
measure: github.com/x448/float16 v0.8.4 through internal/goref/float16: 20,000 generated cases of the property test (conversions both ways, rounding and special values), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/float16/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/x448/float16 v0.8.4 through internal/goref/float16: 20,000 generated cases of the property test (conversions both ways, rounding and special values), every answer matched
```
