kind: interop
module: multipart
result: pass
commit: fce3884ec
source: c95f17d4a98c20cb888ed72f92cd5e5cfc9d43b338544579e183e5e11570b055
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" multipart
measure: Go's mime/multipart go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/multipart reads bodies as Go's mime/multipart), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/multipart/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's mime/multipart go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/multipart reads bodies as Go's mime/multipart), every answer matched
```
