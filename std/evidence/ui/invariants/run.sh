#!/bin/bash
# std/ui's invariants evidence (decision 0769 item 4, task #874), run by
# `go run ./scripts/stdproven invariants ui` from the checkout's root with
# XO_CLI set. The rule (decision 0719): a server field never leaves the
# server. server/main.xo serves an App whose with_server handler puts a
# random secret into server fields (a Str, a List, a nested struct's
# field) on every Msg, drives it over loopback HTTP with 8 clients x 200
# syncs (models, reloads, pages, ui.js) and 2 live sockets, and searches
# every byte received for the secret and its first half. A control run
# first copies the secret into a plain field: it must report the leak, so
# a scan that sees nothing cannot pass.
set -u
set -o pipefail
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/ui-invariants.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
"$XO_CLI" build -o "$tmp/inv" "$here/server" || { echo "invariants: the program did not build"; exit 1; }
for seed in 1 2 3; do
  secret="srv$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')x$seed"
  if timeout 300 "$tmp/inv" "$secret" 2 20 leak > "$tmp/control.out" 2>&1; then
    echo "invariants: the control (secret copied into a plain field) passed: the scan sees nothing"; cat "$tmp/control.out"; exit 1
  fi
  grep -q 'held a server field' "$tmp/control.out" || { echo "invariants: the control failed for another reason"; cat "$tmp/control.out"; exit 1; }
  timeout 600 "$tmp/inv" "$secret" 8 200 > "$tmp/run.out" 2>&1 || { echo "invariants: seed $seed failed"; cat "$tmp/run.out"; exit 1; }
  echo "seed $seed: $(grep '^measure: ' "$tmp/run.out" | sed 's/^measure: //')"
done
echo "measure: 3 runs, each $(grep '^measure: ' "$tmp/run.out" | sed 's/^measure: //'); each control (the secret in a plain field) was caught"
