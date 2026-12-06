kind: interop
module: cli
result: pass
commit: 906460de9
source: 06436b6976603b015b6652c833d7421c05016815a644e9e402eabcc9cad840d0
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" cli
measure: Go's flag go1.26.11 through internal/goref/cli: 20,000 generated cases of the property test (argument lists parsed with single-dash long flags and stop at the first positional), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/cli/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's flag go1.26.11 through internal/goref/cli: 20,000 generated cases of the property test (argument lists parsed with single-dash long flags and stop at the first positional), every answer matched
```
