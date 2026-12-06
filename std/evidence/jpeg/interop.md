kind: interop
module: jpeg
result: pass
commit: a977dbc47
source: 0cc5d054d0edecdbdd5e928380ef717cc78ca5df895fabddc18ae4fa34092f39
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" jpeg
measure: Go's image/jpeg go1.26.11 through internal/goref: 500 generated cases of each of 2 reference properties (encode gives Go's image/jpeg bytes; decode and decode_config answer as Go's image/jpeg on changed files), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/jpeg/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: Go's image/jpeg go1.26.11 through internal/goref: 500 generated cases of each of 2 reference properties (encode gives Go's image/jpeg bytes; decode and decode_config answer as Go's image/jpeg on changed files), every answer matched
```
