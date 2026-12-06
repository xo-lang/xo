kind: interop
module: migrate
result: pass
commit: ffcffe825
source: 26d2a8959796a3f9cd9c4b7110ba74b298fb032d110fb615fed51ca6e951a29e
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" migrate
measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go go1.26.11 through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/migrate/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go go1.26.11 through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched
```
