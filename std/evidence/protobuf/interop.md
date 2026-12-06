kind: interop
module: protobuf
result: pass
commit: c9704815e
source: 60304805bf37b3c5deea63383cba965beb1f1a614dd538624505c54449ececc3
date: 2026-11-24
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" protobuf
measure: google.golang.org/protobuf v1.36.12 through internal/goref/protobuf: 20,000 generated cases of the property test (wire reads and writes, unmarshal and marshal of derive Proto messages), every answer matched, 1s

Interop evidence (decision 0769): std/evidence/protobuf/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: google.golang.org/protobuf v1.36.12 through internal/goref/protobuf: 20,000 generated cases of the property test (wire reads and writes, unmarshal and marshal of derive Proto messages), every answer matched
```
