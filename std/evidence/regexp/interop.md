kind: interop
module: regexp
result: pass
commit: a977dbc47
source: 745fbd2243ad8133cdf2492e91e9a5bd72c0597031980bf4117b135fa7ff5a0d
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" regexp
measure: Go's regexp go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/regexp compiles, matches, splits and replaces as Go's regexp), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/regexp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's regexp go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/regexp compiles, matches, splits and replaces as Go's regexp), every answer matched
```
