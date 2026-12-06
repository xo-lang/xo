kind: interop
module: xml
result: pass
commit: 118ff65e6
source: e404476cdb756a00dd40e32c95466e8da699229273fb0b42ff23a03022a015ba
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" xml
measure: Go's encoding/xml go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/xml tokenizes as Go's encoding/xml, strict, HTML and raw), every answer matched, 1s

Interop evidence (decision 0769): std/evidence/xml/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/xml go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/xml tokenizes as Go's encoding/xml, strict, HTML and raw), every answer matched
```
