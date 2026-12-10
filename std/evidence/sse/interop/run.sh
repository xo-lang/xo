#!/bin/bash
# std/sse's interop evidence (decision 0769 item 1, task #1933), run by
# `go run ./scripts/stdproven interop sse` from the checkout's root with
# XO_CLI set. The real peer: Go's net/http (internal/goref/ssepeer), which
# writes and parses the WHATWG event stream (HTML Living Standard 9.2.6)
# itself, in both roles on loopback: std/sse's subscriber against Go's
# server, then Go's client against std/sse's server. Each pairing carries
# 500 events with names (one the default), several data lines (an empty
# one, UTF-8), ids (one resetting the stream's), retry fields and
# comments; every event is checked in order by the receiving side.
set -u
set -o pipefail
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/sse-interop.XXXXXX")
cleanup() {
  # every server start() began (its $(...) subshell cannot set a variable)
  [ -f "$tmp/pids" ] && for p in $(cat "$tmp/pids"); do kill "$p" 2>/dev/null; done
  rm -rf "$tmp"
}
trap cleanup EXIT
events=500
"$XO_CLI" build -o "$tmp/xo" "$here/peer" || { echo "interop: std/sse's peer did not build"; exit 1; }
(cd internal/goref/ssepeer && go build -o "$tmp/go" .) || { echo "interop: Go's peer did not build"; exit 1; }

# start WHICH: prints the server's address; its PID goes to $tmp/pid
start() {
  "$tmp/$1" serve "127.0.0.1:0" "$events" > "$tmp/$1-serve.out" 2>&1 &
  local p=$!
  echo "$p" >> "$tmp/pids"
  echo "$p" > "$tmp/pid"
  local a=""
  for _ in $(seq 300); do
    a=$(awk '$1 == "addr" { print $2; exit }' "$tmp/$1-serve.out")
    [ -n "$a" ] && break
    kill -0 "$p" 2>/dev/null || break
    sleep 0.1
  done
  echo "$a"
}

runs=0
total=0
for pair in "xo go" "go xo"; do
  set -- $pair
  server=$1
  client=$2
  addr=$(start "$server")
  if [ -z "$addr" ]; then
    echo "interop: the $server server printed no address"
    cat "$tmp/$server-serve.out"
    exit 1
  fi
  out=$("$tmp/$client" client "http://$addr/events" "$events" 2>&1)
  rc=$?
  echo "$client client -> $server server at $addr: $out"
  if [ $rc -ne 0 ] || ! echo "$out" | grep -q '^ok '; then
    tail -5 "$tmp/$server-serve.out"
    exit 1
  fi
  kill "$(cat "$tmp/pid")" 2>/dev/null
  runs=$((runs + 1))
  total=$((total + $(echo "$out" | awk '{print $2}')))
done
v=$(go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go ${v}'s net/http as std/sse's peer in both roles on loopback: ${runs} runs of ${events} events each (${total} events), every event checked in order with its name, data lines and id"
