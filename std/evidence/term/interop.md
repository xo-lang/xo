kind: interop
module: term
result: pass
commit: 576da87ed
source: f996fa34d019c313c4095e640f7b59151e093b034db7a93efc69b9d5a0412f02
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" term
measure: golang.org/x/term v0.48.0 through internal/goref/term: 5,000 generated cases of the property test (line editor keystrokes, answers and the bytes written), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/term/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/term v0.48.0 through internal/goref/term: 5,000 generated cases of the property test (line editor keystrokes, answers and the bytes written), every answer matched
```
