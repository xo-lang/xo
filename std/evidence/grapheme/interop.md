kind: interop
module: grapheme
result: pass
commit: 233e91faf
source: 5e56aa61aebd4c62d72e30bba621f9fade70e120d5872d6b5896855e8fe7a183
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" grapheme
measure: github.com/rivo/uniseg v0.4.7 through internal/goref/grapheme: 20,000 generated cases of the property test (cluster ends, count and width of generated text), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/grapheme/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/rivo/uniseg v0.4.7 through internal/goref/grapheme: 20,000 generated cases of the property test (cluster ends, count and width of generated text), every answer matched
```
