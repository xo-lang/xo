kind: interop
module: gif
result: pass
commit: a2769573f
source: 24fa3b4a28a91ae9254e9b8e759deab5324e65981090305d7fef0cebdb889a5c
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" gif
measure: Go's image/gif go1.26.11 through internal/goref/gif: 2,000 generated cases of the property test (written and mutated GIFs decoded), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/gif/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's image/gif go1.26.11 through internal/goref/gif: 2,000 generated cases of the property test (written and mutated GIFs decoded), every answer matched
```
