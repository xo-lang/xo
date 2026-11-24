#!/usr/bin/env bash
# std/tls's server side (0.55.0, spec/std.md 27, decision 0644) against a
# Go 1.26.11 crypto/tls server with the same settings (compare/):
#  1. matrix: a Go client against both servers over versions (1.0 to 1.3
#     as configured), every TLS 1.2 suite (RSA, ECDSA and Ed25519
#     certificates), every curve including the ML-KEM hybrids
#     (HelloRetryRequests), ALPN (hostile names: GO-2025-4008), SNI,
#     certificate selection, client certificates (all five ClientAuth
#     modes), session tickets (auto, off, keys, rotation), GO-2026-4337 (a
#     ticket from a configuration without client auth on one that requires
#     it, every pair), and ECH (X25519, P-256, P-384 KEMs; accepted,
#     rejected with retry configs, HelloRetryRequest); both ends' views
#     must match Go's (version, suite, curve, ALPN, SNI, resumption,
#     certificates, chains, ECH, error texts). Then the Xo client with an
#     ECHConfigList against a Go ECH server.
#  2. raw: N mutated ClientHellos (default 1500) and fixed hostile records
#     (GO-2026-4340: the ClientHello and another handshake message in one
#     record) to both servers: no crash, no hang, the same verdict.
#  3. openssl s_client against both servers (versions, suites, groups,
#     ALPN, signature algorithms, client certificates, SNI, resumption).
# XOFLAGS picks the backend. Exit status: the number of FAILs.
cd "$(dirname "$0")"
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export GOTOOLCHAIN=go1.26.11
N=${N:-1500}
W=$(mktemp -d)
trap '[ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"' EXIT
(cd compare && go build -o "$W/cmp" .) || { echo "FAIL  tls: go build"; exit 1; }
xo build --release $XOFLAGS -o "$W/xo" . >/dev/null 2>&1 || { echo "FAIL  tls: xo build"; exit 1; }
mkdir "$W/d"
"$W/cmp" gen "$W/d"
"$W/cmp" matrix "$W/d" "$W/xo" | tee "$W/out"
"$W/cmp" raw "$W/d" "$W/xo" "${SEED:-$RANDOM}" "$N" | tee -a "$W/out"
"$W/cmp" openssl "$W/d" "$W/xo" | tee -a "$W/out"
exit $(grep -c '^FAIL' "$W/out")
