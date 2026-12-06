kind: interop
module: cbor
result: pass
commit: 393e88930
source: 6702a0578729ff35020068fdee0eac8c79b6ed2dc3d4c3c58c68399376ff7b2f
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" cbor
measure: github.com/fxamacker/cbor/v2 v2.9.0 through internal/goref/cbor: 20,000 generated cases of the property test (items read, checked and re-encoded, mutated input), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/cbor/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/fxamacker/cbor/v2 v2.9.0 through internal/goref/cbor: 20,000 generated cases of the property test (items read, checked and re-encoded, mutated input), every answer matched
```
