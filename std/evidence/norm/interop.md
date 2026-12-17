kind: interop
module: norm
result: pass
commit: 68f3361fc
source: 8951420b3aa09be04c47db77c2191180e395d5084916f6b62102331ef778ce4f
date: 2026-12-17
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" norm
measure: golang.org/x/text/unicode/norm v0.43.0 through internal/goref/norm: 20,000 generated cases of the property test (NFC, NFD, NFKC and NFKD of generated text), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/norm/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/text/unicode/norm v0.43.0 through internal/goref/norm: 20,000 generated cases of the property test (NFC, NFD, NFKC and NFKD of generated text), every answer matched
```
