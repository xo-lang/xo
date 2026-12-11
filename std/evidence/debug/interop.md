kind: interop
module: debug
result: pass
commit: 1c03abeaa
source: 6be06635d49d13c3002c5b6d91fa01685dc41bd5ba35ac5b710597ab098ca4d4
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" debug
measure: Go go1.26.11's debug/elf and debug/dwarf as std/debug's peer: 11 locations of a CPU profile, each named by the program itself, checked against the readers on the same binary (function, file and line), 4s

Interop evidence (decision 0769): std/evidence/debug/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/debug-interop.muY2kH/xo
Go's debug/elf and debug/dwarf against std/debug's profile at 127.0.0.1:38101: ok 11 11
measure: Go go1.26.11's debug/elf and debug/dwarf as std/debug's peer: 11 locations of a CPU profile, each named by the program itself, checked against the readers on the same binary (function, file and line)
```
