kind: interop
module: htmlent
result: pass
commit: 662b55b4d
source: 4f9a032d3b0a0ee5bf26a6615f0fe4876054f639cda3edb92e682393cb61a702
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" htmlent
measure: Go's html package (its entity table) go1.26.11 through internal/goref/html: 20,000 generated cases of the property test (entity name lookups, with and without the semicolon), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/htmlent/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's html package (its entity table) go1.26.11 through internal/goref/html: 20,000 generated cases of the property test (entity name lookups, with and without the semicolon), every answer matched
```
