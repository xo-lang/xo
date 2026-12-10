kind: interop
module: embed
result: pass
commit: c8d39f952
source: 25038632f22a1ce8a5fd97eda6ce0c98e93ac5e75066e9197300ca47eb62b083
date: 2026-12-10
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" embed
measure: Go's io/fs over embed.FS go1.26.11 through internal/goref/embed: 5,000 generated cases of the property test (ReadFile, Sub, Glob and ReadDir of embedded trees), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/embed/interop/run.sh, the last 40 lines of its output.

```
ok: 4 passed, 0 failed, 0 skipped
measure: Go's io/fs over embed.FS go1.26.11 through internal/goref/embed: 5,000 generated cases of the property test (ReadFile, Sub, Glob and ReadDir of embedded trees), every answer matched
```
