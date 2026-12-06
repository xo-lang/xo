kind: interop
module: textproto
result: fail
commit: a2769573f
source: 3ee6c206038dafad864801f91bf39b968b19e5e2a161726cd9d33bc0552b0da8
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" textproto
measure: run.sh printed no measure line, 1s

Interop evidence (decision 0769): std/evidence/textproto/interop/run.sh, the last 40 lines of its output.

```
ok: 0 passed, 0 failed, 0 skipped
xo test: no tests in the std module std/textproto (--fail-empty)
```
