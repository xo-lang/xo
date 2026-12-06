kind: interop
module: bcrypt
result: pass
commit: ffcffe825
source: 66953e545bf1dd60107816d13dd5b719d70811cbf31747cc45bd7a3920177223
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" bcrypt
measure: golang.org/x/crypto/bcrypt v0.58.0 through internal/goref/bcrypt: 300 generated cases of the property test (hashes of fixed salts, compare and cost at low costs), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/bcrypt/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/crypto/bcrypt v0.58.0 through internal/goref/bcrypt: 300 generated cases of the property test (hashes of fixed salts, compare and cost at low costs), every answer matched
```
