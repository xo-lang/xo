kind: interop
module: mmap
result: pass
commit: fce4befd6
source: 311074c7b4cd7d4a2b2d3a52b00f91581df473be7c09077355b96cd95b0af5ff
date: 2026-12-09
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" mmap
measure: Go's syscall.Mmap go1.26.11 through internal/goref/mmap: 2,000 generated cases of each of 1 reference properties (a mapped slice reads the file's bytes), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/mmap/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's syscall.Mmap go1.26.11 through internal/goref/mmap: 2,000 generated cases of each of 1 reference properties (a mapped slice reads the file's bytes), every answer matched
```
