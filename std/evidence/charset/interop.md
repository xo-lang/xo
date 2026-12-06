kind: interop
module: charset
result: pass
commit: 393e88930
source: 4d2081ffec2411695149d5f663c86a74cf384004e18f6de3e1e716dc8c85257e
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" charset
measure: golang.org/x/text/encoding v0.43.0 through internal/goref/charset: 20,000 generated cases of the property test (decodes and encodes in each charset, invalid input), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/charset/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/text/encoding v0.43.0 through internal/goref/charset: 20,000 generated cases of the property test (decodes and encodes in each charset, invalid input), every answer matched
```
