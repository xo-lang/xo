kind: interop
module: htmlparse
result: pass
commit: 393e88930
source: 73ea3215f34e049f1cc26719336c27cdf243aeeca7c053c98aa619a31e7f1a65
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" htmlparse
measure: golang.org/x/net/html v0.62.0 through internal/goref/htmlparse: 5,000 generated cases of the property test (parse trees of generated and mutated HTML), every answer matched, 1s

Interop evidence (decision 0769): std/evidence/htmlparse/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/net/html v0.62.0 through internal/goref/htmlparse: 5,000 generated cases of the property test (parse trees of generated and mutated HTML), every answer matched
```
