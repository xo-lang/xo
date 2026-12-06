kind: interop
module: random
result: pass
commit: 662b55b4d
source: 15e5a4744726f53cd5b6ce3c16178cbb26dae015d854da9a77cd551d32d45cc0
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" random
measure: Go's math/rand/v2 ChaCha8 go1.26.11 through internal/goref/random: 20,000 generated cases of the property test (draws from seeded generators with std's mappings), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/random/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's math/rand/v2 ChaCha8 go1.26.11 through internal/goref/random: 20,000 generated cases of the property test (draws from seeded generators with std's mappings), every answer matched
```
