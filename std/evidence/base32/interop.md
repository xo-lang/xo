kind: interop
module: base32
result: pass
commit: 906460de9
source: ef021aa0b7f5a9e61c1bdfeb381377f55fd505f8434b66e4357ce139689c7224
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" base32
measure: Go's encoding/base32 go1.26.11 through internal/goref/base32: 20,000 generated cases of the property test (encodes and decodes, standard and hex alphabets, padded and not, malformed input), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/base32/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/base32 go1.26.11 through internal/goref/base32: 20,000 generated cases of the property test (encodes and decodes, standard and hex alphabets, padded and not, malformed input), every answer matched
```
