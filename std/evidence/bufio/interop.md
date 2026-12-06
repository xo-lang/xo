kind: interop
module: bufio
result: pass
commit: 393e88930
source: 8d4ec22c76fb8cbf69b8d296f657a191a81ce0b47de8d4ef0a0cc5c70f39725b
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" bufio
measure: Go's bufio go1.26.11 through internal/goref/bufio: 20,000 generated cases of the property test (read, read_byte, read_line and read_until sequences over drawn buffers), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/bufio/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's bufio go1.26.11 through internal/goref/bufio: 20,000 generated cases of the property test (read, read_byte, read_line and read_until sequences over drawn buffers), every answer matched
```
