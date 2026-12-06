kind: interop
module: template
result: pass
commit: a977dbc47
source: 45ce4b9012940d1bc684fc2e6f85e581eca380de7a2dda0663532118b0ae27f5
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" template
measure: Go's text/template go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/template parses and renders as Go's text/template), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/template/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's text/template go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/template parses and renders as Go's text/template), every answer matched
```
