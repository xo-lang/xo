kind: interop
module: width
result: pass
commit: 233e91faf
source: 0b1c1107fc4e722e91e7a8d41f6774988eabbd5345b40a9016f54d7f3f4d4acc
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" width
measure: golang.org/x/text/width v0.43.0 through internal/goref/width: 20,000 generated cases of the property test (kinds, Fold, Narrow and Widen of generated text), every answer matched, 8s

Interop evidence (decision 0769): std/evidence/width/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/text/width v0.43.0 through internal/goref/width: 20,000 generated cases of the property test (kinds, Fold, Narrow and Widen of generated text), every answer matched
```
