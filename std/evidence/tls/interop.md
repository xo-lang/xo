kind: interop
module: tls
result: pass
commit: 948e8b2e4
source: 5cbc3c4ba33ce5e297e836a4703738a4ad1e315056ddc737562cbad0c89de758
date: 2026-12-06
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" tls
measure: Go go1.26.11 crypto/tls against std/tls over loopback TCP in both roles, 3 seeds: 192 connections (TLS 1.3 under X25519, P-256, P-384 and X25519MLKEM768; TLS 1.2 under four ECDHE-ECDSA suites and three curves; each fresh then resumed), version, suite, curve, ALPN, resumption and exported keying material equal on both ends, 6304032 bytes echoed, 4s

Interop evidence (decision 0769): std/evidence/tls/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/tls-interop.bcYn0k/xo
std/tls client, crypto/tls server, seed 1: ok 32 991699
crypto/tls client, std/tls server, seed 1: ok 32 886739
std/tls client, crypto/tls server, seed 2: ok 32 1059642
crypto/tls client, std/tls server, seed 2: ok 32 1158986
std/tls client, crypto/tls server, seed 3: ok 32 1123915
crypto/tls client, std/tls server, seed 3: ok 32 1083051
measure: Go go1.26.11 crypto/tls against std/tls over loopback TCP in both roles, 3 seeds: 192 connections (TLS 1.3 under X25519, P-256, P-384 and X25519MLKEM768; TLS 1.2 under four ECDHE-ECDSA suites and three curves; each fresh then resumed), version, suite, curve, ALPN, resumption and exported keying material equal on both ends, 6304032 bytes echoed
```
