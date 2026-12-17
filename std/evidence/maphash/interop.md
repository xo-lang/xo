kind: interop
module: maphash
result: pass
commit: 64a4dceb2
source: f5af33bb59b41c7f16791db68bb6a72926d830fe8a0ce3740801caaa391f2a8a
date: 2026-12-17
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" maphash
measure: Go's hash/maphash go1.26.11 through internal/goref/maphash: 20,000 generated cases of the property test (equal inputs equal hashes across split Writes, Reset and WriteString), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/maphash/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's hash/maphash go1.26.11 through internal/goref/maphash: 20,000 generated cases of the property test (equal inputs equal hashes across split Writes, Reset and WriteString), every answer matched
```
