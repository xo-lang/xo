#!/bin/bash
# std/sql's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop -host "darwin/arm64 (Docker)" sql`
# from the checkout's root with XO_CLI set, on the Mac (the offload hosts
# have no Docker). The real peers: PostgreSQL and MySQL servers in Docker,
# each spoken to by std/sql's driver and by the Go driver beside it, the
# outputs compared line by line: scripts/pg-diff.sh (pgx's pgconn,
# postgres:17-alpine and 14-alpine, then TLS with verify-full and the
# sslmode outcomes), scripts/mysql-diff.sh (go-sql-driver, mysql:8.4
# and 8.0 over verified TLS in five passes, RSA full authentication) and
# scripts/pgpool-diff.sh (pgxpool's pool: a held connection, the counts
# Pool.Stat and PoolStats share, the Acquire and Release traces and a
# close twice).
# stdproven-offload: darwin only, Docker
set -u
set -o pipefail
exec </dev/null
work=$(mktemp -d "${TMPDIR:-/tmp}/sql-interop.XXXXXX")
trap 'rm -rf "$work"' EXIT
docker info >/dev/null 2>&1 || { echo "interop: Docker is not running"; exit 1; }
mkdir -p "$work/pg" "$work/my"
bash scripts/pg-diff.sh "$XO_CLI" "$work/pg" > "$work/pg.out" 2>&1
prc=$?
grep -E '^pg-diff' "$work/pg.out"
bash scripts/pgconnect-diff.sh "$XO_CLI" "$work/pg" > "$work/conn.out" 2>&1
crc=$?
grep -E '^pgconnect-diff' "$work/conn.out"
bash scripts/mysql-diff.sh "$XO_CLI" "$work/my" > "$work/my.out" 2>&1
mrc=$?
grep -E '^mysql-diff' "$work/my.out"
bash scripts/pgpool-diff.sh "$XO_CLI" "$work/pg" > "$work/pool.out" 2>&1
lrc=$?
grep -E '^pgpool-diff' "$work/pool.out"
if [ $prc -ne 0 ] || [ $crc -ne 0 ] || [ $mrc -ne 0 ] || [ $lrc -ne 0 ]; then
  echo "interop: pg-diff rc $prc, pgconnect-diff rc $crc, mysql-diff rc $mrc, pgpool-diff rc $lrc"
  tail -20 "$work/pg.out" "$work/conn.out" "$work/my.out" "$work/pool.out"
  exit 1
fi
npg=$(grep -cE '^pg-diff .*: ok' "$work/pg.out")
nc=$(grep -cE '^pgconnect-diff .*: ok' "$work/conn.out")
nmy=$(grep -cE '^mysql-diff .*: ok' "$work/my.out")
npool=$(grep -cE '^pgpool-diff .*: ok' "$work/pool.out")
[ "$npg" -ge 3 ] && [ "$nc" -ge 2 ] && [ "$nmy" -ge 2 ] && [ "$npool" -ge 1 ] || { echo "interop: $npg pg-diff, $nc pgconnect-diff, $nmy mysql-diff and $npool pgpool-diff passes, want 3, 2, 2 and 1"; exit 1; }
pgx=$(grep -hoE 'github.com/jackc/pgx/v5 v[0-9][^ ]*' scripts/pgdiff/gopgx/go.mod | awk '{print $2}')
gsd=$(grep -hoE 'github.com/go-sql-driver/mysql v[0-9][^ ]*' scripts/mysqldiff/gomysql/go.mod | awk '{print $2}')
[ -n "$pgx" ] && [ -n "$gsd" ] || { echo "interop: no pgx or go-sql-driver version"; exit 1; }
echo "measure: real PostgreSQL (17, 14, 17 with TLS) and MySQL (8.4, 8.0) servers in Docker, std/sql's driver against pgx ${pgx} and go-sql-driver ${gsd} on the same statements and connections: ${npg} pg-diff, ${nc} pgconnect-diff, ${nmy} mysql-diff and ${npool} pgpool-diff passes, every output line equal"
