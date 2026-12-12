#!/bin/bash
# std/sqlite's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop sqlite` from the checkout's root with
# XO_CLI set. The peer is the sqlite3 command line shell (the system's
# SQLite, a separate build from the amalgamation std/sqlite links), both
# roles, on database files:
#   - Xo writes (rollback journal, then WAL); the shell runs
#     PRAGMA integrity_check and dumps every value with typeof() and
#     quote(), which must equal its dump of the database it wrote itself
#     from the same rows' SQL text;
#   - the shell writes (WAL); Xo reads every row back and compares it
#     with the values it computes, and queries the shell's index.
# A missing sqlite3 is a failure here. Run it on darwin/arm64 (the Mac's
# /usr/bin/sqlite3): the linux offload hosts 2 to 4 have no sqlite3 shell
# (2026-12-06, task #874), so `stdproven interop -host "darwin/arm64" sqlite`
# under HEAVY_CLASS=bulk HEAVY_DARWIN=1, not stdproven-offload.sh.
# stdproven-offload: darwin only, the sqlite3 shell
set -u
set -o pipefail
command -v sqlite3 >/dev/null || { echo "interop: no sqlite3 on PATH"; exit 1; }
d=$(mktemp -d)
trap 'rm -rf "$d"' EXIT
n=2000
"$XO_CLI" build -o "$d/main" std/evidence/sqlite/interop > "$d/build.txt" 2>&1 || { tail -20 "$d/build.txt"; exit 1; }
dump='SELECT id, typeof(v), v, typeof(name), quote(name), typeof(score), quote(score), typeof(data), length(data), quote(data) FROM t ORDER BY id;'
"$d/main" write "$d/xo.db" $n || exit 1
"$d/main" write "file:$d/xowal.db?_journal_mode=WAL" $n || exit 1
"$d/main" sql $n > "$d/rows.sql" || exit 1
{ echo 'PRAGMA journal_mode=WAL;'; cat "$d/rows.sql"; } | sqlite3 "$d/shell.db" > /dev/null || { echo "interop: sqlite3 did not load the rows' SQL"; exit 1; }
for db in xo xowal; do
  ic=$(sqlite3 "$d/$db.db" 'PRAGMA integrity_check;')
  [ "$ic" = ok ] || { echo "interop: integrity_check of $db.db: $ic"; exit 1; }
done
sqlite3 "$d/shell.db" "$dump" > "$d/shell.txt" || exit 1
lines=$(wc -l < "$d/shell.txt" | tr -d ' ')
[ "$lines" = $n ] || { echo "interop: the shell's dump has $lines rows, want $n"; exit 1; }
for db in xo xowal; do
  sqlite3 "$d/$db.db" "$dump" > "$d/$db.txt" || exit 1
  if ! cmp -s "$d/shell.txt" "$d/$db.txt"; then
    echo "interop: the shell reads $db.db differently from its own database:"
    diff "$d/shell.txt" "$d/$db.txt" | head -6 | cut -c1-300
    exit 1
  fi
  echo "sqlite3: $db.db: integrity ok, $n rows equal to the shell's own"
done
"$d/main" check "$d/shell.db" $n || exit 1
"$d/main" check "$d/xo.db" $n || exit 1
v=$(sqlite3 --version | awk '{print $1}')
x=$(sed -n 's/^SQLite \([0-9.]*\) amalgamation.*/\1/p' std/native/sqlite/VERSION)
echo "measure: the sqlite3 shell ${v} as the peer of std/sqlite (SQLite ${x}), both roles on files: ${n} rows of every storage class (64-bit integer ends, multi-byte text, NULL, real, empty, small and 1 MB blobs) written by Xo in rollback and WAL mode pass the shell's integrity_check and dump equal to the shell's own; the shell's WAL database reads back equal in Xo, its index answering"
