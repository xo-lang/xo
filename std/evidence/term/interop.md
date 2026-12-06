kind: interop
module: term
result: pass
commit: 7cda5cadf
source: e0b07b1a47cddd494ac7685b743cfe9184d9bd336d7671f7f1d9945939f54619
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" term
measure: golang.org/x/term v0.48.0 through internal/goref/term: 5,000 generated cases of the property test (line editor keystrokes, answers and the bytes written), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/term/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/term v0.48.0 through internal/goref/term: 5,000 generated cases of the property test (line editor keystrokes, answers and the bytes written), every answer matched
```
