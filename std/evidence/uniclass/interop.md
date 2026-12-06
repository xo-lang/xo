kind: interop
module: uniclass
result: pass
commit: e96a8edd2
source: 69af33c298e32d953cfc9b5b2c755df4044c8dde1a24716c2addac84940410b6
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" uniclass
measure: Go's regexp/syntax class tables go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/uniclass answers as Go's regexp class tables (reference internal/goref/uniclass)), every answer matched, 1s

Interop evidence (decision 0769): std/evidence/uniclass/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's regexp/syntax class tables go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/uniclass answers as Go's regexp class tables (reference internal/goref/uniclass)), every answer matched
```
