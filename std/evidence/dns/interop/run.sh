#!/bin/bash
# std/dns's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop dns` from the checkout's root with
# XO_CLI set. The real library: the property test "std/dns reads what Go's
# net.Resolver reads from one hostile server" in std/dns_test.xo draws a
# server's answer and its lookup, runs the answer on a loopback server
# (UDP, and TCP on the same port for a truncated answer), asks std/dns's
# resolver for it, and sends the same served bytes to internal/goref/dns:
# that program replays them on a loopback server of its own and asks Go's
# net.Resolver the same question. Every answer must match. The Xo client,
# the Go client and the server each one reads are all exercised.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=dns --fuzz="std/dns reads what Go's net.Resolver reads" --cases=20000 --ref --real 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/dns && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's net ${v} net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched"
