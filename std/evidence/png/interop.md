kind: interop
module: png
result: pass
commit: 5490e2dd4
source: 109f1e7d69c54bf76097fb6d406bd1bf71a85a96b16a0c87fa8ddf353cd0274c
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" png
measure: Go's image/png go1.26.11 through internal/goref: 500 generated cases of each of 1 reference properties (std/png decodes built and encoded PNGs as Go's image/png), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/png/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's image/png go1.26.11 through internal/goref: 500 generated cases of each of 1 reference properties (std/png decodes built and encoded PNGs as Go's image/png), every answer matched
```
