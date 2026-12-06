kind: interop
module: proctree
result: pass
commit: f91c0035c
source: 3d331e41d79645336bf604dfcb14f97948bc5a63aac6575949444e07b702c59d
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" proctree
measure: Go's os/exec go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (spawn carries generated argument and environment bytes), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/proctree/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's os/exec go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (spawn carries generated argument and environment bytes), every answer matched
```
