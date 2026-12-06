kind: interop
module: embed
result: pass
commit: 7cda5cadf
source: 3ec0d771d0898c3d983b5e0502938acd5f5a71a55adfd5dff95e71ab245c88ed
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" embed
measure: Go's io/fs over embed.FS go1.26.11 through internal/goref/embed: 5,000 generated cases of the property test (ReadFile, Sub, Glob and ReadDir of embedded trees), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/embed/interop/run.sh, the last 40 lines of its output.

```
ok: 4 passed, 0 failed, 0 skipped
measure: Go's io/fs over embed.FS go1.26.11 through internal/goref/embed: 5,000 generated cases of the property test (ReadFile, Sub, Glob and ReadDir of embedded trees), every answer matched
```
