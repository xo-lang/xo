kind: interop
module: migrate
result: pass
commit: 391c8c3f4
source: 8c6f01bba4753b134d51b4ad5df975283dac6e52a52eb91c19d84bdb8a7af0c5
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" migrate
measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go go1.26.11 through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched, 8s

Interop evidence (decision 0769): std/evidence/migrate/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go go1.26.11 through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched
```
