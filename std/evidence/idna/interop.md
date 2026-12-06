kind: interop
module: idna
result: pass
commit: 662b55b4d
source: 43b4baadf7fdc861b507d754c17e8964dbf7cf90ebef483c2d75810202155e30
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" idna
measure: golang.org/x/net/idna v0.60.0 through internal/goref/idna: 20,000 generated cases of the property test (ToASCII and ToUnicode of generated labels under each profile), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/idna/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/net/idna v0.60.0 through internal/goref/idna: 20,000 generated cases of the property test (ToASCII and ToUnicode of generated labels under each profile), every answer matched
```
