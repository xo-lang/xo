#!/bin/bash
# std/term/vt's interop evidence (decision 0769 item 1, task #2404), run by
# `go run ./scripts/stdproven interop term/vt` from the checkout's root with
# XO_CLI set. The real library: the property test "std/term/vt answers a
# generated session as charmbracelet/x/vt v0.1.0 does" in
# std/term/vt_test.xo sends generated sessions (control sequences, text,
# queries, split writes and resizes) to internal/goref/termvt, which runs
# github.com/charmbracelet/x/vt v0.1.0; every snapshot, reply and event must
# match (spec/std.md 15.6 names what is not generated: the port's two
# deliberate divergences and the inputs where vt v0.1.0 panics). std/term/vt
# is a library, not a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=term/vt --fuzz="answers a generated session" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'github.com/charmbracelet/x/vt v[0-9][^ ]*' internal/goref/termvt/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/charmbracelet/x/vt version in internal/goref/termvt/go.mod"; exit 1; }
echo "measure: github.com/charmbracelet/x/vt ${v} through internal/goref/termvt: 20,000 generated sessions of the property test (every snapshot's text, render, cursor, cell widths and links, every scrollback line, the replies and the events), every answer matched"
