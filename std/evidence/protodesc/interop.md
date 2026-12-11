kind: interop
module: protodesc
result: pass
commit: 22a93ffa1
source: 85cedf1d5fb7224dcf39ed5d5da9c8f70eaf32ba0e799b5b3f26846c13f2477e
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" protodesc
measure: protobuf-go and bufbuild/protocompile v1.36.12 through internal/goref: 1,000 generated cases of each of 2 reference properties (decode and encode are protobuf-go's Unmarshal and deterministic Marshal of a FileDescriptorProto (task #1361); std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/protodesc/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go and bufbuild/protocompile v1.36.12 through internal/goref: 1,000 generated cases of each of 2 reference properties (decode and encode are protobuf-go's Unmarshal and deterministic Marshal of a FileDescriptorProto (task #1361); std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched
```
