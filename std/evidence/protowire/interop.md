kind: interop
module: protowire
result: pass
commit: a977dbc47
source: 5ffa9b747f727890d7aa9487f52e97351ddaa75fa2423099a2e9238f9d494eef
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" protowire
measure: Go's google.golang.org/protobuf/encoding/protowire v1.36.12 through internal/goref: 20,000 generated cases of each of 1 reference properties (the consume readers and the writers answer as Go's encoding/protowire (task #1365)), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/protowire/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's google.golang.org/protobuf/encoding/protowire v1.36.12 through internal/goref: 20,000 generated cases of each of 1 reference properties (the consume readers and the writers answer as Go's encoding/protowire (task #1365)), every answer matched
```
