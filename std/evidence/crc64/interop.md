kind: interop
module: crc64
result: pass
commit: 906460de9
source: 3bd2152457fa866fea42d7ce226f5e0ed10c3d399dff43376e90ef16b1c1f199
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" crc64
measure: Go's hash/crc64 go1.26.11 through internal/goref/crc64: 20,000 generated cases of the property test (ISO and ECMA checksums and incremental updates), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/crc64/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's hash/crc64 go1.26.11 through internal/goref/crc64: 20,000 generated cases of the property test (ISO and ECMA checksums and incremental updates), every answer matched
```
