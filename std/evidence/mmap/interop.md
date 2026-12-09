kind: interop
module: mmap
result: pass
commit: 44e33845f
source: 9c49bd214781a2f7b12165b56a6e0a998abd5f1564b73c90e04579f725047ac2
date: 2026-12-09
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" mmap
measure: Go's syscall.Mmap go1.26.11 through internal/goref/mmap: 2,000 generated cases of each of 1 reference properties (a mapped slice reads the file's bytes), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/mmap/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's syscall.Mmap go1.26.11 through internal/goref/mmap: 2,000 generated cases of each of 1 reference properties (a mapped slice reads the file's bytes), every answer matched
```
