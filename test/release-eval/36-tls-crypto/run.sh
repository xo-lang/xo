#!/usr/bin/env bash
# Stage 36 (0.55.0's TLS server and crypto): three parts, each its own
# module with a Go reference in compare/ (Go 1.26.11, GOTOOLCHAIN):
#   tls/     std/tls's server against Go's tls.Server, openssl s_client and
#            hostile ClientHellos; the Xo client's ECH against a Go server
#   crypto/  std/crypto, std/hpke, std/bcrypt, std/otp against Go
#   x509/    std/x509 against crypto/x509
# Each part prints PASS/FAIL/KNOWN lines; the exit status is the number of
# FAILs of all three. XOFLAGS (e.g. --backend=go) and N reach each part
# (N is its own scale in each: see the part's run.sh).
cd "$(dirname "$0")"
fails=0
for part in tls crypto x509; do
  echo "== $part"
  ./$part/run.sh
  fails=$((fails + $?))
done
echo "36-tls-crypto: $fails failed"
exit $fails
