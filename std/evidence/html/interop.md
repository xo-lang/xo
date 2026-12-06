kind: interop
module: html
result: pass
commit: 662b55b4d
source: d4314c101efee4a15ef794ac181e839005540fbce3f12b56aff9c23b95bd022c
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" html
measure: Go's html package go1.26.11 through internal/goref/html: 20,000 generated cases of the property test (escapes and unescapes, entity references included), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/html/interop/run.sh, the last 40 lines of its output.

```
ok: 2 passed, 0 failed, 0 skipped
measure: Go's html package go1.26.11 through internal/goref/html: 20,000 generated cases of the property test (escapes and unescapes, entity references included), every answer matched
```
