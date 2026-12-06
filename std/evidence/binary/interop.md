kind: interop
module: binary
result: pass
commit: 906460de9
source: 02147b7cb939d66e0697a2161aa78b96c96d22ade23a0fb28e81e1aa120ded1a
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" binary
measure: Go's encoding/binary go1.26.11 through internal/goref/binary: 20,000 generated cases of the property test (puts, reads, uvarints and varints, cut and overlong input), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/binary/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/binary go1.26.11 through internal/goref/binary: 20,000 generated cases of the property test (puts, reads, uvarints and varints, cut and overlong input), every answer matched
```
