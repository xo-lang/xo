kind: interop
module: textproto
result: pass
commit: 0cc90642b
source: 3ee6c206038dafad864801f91bf39b968b19e5e2a161726cd9d33bc0552b0da8
date: 2026-12-06
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" textproto
measure: Go's net/textproto go1.26.11 through internal/goref/textproto: 20,000 generated cases of the property test (header blocks, dot-encoded bodies and lines read and written), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/textproto/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/textproto go1.26.11 through internal/goref/textproto: 20,000 generated cases of the property test (header blocks, dot-encoded bodies and lines read and written), every answer matched
```
