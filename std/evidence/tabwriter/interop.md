kind: interop
module: tabwriter
result: pass
commit: 7cda5cadf
source: 3c8c7d20fed3259169c9750ba55aabe00a7dc7c4e8dd820355f9d4221827d6a0
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" tabwriter
measure: Go's text/tabwriter go1.26.11 through internal/goref/tabwriter: 20,000 generated cases of the property test (tables of drawn cells under each setting and flag), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/tabwriter/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's text/tabwriter go1.26.11 through internal/goref/tabwriter: 20,000 generated cases of the property test (tables of drawn cells under each setting and flag), every answer matched
```
