#!/bin/bash
# std/tls's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop tls` from the checkout's root with
# XO_CLI set. The real library: Go's crypto/tls (peer.go.txt, the standard
# library only) over TCP on loopback, in both roles: std/tls's client
# against crypto/tls's server, and crypto/tls's client against std/tls's
# server, each over TLS 1.3 (X25519, P-256, P-384, X25519MLKEM768) and TLS
# 1.2 (four ECDHE-ECDSA suites under three curves), every case once fresh
# and once resumed, the two ends' version, suite, curve, ALPN, resumption
# and exported keying material compared and the data echoed back.
set -u
set -o pipefail
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/tls-interop.XXXXXX")
: >"$tmp/pids"
cleanup() {
	while read -r p; do [ -n "$p" ] && kill "$p" 2>/dev/null; done <"$tmp/pids"
	rm -rf "$tmp"
}
trap cleanup EXIT
"$XO_CLI" build -o "$tmp/xo" "$here/peer" || { echo "interop: std/tls's peer did not build"; exit 1; }
mkdir -p "$tmp/gomod" "$tmp/cert"
cp "$here/peer.go.txt" "$tmp/gomod/main.go"
printf 'module tlspeer\n\ngo 1.26\n' >"$tmp/gomod/go.mod"
(cd "$tmp/gomod" && go build -o "$tmp/go" .) || { echo "interop: the crypto/tls peer did not build"; exit 1; }
"$tmp/go" cert "$tmp/cert" || { echo "interop: no certificate"; exit 1; }
start() { # SERVER-BINARY OUT: starts it serving, its address on stdout
	"$1" serve "$tmp/cert" >"$2" 2>&1 &
	echo $! >>"$tmp/pids"
	for _ in $(seq 1 100); do
		a=$(awk '$1 == "addr" { print $2; exit }' "$2")
		[ -n "$a" ] && { echo "$a"; return 0; }
		sleep 0.1
	done
	return 1
}
gaddr=$(start "$tmp/go" "$tmp/go-serve.out") || { echo "interop: the crypto/tls server did not start"; cat "$tmp/go-serve.out"; exit 1; }
xaddr=$(start "$tmp/xo" "$tmp/xo-serve.out") || { echo "interop: the std/tls server did not start"; cat "$tmp/xo-serve.out"; exit 1; }
conns=0
bytes=0
for seed in 1 2 3; do
	for bin in xo go; do
		if [ $bin = xo ]; then addr=$gaddr what="std/tls client, crypto/tls server"; else addr=$xaddr what="crypto/tls client, std/tls server"; fi
		out=$(timeout 300 "$tmp/$bin" client "$addr" "$tmp/cert" "$seed" 2>&1)
		rc=$?
		echo "$what, seed $seed: $out"
		if [ $rc -ne 0 ] || ! echo "$out" | grep -q '^ok '; then
			echo "--- crypto/tls server:"; tail -5 "$tmp/go-serve.out"
			echo "--- std/tls server:"; tail -5 "$tmp/xo-serve.out"
			exit 1
		fi
		conns=$((conns + $(echo "$out" | awk '{print $2}')))
		bytes=$((bytes + $(echo "$out" | awk '{print $3}')))
	done
done
gv=$(go env GOVERSION)
echo "measure: Go ${gv} crypto/tls against std/tls over loopback TCP in both roles, 3 seeds: ${conns} connections (TLS 1.3 under X25519, P-256, P-384 and X25519MLKEM768; TLS 1.2 under four ECDHE-ECDSA suites and three curves; each fresh then resumed), version, suite, curve, ALPN, resumption and exported keying material equal on both ends, ${bytes} bytes echoed"
