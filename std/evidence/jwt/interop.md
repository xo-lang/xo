kind: interop
module: jwt
result: pass
commit: dffe42bfe
source: ebebff563559de33c82c92ef44051e96a11bfd14aa1fa964759859a41ac58841
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" jwt
measure: github.com/golang-jwt/jwt/v5 v5.3.1 through internal/goref/jwt: 5,000 generated cases of the property test (tokens signed, parsed and validated, mutated tokens), every answer matched, 9s

Interop evidence (decision 0769): std/evidence/jwt/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/golang-jwt/jwt/v5 v5.3.1 through internal/goref/jwt: 5,000 generated cases of the property test (tokens signed, parsed and validated, mutated tokens), every answer matched
```
