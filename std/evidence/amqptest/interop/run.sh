#!/bin/bash
# std/amqptest's interop evidence (decision 0769 item 1, task #874), run
# by `go run ./scripts/stdproven interop amqptest` from the checkout's root
# with XO_CLI set. The real peer: github.com/Azure/go-amqp's client
# (internal/goref/amqpclient) against the broker std/amqptest serves
# (broker/main.xo, on a loopback port). std/amqptest is a server only, so
# there is one role. Per seed the client sends 2,000 messages of 0 to
# 70,000 bytes with a property and an ID, receives and accepts them all,
# checks each against what it sent and that the queue is then empty.
set -u
set -o pipefail
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/amqptest-interop.XXXXXX")
pid=""
cleanup() {
  [ -n "$pid" ] && kill "$pid" 2>/dev/null
  rm -rf "$tmp"
}
trap cleanup EXIT
"$XO_CLI" build -o "$tmp/broker" "$here/broker" || { echo "interop: the broker did not build"; exit 1; }
(cd internal/goref/amqpclient && go build -o "$tmp/client" .) || { echo "interop: the go-amqp client did not build"; exit 1; }
"$tmp/broker" > "$tmp/broker.out" 2>&1 &
pid=$!
addr=""
for _ in $(seq 300); do
  addr=$(awk '$1 == "addr" { print $2; exit }' "$tmp/broker.out")
  [ -n "$addr" ] && break
  kill -0 "$pid" 2>/dev/null || break
  sleep 0.1
done
if [ -z "$addr" ]; then
  echo "interop: the broker printed no address"
  cat "$tmp/broker.out"
  exit 1
fi
echo "broker: $addr"
n=0
total=0
for seed in 1 2 3; do
  out=$("$tmp/client" "$addr" q 2000 "$seed" 2>&1)
  rc=$?
  echo "seed $seed: $out"
  if [ $rc -ne 0 ] || ! echo "$out" | grep -q '^ok '; then
    echo "--- broker output"
    tail -20 "$tmp/broker.out"
    exit 1
  fi
  n=$((n + 2000))
  total=$((total + $(echo "$out" | awk '{print $4}')))
done
v=$(grep -hoE 'github.com/Azure/go-amqp v[0-9][^ ]*' internal/goref/amqpclient/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no go-amqp version in internal/goref/amqpclient/go.mod"; exit 1; }
echo "measure: github.com/Azure/go-amqp ${v}'s client against std/amqptest's broker on loopback: ${n} messages over 3 seeds (${total} body bytes, 0 to 70,000 a message), each sent, received, accepted and matched by body, property and ID, the queue empty after"
