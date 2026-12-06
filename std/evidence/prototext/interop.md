kind: interop
module: prototext
result: pass
commit: a977dbc47
source: d6d91f09c5442c3d906b325d53097cfea6c0591c0b2ca28bd1618af76c5214f9
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" prototext
measure: protobuf-go's prototext v1.36.12 through internal/goref: 5,000 generated cases of each of 1 reference properties (unmarshal and marshal are protobuf-go's prototext on generated text (task #1361)), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/prototext/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go's prototext v1.36.12 through internal/goref: 5,000 generated cases of each of 1 reference properties (unmarshal and marshal are protobuf-go's prototext on generated text (task #1361)), every answer matched
```
