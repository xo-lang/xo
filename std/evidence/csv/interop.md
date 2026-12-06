kind: interop
module: csv
result: pass
commit: ffcffe825
source: a310800b0a103f3af3b3eb16dd9402bc54a9e6c6afd7a6e2e6c059f7345db379
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" csv
measure: Go's encoding/csv go1.26.11 through internal/goref/csv: 20,000 generated cases of the property test (records parsed and formatted under drawn options, malformed input), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/csv/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/csv go1.26.11 through internal/goref/csv: 20,000 generated cases of the property test (records parsed and formatted under drawn options, malformed input), every answer matched
```
