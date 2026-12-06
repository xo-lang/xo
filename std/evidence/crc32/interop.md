kind: interop
module: crc32
result: pass
commit: ffcffe825
source: c28ffd513c98b7fc8870b3c125dda16aa15abee4a13b6638cf9d7d29be1218fc
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" crc32
measure: Go's hash/crc32 go1.26.11 through internal/goref/crc32: 20,000 generated cases of the property test (IEEE, Castagnoli and Koopman checksums and incremental updates), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/crc32/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's hash/crc32 go1.26.11 through internal/goref/crc32: 20,000 generated cases of the property test (IEEE, Castagnoli and Koopman checksums and incremental updates), every answer matched
```
