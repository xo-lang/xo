kind: interop
module: bufio
result: pass
commit: 76ad5ee8b
source: 38c9cfdbaf2662c6e839a6703661ba07bd13e64a5f35112c75c2ba59142f1e3a
date: 2026-12-10
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" bufio
measure: Go's bufio go1.26.11 through internal/goref/bufio: 20,000 generated cases of the property test (read, read_byte, read_line and read_until sequences over drawn buffers), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/bufio/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's bufio go1.26.11 through internal/goref/bufio: 20,000 generated cases of the property test (read, read_byte, read_line and read_until sequences over drawn buffers), every answer matched
```
