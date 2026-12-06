#!/bin/bash
# std/cron's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop cron` from the checkout's root with
# XO_CLI set. The real library: the property test "parses and computes Next as robfig/cron" in
# std/cron_test.xo sends generated input to internal/goref/cron, which
# answers with github.com/robfig/cron/v3; every answer must match. std/cron is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=cron --fuzz="parses and computes Next as robfig/cron" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'github.com/robfig/cron/v3 v[0-9][^ ]*' internal/goref/cron/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/robfig/cron/v3 version in internal/goref/cron/go.mod"; exit 1; }
echo "measure: github.com/robfig/cron/v3 ${v} through internal/goref/cron: 20,000 generated cases of the property test (schedules parsed and their next times), every answer matched"
