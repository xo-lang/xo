kind: interop
module: protoparse
result: pass
commit: 68f3361fc
source: ff8f04ef0fc465fdf6f85750d0065323e5e1c73e7a76ef5bef79a04169aa441a
date: 2026-12-17
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" protoparse
measure: github.com/bufbuild/protocompile v0.14.1 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/protoparse/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/bufbuild/protocompile v0.14.1 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched
```
