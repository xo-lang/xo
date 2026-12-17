kind: interop
module: protodesc
result: pass
commit: 68f3361fc
source: 50206df4f765a243e7c6ad3a1624d823e956c49351927c1373633a6a4d423bb5
date: 2026-12-17
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" protodesc
measure: protobuf-go and bufbuild/protocompile v1.36.12 through internal/goref: 1,000 generated cases of each of 2 reference properties (decode and encode are protobuf-go's Unmarshal and deterministic Marshal of a FileDescriptorProto (task #1361); std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched, 8s

Interop evidence (decision 0769): std/evidence/protodesc/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go and bufbuild/protocompile v1.36.12 through internal/goref: 1,000 generated cases of each of 2 reference properties (decode and encode are protobuf-go's Unmarshal and deterministic Marshal of a FileDescriptorProto (task #1361); std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched
```
