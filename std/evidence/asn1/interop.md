kind: interop
module: asn1
result: pass
commit: 393e88930
source: 1358540c49f05ce124094c1ab11dc61325591c5512706d3c555df41f966f84ad
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" asn1
measure: Go's encoding/asn1 go1.26.11 through internal/goref/asn1: 20,000 generated cases of the property test (DER values written and read, mutated input), every answer matched, 8s

Interop evidence (decision 0769): std/evidence/asn1/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/asn1 go1.26.11 through internal/goref/asn1: 20,000 generated cases of the property test (DER values written and read, mutated input), every answer matched
```
