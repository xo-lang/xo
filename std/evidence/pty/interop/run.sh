#!/bin/bash
# std/pty's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop pty` from the checkout's root with
# XO_CLI set. The real library: github.com/creack/pty v1.1.24 and
# golang.org/x/term v0.48.0 (peer.go.txt, built in bench/perf/pty/
# govendor's vendored module), in both roles:
#   - std/pty the master, creack's program the child: the child sees a
#     terminal, std/pty's size and its set_size, and each typed line;
#   - creack/pty the master, std/pty's program the child: make_raw on the
#     child's stdin passes every byte value (control bytes included) as
#     sent.
set -u
set -o pipefail
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/pty-interop.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
"$XO_CLI" build -o "$tmp/xo" "$here/peer" || { echo "interop: std/pty's peer did not build"; exit 1; }
cp -R bench/perf/pty/govendor "$tmp/gomod"
cp "$here/peer.go.txt" "$tmp/gomod/main.go"
(cd "$tmp/gomod" && go build -mod=vendor -o "$tmp/go" .) || { echo "interop: the creack/pty peer did not build"; exit 1; }
lines=0
bytes=0
for seed in 1 2 3; do
  out=$(timeout 120 "$tmp/xo" master "$tmp/go" 500 "$seed" 2>&1)
  rc=$?
  echo "std/pty master, creack child, seed $seed: $out"
  if [ $rc -ne 0 ] || ! echo "$out" | grep -q '^ok '; then exit 1; fi
  lines=$((lines + 500))
  bytes=$((bytes + $(echo "$out" | awk '{print $3}')))
  out=$(timeout 120 "$tmp/go" master "$tmp/xo" 4096 "$seed" 2>&1)
  rc=$?
  echo "creack master, std/pty child, seed $seed: $out"
  if [ $rc -ne 0 ] || ! echo "$out" | grep -q '^ok '; then exit 1; fi
done
cv=$(awk '$1 == "github.com/creack/pty" { print $2 }' bench/perf/pty/govendor/go.mod)
tv=$(awk '$1 == "golang.org/x/term" { print $2 }' bench/perf/pty/govendor/go.mod)
[ -n "$cv" ] && [ -n "$tv" ] || { echo "interop: no creack/pty or x/term version"; exit 1; }
echo "measure: github.com/creack/pty ${cv} and golang.org/x/term ${tv} as std/pty's peer in both roles: 3 seeds of std/pty master to a creack child (terminal, size 33x101, set_size 40x120, ${lines} typed lines of ${bytes} bytes read back) and creack master to a std/pty child (make_raw, 3 runs of 4,096 bytes with every byte value, passed unchanged)"
