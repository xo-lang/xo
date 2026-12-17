kind: interop
module: adler32
result: pass
commit: 6bf8dd818
source: 7a093540eda6fdde5f117a3490f0ab75e04c33f106d4c56a67a0d9c0ae886e68
date: 2026-12-17
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" adler32
measure: Go's hash/adler32 go1.26.11 through internal/goref/adler32: 20,000 generated cases of the property test (checksums and incremental updates), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/adler32/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's hash/adler32 go1.26.11 through internal/goref/adler32: 20,000 generated cases of the property test (checksums and incremental updates), every answer matched
```
