kind: interop
module: archive
result: pass
commit: 2ecfc7cfc
source: 6aefee57002b9ff5fcfb0a5ba763e774a8119dd04d4ed057aa3e377a9baeb8ef
date: 2026-12-17
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" archive
measure: Go's archive/tar and archive/zip go1.26.11 through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/archive/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's archive/tar and archive/zip go1.26.11 through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched
```
