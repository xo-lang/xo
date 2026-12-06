kind: interop
module: migrate
result: pass
commit: 948e8b2e4
source: d2ee4670594c537bc75ac0e74f469361d9adfa688e4e39304df292d197223be5
date: 2026-12-06
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" migrate
measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go go1.26.11 through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/migrate/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go go1.26.11 through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched
```
