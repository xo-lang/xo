kind: interop
module: template
result: pass
commit: 576da87ed
source: 7390a82b682cc04c17539935879f18cccb7ba070d0cba3c39e3fdc2883aceee6
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" template
measure: Go's text/template go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/template parses and renders as Go's text/template), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/template/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's text/template go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/template parses and renders as Go's text/template), every answer matched
```
