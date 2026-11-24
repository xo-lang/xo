kind: interop
module: sqlite
result: pass
commit: cf3e5cc58
source: 24705366052d902599d5b05e6e32a6bcff52839e76d89050679a333325588786
date: 2026-11-24
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" sqlite
measure: the sqlite3 shell 3.54.0 as the peer of std/sqlite (SQLite 3.54.1), both roles on files: 2000 rows of every storage class (64-bit integer ends, multi-byte text, NULL, real, empty, small and 1 MB blobs) written by Xo in rollback and WAL mode pass the shell's integrity_check and dump equal to the shell's own; the shell's WAL database reads back equal in Xo, its index answering, 11s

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
