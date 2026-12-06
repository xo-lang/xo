kind: interop
module: mime
result: pass
commit: fce3884ec
source: 219ff6b77a9887c21a3cf0f2e8a7ac3ed6bde71b24e7741ffabe43477b922b70
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" mime
measure: Go's mime and net/http go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/mime parses, formats, sniffs and looks up types as Go's mime and net/http), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/mime/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's mime and net/http go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/mime parses, formats, sniffs and looks up types as Go's mime and net/http), every answer matched
```
