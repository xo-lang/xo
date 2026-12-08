#!/bin/bash
# pg-connect.sh: the connect differential of std/sql's driver (task
# #1719): one connection string through pgx (scripts/pgdiff/goconnect, the
# reference) and through std/sql's driver (scripts/pgdiff/xoconnect), each
# printing "fail" for a refused connection (the texts differ, so only the
# outcome is compared), else "ok" and the values of SHOW application_name
# and SHOW search_path, which prove the startup parameters crossed the
# wire:
#
#   plain      the server's own DSN, sslmode=disable
#   params     application_name and search_path in the DSN
#   badpass    a wrong password
#   nodb       a database the server does not have
#   nouser     a role the server does not have
#   timeout    connect_timeout to an address that does not answer
#   md5        the md5 password exchange, on a second server started with
#              POSTGRES_HOST_AUTH_METHOD=md5 and --auth-host=md5
#
#   scripts/pgconnect-diff.sh XO WORK [IMAGE...]
#
# Each IMAGE (default postgres:17-alpine postgres:14-alpine) runs once.
# The containers this script starts are removed by their IDs when it ends;
# it stops nothing else. Needs Docker and Go (the reference fetches pgx
# v5.11.0 into the module cache once).
set -euo pipefail
XO=${1:?xo}
WORK=${2:?work dir}
shift 2
IMAGES=("$@")
[ ${#IMAGES[@]} -gt 0 ] || IMAGES=(postgres:17-alpine postgres:14-alpine)
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$WORK"
(cd "$HERE/pgdiff/goconnect" && go build -mod=mod -o "$WORK/goconnect" .)
"$XO" build -o "$WORK/xoconnect" "$HERE/pgdiff/xoconnect"
status=0
for img in "${IMAGES[@]}"; do
	cid=""
	mid=""
	cid=$(docker run -d --rm -e POSTGRES_PASSWORD=pencil -e POSTGRES_USER=app -e POSTGRES_DB=app -p 127.0.0.1::5432 "$img")
	trap 'docker rm -f "$cid" $mid >/dev/null 2>&1 || true' EXIT
	port=$(docker port "$cid" 5432 | head -1 | sed 's/.*://')
	base="postgres://app:pencil@127.0.0.1:$port/app"
	for _ in $(seq 1 60); do
		"$WORK/goconnect" "$base?sslmode=disable" >/dev/null 2>&1 && break
		sleep 0.5
	done
	name=$(echo "$img" | tr ':/' '__')
	: >"$WORK/$name.want"
	: >"$WORK/$name.got"
	run() {
		case_name=$1
		dsn=$2
		echo "$case_name $("$WORK/goconnect" "$dsn" | tr '\n' ' ')" >>"$WORK/$name.want"
		echo "$case_name $("$WORK/xoconnect" "$dsn" | tr '\n' ' ')" >>"$WORK/$name.got"
	}
	run plain "$base?sslmode=disable"
	run params "$base?sslmode=disable&application_name=myapp&search_path=myschema"
	run badpass "postgres://app:wrong@127.0.0.1:$port/app?sslmode=disable"
	run nodb "postgres://app:pencil@127.0.0.1:$port/nosuchdb?sslmode=disable"
	run nouser "postgres://nosuchrole:pencil@127.0.0.1:$port/app?sslmode=disable"
	run timeout "postgres://app:pencil@10.255.255.1:5432/app?sslmode=disable&connect_timeout=1"
	# a second server whose host authentication is md5 (the image's
	# default is scram-sha-256), so the md5 exchange runs on a real server
	mid=$(docker run -d --rm -e POSTGRES_PASSWORD=pencil -e POSTGRES_USER=app -e POSTGRES_DB=app -e POSTGRES_HOST_AUTH_METHOD=md5 -e POSTGRES_INITDB_ARGS=--auth-host=md5 -p 127.0.0.1::5432 "$img")
	mport=$(docker port "$mid" 5432 | head -1 | sed 's/.*://')
	mbase="postgres://app:pencil@127.0.0.1:$mport/app"
	for _ in $(seq 1 60); do
		"$WORK/goconnect" "$mbase?sslmode=disable" >/dev/null 2>&1 && break
		sleep 0.5
	done
	run md5 "$mbase?sslmode=disable"
	docker rm -f "$mid" >/dev/null 2>&1 || true
	mid=""
	if diff -u "$WORK/$name.want" "$WORK/$name.got" >"$WORK/$name.diff"; then
		echo "pgconnect-diff $img: ok ($(wc -l <"$WORK/$name.want" | tr -d ' ') cases)"
	else
		echo "pgconnect-diff $img: DIFFERS ($WORK/$name.diff)"
		status=1
	fi
	docker rm -f "$cid" >/dev/null 2>&1 || true
	cid=""
	trap - EXIT
done
exit $status
