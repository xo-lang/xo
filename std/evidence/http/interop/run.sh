#!/bin/bash
# std/http's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop http` from the checkout's root with
# XO_CLI set. Two real peers and one property:
#
#  1. the real library: std/http's HTTP/1.1 reader checked against Go's
#     net/http through internal/goref/http by five property tests in
#     std/native/llrt/http1_test.xo (generated and mutated requests,
#     responses, both field blocks, and chunked bodies and trailers).
#     std/http is a library, not a peer
#     of an external implementation: the parser is the operation Go's
#     package answers.
#  2. the real peer over TLS through a proxy (task #2091, ds-2's #2087 step
#     4): a Go HTTPS target and a Go HTTPS CONNECT proxy, both behind one
#     private CA this script makes, reused in four cases: no auth, the
#     client's own Proxy-Authorization, a 407 that must refuse the tunnel,
#     and a fresh connection per fetch. Each leg prints one line,
#     "status=N body=HEX" (the lead's interface, xw #685): the Go client
#     from peer.go.txt and std/evidence/http/interop/proxy/main.xo, whose
#     two lines must be identical, so the row proves Xo's client reached
#     the same status and body through the same proxy as Go's.
#
# The Xo leg skips with one line while its program is absent or unset
# (ds-2's step 2 lands it, the lead's #685: a skip is pending, not pass).
set -u
set -o pipefail
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/http-interop.XXXXXX")
cleanup() {
  [ -f "$tmp/pids" ] && while read -r p; do [ -n "$p" ] && kill "$p" 2>/dev/null; done <"$tmp/pids"
  rm -rf "$tmp"
}
trap cleanup EXIT
: >"$tmp/pids"

# --- 1. the reader's property tests against Go's net/http ------------------
n=0
for t in "HTTP/1.1 request parsing" "HTTP/1.1 response parsing" "request head fields" "response head fields" "chunked bodies and trailers"; do
  out=$("$XO_CLI" test --std-module=native/llrt/http1 --fuzz="$t" --cases=20000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -12
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    exit 1
  fi
  n=$((n + 1))
done
v=$(cd internal/goref/http && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's net/http ${v} through internal/goref/http: 20,000 generated cases of each of ${n} reference properties (HTTP/1.1 requests, responses, both head field blocks, and chunked bodies and trailers), every answer matched"

# --- 2. the https-proxy chain, Go client and Xo client ---------------------
# peer.go.txt is the Go side (std library only, built here so the row never
# depends on a Go module the checkout carries).
mkdir -p "$tmp/gomod" "$tmp/cert"
cp "$here/peer.go.txt" "$tmp/gomod/main.go"
printf 'module httpproxypeer\n\ngo 1.26\n' >"$tmp/gomod/go.mod"
(cd "$tmp/gomod" && go build -o "$tmp/go" .) || { echo "interop: the Go proxy peer did not build"; exit 1; }
"$tmp/go" cert "$tmp/cert" || { echo "interop: no certificate"; exit 1; }
ca="$tmp/cert/ca.pem"
[ -s "$ca" ] || { echo "interop: no CA at $ca"; exit 1; }

# start NAME ARGS...: starts the peer, prints the address it reported, and
# keeps its PID for cleanup.
start() {
  local name=$1; shift
  "$tmp/go" "$@" >"$tmp/$name.out" 2>&1 &
  echo $! >>"$tmp/pids"
  local a=""
  for _ in $(seq 1 100); do
    a=$(awk '$1 == "addr" { print $2; exit }' "$tmp/$name.out")
    [ -n "$a" ] && { echo "$a"; return 0; }
    sleep 0.1
  done
  return 1
}
taddr=$(start target target "$tmp/cert") || { echo "interop: the Go target did not start"; cat "$tmp/target.out"; exit 1; }
paddr=$(start proxy proxy "$tmp/cert") || { echo "interop: the Go proxy did not start"; cat "$tmp/proxy.out"; exit 1; }
paddr_auth=$(start proxyauth proxy "$tmp/cert" "xo:interop") || { echo "interop: the authenticating proxy did not start"; cat "$tmp/proxyauth.out"; exit 1; }
echo "interop: Go https target $taddr behind Go https CONNECT proxy $paddr"

xo_leg="$here/proxy/main.xo"
xo_pending=""
[ -f "$xo_leg" ] || xo_pending="std/evidence/http/interop/proxy/main.xo is not there yet (ds-2's #2087 step 2)"

cases=0
skip=0
for c in plain plain2 auth refused; do
  case $c in
    plain|plain2) proxy=$paddr;       want=200; auth="" ;;
    auth)         proxy=$paddr_auth;  want=200; auth="xo:interop" ;;
    refused)      proxy=$paddr_auth;  want=407; auth="" ;;
  esac
  gurl="https://$taddr/case/$c"
  gout=$(PROXY_URL="https://$proxy" TARGET_URL="$gurl" CA_FILE="$ca" PROXY_AUTH="$auth" timeout 120 "$tmp/go" fetch 2>&1)
  grc=$?
  if [ $grc -ne 0 ] || ! echo "$gout" | grep -qE '^status=[0-9]+ body=[0-9a-f]*$'; then
    echo "interop: Go's client failed case $c: $gout"
    exit 1
  fi
  if ! echo "$gout" | grep -q "^status=$want "; then
    echo "interop: Go's client gave $gout for case $c, wanted status=$want"
    exit 1
  fi
  if [ -n "$xo_pending" ]; then
    skip=$((skip + 1)); continue
  fi
  xout=$(PROXY_URL="https://$proxy" TARGET_URL="$gurl" CA_FILE="$ca" PROXY_AUTH="$auth" timeout 120 "$XO_CLI" run "$xo_leg" 2>&1)
  xrc=$?
  if [ $xrc -ne 0 ] || ! echo "$xout" | grep -qE '^status=[0-9]+ body=[0-9a-f]*$'; then
    echo "interop: std/http's client failed case $c: $xout"
    exit 1
  fi
  if [ "$xout" != "$gout" ]; then
    echo "interop: case $c differs: Go $gout, Xo $xout"
    exit 1
  fi
  cases=$((cases + 1))
done
if [ -n "$xo_pending" ]; then
  echo "interop: skip $xo_pending; the Go side passed $((cases + skip)) cases"
  echo "measure: Go's https CONNECT proxy in front of a Go https target, private CA: the Go client passed $((cases + skip)) cases (no auth, proxy auth, a refused 407); std/http's client leg pending (ds-2's #2087 step 2)"
  exit 0
fi
echo "measure: Go's https CONNECT proxy in front of a Go https target, private CA: Go's and std/http's clients each passed $cases cases (no auth, proxy auth, a refused 407), every status and body identical"
