#!/bin/bash
# std/udp's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop udp` from the checkout's root with
# XO_CLI set. The real peer: Go's net (internal/goref/udppeer), in both
# roles on loopback: Go's client against std/udp's echo server, then
# std/udp's client against Go's, over IPv4 and IPv6 (when the host has
# ::1). Each client sends 2,000 datagrams of 0 bytes up to the largest the
# host takes on loopback (65,507 on Linux, 9,216 on macOS) and checks each
# echo.
set -u
set -o pipefail
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/udp-interop.XXXXXX")
cleanup() {
  # every server start() began (its $(...) subshell cannot set a variable)
  [ -f "$tmp/pids" ] && for p in $(cat "$tmp/pids"); do kill "$p" 2>/dev/null; done
  rm -rf "$tmp"
}
trap cleanup EXIT
max=65507
[ "$(uname -s)" = Darwin ] && max=9216
"$XO_CLI" build -o "$tmp/xo" "$here/peer" || { echo "interop: std/udp's peer did not build"; exit 1; }
(cd internal/goref/udppeer && go build -o "$tmp/go" .) || { echo "interop: Go's peer did not build"; exit 1; }

# start SERVER LISTEN: prints the server's address; its PID goes to
# $tmp/pid
start() {
  "$tmp/$1" serve "$2" > "$tmp/$1-serve.out" 2>&1 &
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

fams="127.0.0.1:0"
a6=$(start go "[::1]:0")
kill "$(cat "$tmp/pid")" 2>/dev/null
[ -n "$a6" ] && fams="$fams [::1]:0"
runs=0
total=0
for fam in $fams; do
  for pair in "xo go" "go xo"; do
    set -- $pair
    server=$1
    client=$2
    addr=$(start "$server" "$fam")
    if [ -z "$addr" ]; then
      echo "interop: the $server server printed no address on $fam"
      cat "$tmp/$server-serve.out"
      exit 1
    fi
    out=$("$tmp/$client" client "$addr" 2000 "$max" 7 2>&1)
    rc=$?
    echo "$client client -> $server server at $addr: $out"
    if [ $rc -ne 0 ] || ! echo "$out" | grep -q '^ok '; then
      tail -5 "$tmp/$server-serve.out"
      exit 1
    fi
    kill "$(cat "$tmp/pid")" 2>/dev/null
    runs=$((runs + 1))
    total=$((total + $(echo "$out" | awk '{print $3}')))
  done
done
v=$(go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go ${v}'s net as std/udp's peer in both roles on loopback (${fams}): ${runs} runs of 2,000 datagrams of 0 to ${max} bytes (${total} bytes), each echoed back unchanged"
