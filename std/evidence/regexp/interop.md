kind: interop
module: regexp
result: pass
commit: 4ab8eecd2
source: 2bfffc1be6c81c60d1eb43d45637a43e00de1d593a6bb4b54143ce2b34cb1824
date: 2026-12-12
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" regexp
measure: Go's regexp go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/regexp compiles, matches, splits and replaces as Go's regexp), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/regexp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's regexp go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/regexp compiles, matches, splits and replaces as Go's regexp), every answer matched
```
