kind: interop
module: adler32
result: pass
commit: dd979a3f8
source: 54f72531a5f1f9d4871ed16ac339b5540fa4923d347798343fae5b9fd33b15c3
date: 2026-12-17
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" adler32
measure: Go's hash/adler32 go1.26.11 through internal/goref/adler32: 20,000 generated cases of the property test (checksums and incremental updates), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/adler32/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's hash/adler32 go1.26.11 through internal/goref/adler32: 20,000 generated cases of the property test (checksums and incremental updates), every answer matched
```
