kind: interop
module: fnv
result: pass
commit: 662b55b4d
source: 5f34cd0ac2005b37cf77ebf324b2f8d539b5827efe52c87aebbb39fc17218cba
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" fnv
measure: Go's hash/fnv go1.26.11 through internal/goref/fnv: 20,000 generated cases of the property test (FNV-1 and FNV-1a sums at every width and incremental updates), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/fnv/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's hash/fnv go1.26.11 through internal/goref/fnv: 20,000 generated cases of the property test (FNV-1 and FNV-1a sums at every width and incremental updates), every answer matched
```
