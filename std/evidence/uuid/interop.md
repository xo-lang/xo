kind: interop
module: uuid
result: pass
commit: 5490e2dd4
source: 70653b9b5ddb2e468e09d79a16378f89951c6e30cd1731dde359eb95c61a0999
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" uuid
measure: github.com/google/uuid v1.6.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0 (task #1389)), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/uuid/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/google/uuid v1.6.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0 (task #1389)), every answer matched
```
