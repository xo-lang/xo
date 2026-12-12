kind: interop
module: crypto
result: pass
commit: 02975987d
source: 9b29c2c3c2b58f1f3eabc804f5ac8ff51272dd5f8e7b77ea60e961fae032c846
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" crypto
measure: Go's crypto/rsa go1.26.11 through internal/goref: 300 generated cases of each of 1 reference properties (std/crypto's RSA decryption is Go's crypto/rsa), every answer matched, 9s

Interop evidence (decision 0769): std/evidence/crypto/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's crypto/rsa go1.26.11 through internal/goref: 300 generated cases of each of 1 reference properties (std/crypto's RSA decryption is Go's crypto/rsa), every answer matched
```
