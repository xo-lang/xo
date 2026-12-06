kind: interop
module: jwt
result: pass
commit: ffcffe825
source: 8a290e166bd3916a4aad17f5f69e63b58222c9546b9bf4457ec49421b1885b28
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" jwt
measure: github.com/golang-jwt/jwt/v5 v5.3.1 through internal/goref/jwt: 5,000 generated cases of the property test (tokens signed, parsed and validated, mutated tokens), every answer matched, 8s

Interop evidence (decision 0769): std/evidence/jwt/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/golang-jwt/jwt/v5 v5.3.1 through internal/goref/jwt: 5,000 generated cases of the property test (tokens signed, parsed and validated, mutated tokens), every answer matched
```
