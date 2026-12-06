kind: interop
module: rate
result: pass
commit: 662b55b4d
source: eede7c3d501b5b87715b454ed321faf04dd5b4afd759c33507da498fbf2ebc01
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" rate
measure: golang.org/x/time v0.16.0 through internal/goref/rate: 20,000 generated cases of the property test (drawn limits, bursts and operation sequences), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/rate/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/time v0.16.0 through internal/goref/rate: 20,000 generated cases of the property test (drawn limits, bursts and operation sequences), every answer matched
```
