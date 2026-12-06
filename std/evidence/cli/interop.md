kind: interop
module: cli
result: pass
commit: 948e8b2e4
source: 4ba751e4a9898878f24bae34f1b1780bcaf3300f77cc8ad8eab6e3e3cef4112c
date: 2026-12-06
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" cli
measure: Go's flag go1.26.11 through internal/goref/cli: 20,000 generated cases of the property test (argument lists parsed with single-dash long flags and stop at the first positional), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/cli/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's flag go1.26.11 through internal/goref/cli: 20,000 generated cases of the property test (argument lists parsed with single-dash long flags and stop at the first positional), every answer matched
```
