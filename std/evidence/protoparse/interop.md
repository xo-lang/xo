kind: interop
module: protoparse
result: pass
commit: 21d27b811
source: 11715f2e3d4d53aef70a22449ecf8a1a862fd1fce6bc758d2289bc185eead8ac
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" protoparse
measure: github.com/bufbuild/protocompile v0.14.1 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/protoparse/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/bufbuild/protocompile v0.14.1 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched
```
