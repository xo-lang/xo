kind: interop
module: png
result: pass
commit: e96a8edd2
source: db26b4c8189747be361a69405c610bf2e9bed1fc0f9f5a4e0091cbbda30c78ac
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" png
measure: Go's image/png go1.26.11 through internal/goref: 500 generated cases of each of 1 reference properties (std/png decodes built and encoded PNGs as Go's image/png), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/png/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's image/png go1.26.11 through internal/goref: 500 generated cases of each of 1 reference properties (std/png decodes built and encoded PNGs as Go's image/png), every answer matched
```
