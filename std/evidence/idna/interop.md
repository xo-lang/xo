kind: interop
module: idna
result: pass
commit: 1fdd5ad60
source: cac33b312dfca6dcc2407fef1f3e6b66fa0cfcf857315cdadb778d8d42a29d31
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" idna
measure: golang.org/x/net/idna v0.60.0 through internal/goref/idna: 20,000 generated cases of the property test (ToASCII and ToUnicode of generated labels under each profile), every answer matched, 9s

Interop evidence (decision 0769): std/evidence/idna/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/net/idna v0.60.0 through internal/goref/idna: 20,000 generated cases of the property test (ToASCII and ToUnicode of generated labels under each profile), every answer matched
```
