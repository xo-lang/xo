kind: interop
module: protojson
result: pass
commit: a977dbc47
source: dd250393aeb94e3e7e496aa769d33f65664791143449959190161cbb3d844569
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" protojson
measure: protobuf-go's protojson v1.36.12 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/protojson's well known types read and write as protobuf-go's protojson (task #1430)), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/protojson/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go's protojson v1.36.12 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/protojson's well known types read and write as protobuf-go's protojson (task #1430)), every answer matched
```
