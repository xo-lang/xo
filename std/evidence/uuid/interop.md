kind: interop
module: uuid
result: pass
commit: 21d27b811
source: 6988fbe0a9330cf2be5d71b25ade0f6d7bed902cedbf29fa6dda5ca358b89366
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" uuid
measure: github.com/google/uuid v1.6.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0 (task #1389)), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/uuid/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/google/uuid v1.6.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0 (task #1389)), every answer matched
```
