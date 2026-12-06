kind: interop
module: sqlite
result: pass
commit: 948e8b2e4
source: 5b03c37c37e268b8d49f5d24f8e713ded7e36cde5b76d6877c4673d13d2edfd2
date: 2026-12-06
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" sqlite
measure: the sqlite3 shell 3.54.0 as the peer of std/sqlite (SQLite 3.54.1), both roles on files: 2000 rows of every storage class (64-bit integer ends, multi-byte text, NULL, real, empty, small and 1 MB blobs) written by Xo in rollback and WAL mode pass the shell's integrity_check and dump equal to the shell's own; the shell's WAL database reads back equal in Xo, its index answering, 13s

Interop evidence (decision 0769): std/evidence/sqlite/interop/run.sh, the last 40 lines of its output.

```
write: 2000 rows, sqlite 3.54.1
write: 2000 rows, sqlite 3.54.1
sqlite3: xo.db: integrity ok, 2000 rows equal to the shell's own
sqlite3: xowal.db: integrity ok, 2000 rows equal to the shell's own
check: 2000 rows match
check: 2000 rows match
measure: the sqlite3 shell 3.54.0 as the peer of std/sqlite (SQLite 3.54.1), both roles on files: 2000 rows of every storage class (64-bit integer ends, multi-byte text, NULL, real, empty, small and 1 MB blobs) written by Xo in rollback and WAL mode pass the shell's integrity_check and dump equal to the shell's own; the shell's WAL database reads back equal in Xo, its index answering
```
