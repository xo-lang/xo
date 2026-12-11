kind: interop
module: cli
result: pass
commit: 71626f09e
source: 05fed9662f151be0914cfdf03ec47e65135f4b38ee4a26aeb0bca4b2429290ab
date: 2026-12-11
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" cli
measure: Go's flag go1.26.11 through internal/goref/cli: 20,000 generated cases of the property test (argument lists parsed with single-dash long flags and stop at the first positional), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/cli/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's flag go1.26.11 through internal/goref/cli: 20,000 generated cases of the property test (argument lists parsed with single-dash long flags and stop at the first positional), every answer matched
```
