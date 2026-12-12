kind: interop
module: jwt
result: pass
commit: 0b772d824
source: d6d9f5e2c5ed8cc0a1ec9dafbeb70d1dddf4a45a21303b10fc4d393349449817
date: 2026-12-12
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" jwt
measure: github.com/golang-jwt/jwt/v5 v5.3.1 through internal/goref/jwt: 5,000 generated cases of the property test (tokens signed, parsed and validated, mutated tokens), every answer matched, 7s

Interop evidence (decision 0769): std/evidence/jwt/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/golang-jwt/jwt/v5 v5.3.1 through internal/goref/jwt: 5,000 generated cases of the property test (tokens signed, parsed and validated, mutated tokens), every answer matched
```
