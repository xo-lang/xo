kind: interop
module: base64
result: pass
commit: 7cda5cadf
source: 9887319486586c871f5ac58de2e8ad4230279c8e16e7596469a2fe17c1ceca46
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" base64
measure: Go's encoding/base64 go1.26.11 through internal/goref/base64: 20,000 generated cases of the property test (encodes and decodes in each alphabet, padded and not, malformed input), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/base64/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/base64 go1.26.11 through internal/goref/base64: 20,000 generated cases of the property test (encodes and decodes in each alphabet, padded and not, malformed input), every answer matched
```
