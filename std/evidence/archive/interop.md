kind: interop
module: archive
result: pass
commit: a0abde404
source: 2d1d60030f03f7ab08f7fb732939ab70eeab4000f342206d974878de7a7f8b8b
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" archive
measure: Go's archive/tar and archive/zip go1.26.11 through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/archive/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's archive/tar and archive/zip go1.26.11 through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched
```
