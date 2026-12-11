kind: interop
module: asn1
result: pass
commit: 13f9c25c6
source: 4489fabd3f2ddf83a4b2eab40030bb88675b03f9c1286c02398ae75c0f86b484
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" asn1
measure: Go's encoding/asn1 go1.26.11 through internal/goref/asn1: 20,000 generated cases of the property test (DER values written and read, mutated input), every answer matched, 31s

Interop evidence (decision 0769): std/evidence/asn1/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/asn1 go1.26.11 through internal/goref/asn1: 20,000 generated cases of the property test (DER values written and read, mutated input), every answer matched
```
