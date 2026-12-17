kind: interop
module: cbor
result: pass
commit: 2ecfc7cfc
source: 74f71c37880099ad3882510e250937120e536eee1b61186474cf3d49b2178664
date: 2026-12-17
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" cbor
measure: github.com/fxamacker/cbor/v2 v2.9.0 through internal/goref/cbor: 20,000 generated cases of the property test (items read, checked and re-encoded, mutated input), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/cbor/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/fxamacker/cbor/v2 v2.9.0 through internal/goref/cbor: 20,000 generated cases of the property test (items read, checked and re-encoded, mutated input), every answer matched
```
