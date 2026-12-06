kind: interop
module: crypto
result: pass
commit: a977dbc47
source: ceb0a5a86d0b402d9349c3cee38a244eb4fd5277d0935c331e677c2fbe5dc2ed
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" crypto
measure: Go's crypto/rsa go1.26.11 through internal/goref: 300 generated cases of each of 1 reference properties (std/crypto's RSA decryption is Go's crypto/rsa), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/crypto/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's crypto/rsa go1.26.11 through internal/goref: 300 generated cases of each of 1 reference properties (std/crypto's RSA decryption is Go's crypto/rsa), every answer matched
```
