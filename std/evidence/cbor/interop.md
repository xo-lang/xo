kind: interop
module: cbor
result: pass
commit: 76ad5ee8b
source: 6782c429e173629955e95f6170fbf7cdcbf62147f5a8a41ae47d6049494bd434
date: 2026-12-10
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" cbor
measure: github.com/fxamacker/cbor/v2 v2.9.0 through internal/goref/cbor: 20,000 generated cases of the property test (items read, checked and re-encoded, mutated input), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/cbor/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/fxamacker/cbor/v2 v2.9.0 through internal/goref/cbor: 20,000 generated cases of the property test (items read, checked and re-encoded, mutated input), every answer matched
```
