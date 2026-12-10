#!/bin/bash
# std/debug's interop evidence (decision 0769 item 1, task #1933), run by
# `go run ./scripts/stdproven interop debug` from the checkout's root with
# XO_CLI set, on Linux (the binary is ELF, which Go's debug/elf reads; a
# Darwin build is Mach-O and the harness says so). The real library: Go's
# debug/elf and debug/dwarf (internal/goref/debugpeer) reading the same
# binary whose std/debug served a profile. The profile's locations are
# what the program symbolized itself (the XORAW1 container's table); for
# every location the Go peer must find the same outermost function (its
# DWARF subprogram, else its symbol table) and the same file and line
# (the DWARF line table at pc-1, as the Xo symbolizer reads it).
set -u
set -o pipefail
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/debug-interop.XXXXXX")
cleanup() {
  [ -f "$tmp/pid" ] && kill "$(cat "$tmp/pid")" 2>/dev/null
  rm -rf "$tmp"
}
trap cleanup EXIT
[ "$(uname -s)" = Linux ] || { echo "interop: std/debug's profile symbolization meets Go's debug/elf only on Linux (the binary there is ELF)"; exit 1; }
"$XO_CLI" build --profile-support -o "$tmp/xo" "$here/peer" || { echo "interop: std/debug's peer did not build"; exit 1; }
(cd internal/goref/debugpeer && go build -o "$tmp/go" .) || { echo "interop: Go's peer did not build"; exit 1; }
"$tmp/xo" serve "127.0.0.1:0" > "$tmp/xo-serve.out" 2>&1 &
echo "$!" > "$tmp/pid"
addr=""
for _ in $(seq 300); do
  addr=$(awk '$1 == "addr" { print $2; exit }' "$tmp/xo-serve.out")
  [ -n "$addr" ] && break
  kill -0 "$(cat "$tmp/pid")" 2>/dev/null || break
  sleep 0.1
done
if [ -z "$addr" ]; then
  echo "interop: std/debug's peer printed no address"
  cat "$tmp/xo-serve.out"
  exit 1
fi
out=$("$tmp/go" check "http://$addr" "$tmp/xo" "$(cat "$tmp/pid")" 2 2>&1)
rc=$?
echo "Go's debug/elf and debug/dwarf against std/debug's profile at $addr: $out"
if [ $rc -ne 0 ] || ! echo "$out" | grep -q '^ok '; then
  tail -5 "$tmp/xo-serve.out"
  exit 1
fi
kill "$(cat "$tmp/pid")" 2>/dev/null
v=$(go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go ${v}'s debug/elf and debug/dwarf as std/debug's peer: $(echo "$out" | awk '{print $2}') locations of a CPU profile, each named by the program itself, checked against the readers on the same binary (function, file and line)"
