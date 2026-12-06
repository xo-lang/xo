kind: interop
module: protodesc
result: pass
commit: a977dbc47
source: 377682eeee5524d5331bb17885d50b6a874ba617b541224b6c61020bc8548d07
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" protodesc
measure: protobuf-go and bufbuild/protocompile v1.36.12 through internal/goref: 1,000 generated cases of each of 2 reference properties (decode and encode are protobuf-go's Unmarshal and deterministic Marshal of a FileDescriptorProto (task #1361); std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/protodesc/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go and bufbuild/protocompile v1.36.12 through internal/goref: 1,000 generated cases of each of 2 reference properties (decode and encode are protobuf-go's Unmarshal and deterministic Marshal of a FileDescriptorProto (task #1361); std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched
```
