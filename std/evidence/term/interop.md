kind: interop
module: term
result: pass
commit: 409fedb3b
source: 74f9c9585ae46349f919de2c8d1b34cb222d2930a4248a144e8cdcb7c71c327a
date: 2026-12-15
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" term
measure: golang.org/x/term v0.48.0 through internal/goref/term: 5,000 generated cases of the property test (line editor keystrokes, answers and the bytes written), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/term/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/term v0.48.0 through internal/goref/term: 5,000 generated cases of the property test (line editor keystrokes, answers and the bytes written), every answer matched
```
