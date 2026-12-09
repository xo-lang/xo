kind: interop
module: binary
result: pass
commit: 30d2e406a
source: 99f81dd8c36831039e201982575cb0559c17302debb88aa1eda740ad9408a2b3
date: 2026-12-09
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" binary
measure: Go's encoding/binary go1.26.11 through internal/goref/binary: 20,000 generated cases of the property test (puts, reads, uvarints and varints, cut and overlong input), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/binary/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/binary go1.26.11 through internal/goref/binary: 20,000 generated cases of the property test (puts, reads, uvarints and varints, cut and overlong input), every answer matched
```
