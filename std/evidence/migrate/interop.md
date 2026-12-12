kind: interop
module: migrate
result: pass
commit: 576da87ed
source: 31c6605f04fc04303c5eedf6e9686807f12cdf12d0ab60a356a8ecc08ba26a1b
date: 2026-12-12
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" migrate
measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go go1.26.11 through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/migrate/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go go1.26.11 through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched
```
