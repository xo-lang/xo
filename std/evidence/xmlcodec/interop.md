kind: interop
module: xmlcodec
result: pass
commit: e96a8edd2
source: c0e5f49d8e459b55f8a73b6dd97b64ecf4ac15482efa15641e64ced0457dcb0f
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" xmlcodec
measure: Go's encoding/xml and strconv go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/xmlcodec's helpers are Go's encoding/xml and strconv), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/xmlcodec/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/xml and strconv go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/xmlcodec's helpers are Go's encoding/xml and strconv), every answer matched
```
