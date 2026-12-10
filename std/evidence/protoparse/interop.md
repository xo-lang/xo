kind: interop
module: protoparse
result: pass
commit: 5490e2dd4
source: 7958aaa5b0ca2b2bac92c28bad9d584f40c810594ad6bba24e95673d7aa013b2
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" protoparse
measure: github.com/bufbuild/protocompile v0.14.1 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/protoparse/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/bufbuild/protocompile v0.14.1 through internal/goref: 1,000 generated cases of each of 1 reference properties (std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched
```
