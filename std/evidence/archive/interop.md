kind: interop
module: archive
result: pass
commit: bbd646dbe
source: 41825f95e2b30c9c9960c549378b73ce5f8e02ce0762000dc4f84c34bfb28954
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" archive
measure: Go's archive/tar and archive/zip go1.26.11 through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched, 9s

Interop evidence (decision 0769): std/evidence/archive/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's archive/tar and archive/zip go1.26.11 through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched
```
