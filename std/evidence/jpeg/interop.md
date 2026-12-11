kind: interop
module: jpeg
result: pass
commit: 595c746f0
source: d3c8bcd2894d3b96ed09199c0397ec511f6a4ec3aee289edfe2931a8138b9775
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" jpeg
measure: Go's image/jpeg go1.26.11 through internal/goref: 500 generated cases of each of 2 reference properties (encode gives Go's image/jpeg bytes; decode and decode_config answer as Go's image/jpeg on changed files), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/jpeg/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's image/jpeg go1.26.11 through internal/goref: 500 generated cases of each of 2 reference properties (encode gives Go's image/jpeg bytes; decode and decode_config answer as Go's image/jpeg on changed files), every answer matched
```
