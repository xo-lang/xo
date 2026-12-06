kind: interop
module: adler32
result: pass
commit: 906460de9
source: 3404e8e15f502d2d00e20369198cc5818488606ad73071f781b925f39c579f9e
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" adler32
measure: Go's hash/adler32 go1.26.11 through internal/goref/adler32: 20,000 generated cases of the property test (checksums and incremental updates), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/adler32/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's hash/adler32 go1.26.11 through internal/goref/adler32: 20,000 generated cases of the property test (checksums and incremental updates), every answer matched
```
