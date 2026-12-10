kind: interop
module: archive
result: pass
commit: 0b879d80a
source: 52e73e943fa848d6e38cef79dcead49b2776d02cfc05dd6fae8480b4e1d15f55
date: 2026-12-10
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" archive
measure: Go's archive/tar and archive/zip go1.26.11 through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched, 1s

Interop evidence (decision 0769): std/evidence/archive/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's archive/tar and archive/zip go1.26.11 through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched
```
