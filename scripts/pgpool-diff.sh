#!/bin/bash
# pgpool-diff.sh: the pool differential test of std/sql's Postgres driver
# (decision 0648 item 16): the steps of scripts/pgdiff/pool.txt through
# pgxpool v5's pool (scripts/pgdiff/gopool, the reference) and through
# std/sql's pool (scripts/pgdiff/xopool), against a PostgreSQL server in
# Docker, outputs compared line by line: the acquire and release sequence
# and the counts pgxpool's Stat and std/sql's PoolStats share (max conns,
# open, in use, idle, connecting, acquires, empty acquires, canceled
# acquires, new connections, idle and lifetime destroys), a held
# connection's statement and transaction, the pool's transaction,
# query_one finding no row, a ping, and close twice.
#
#   scripts/pgpool-diff.sh XO WORK [IMAGE...]
#
# XO is the xo to build the Xo side with; WORK a scratch directory; each
# IMAGE (default postgres:17-alpine) runs once. The containers this
# script starts are removed by their ID when it ends; it stops nothing
# else. Needs Docker and Go (the reference fetches pgx v5.11.0 into the
# module cache once).
set -euo pipefail
XO=${1:?xo}
WORK=${2:?work dir}
shift 2
IMAGES=("$@")
[ ${#IMAGES[@]} -gt 0 ] || IMAGES=(postgres:17-alpine)
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$WORK"
(cd "$HERE/pgdiff/gopool" && go build -mod=mod -o "$WORK/gopool" .)
"$XO" build -o "$WORK/xopool" "$HERE/pgdiff/xopool"
status=0
for img in "${IMAGES[@]}"; do
	cid=$(docker run -d --rm -e POSTGRES_PASSWORD=pencil -e POSTGRES_USER=app -e POSTGRES_DB=app -p 127.0.0.1::5432 "$img")
	trap 'docker rm -f "$cid" >/dev/null 2>&1 || true' EXIT
	port=$(docker port "$cid" 5432 | head -1 | sed 's/.*://')
	dsn="postgres://app:pencil@127.0.0.1:$port/app?sslmode=disable"
	for _ in $(seq 1 60); do
		"$WORK/gopool" "$dsn" probe >/dev/null 2>&1 && break
		sleep 0.5
	done
	name=$(echo "$img" | tr ':/' '__')
	"$WORK/gopool" "$dsn" < "$HERE/pgdiff/pool.txt" > "$WORK/$name.want"
	"$WORK/xopool" "$dsn" < "$HERE/pgdiff/pool.txt" > "$WORK/$name.got" 2>&1 || true
	if diff -u "$WORK/$name.want" "$WORK/$name.got" > "$WORK/$name.diff"; then
		echo "pgpool-diff $img: ok ($(grep -c '^== ' "$WORK/$name.want") steps)"
	else
		echo "pgpool-diff $img: DIFFERS ($WORK/$name.diff)"
		status=1
	fi
	docker rm -f "$cid" >/dev/null 2>&1 || true
	trap - EXIT
done
exit $status
