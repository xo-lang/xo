kind: interop
module: debug
result: fail
commit: 1c03abeaa
source: 6be06635d49d13c3002c5b6d91fa01685dc41bd5ba35ac5b710597ab098ca4d4
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" debug
measure: run.sh printed no measure line, 4s

Interop evidence (decision 0769): std/evidence/debug/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/debug-interop.rzUFLy/xo
Go's debug/elf and debug/dwarf against std/debug's profile at 127.0.0.1:40377: FAIL 11 of 11 locations differ from debug/elf and debug/dwarf: loc 0 pc 0x4275c: debug/dwarf names "", the profile "main.run"; loc 1 pc 0x42940: debug/dwarf names "", the profile "main"; loc 2 pc 0x439c9: debug/dwarf names "", the profile "serve"; loc 3 pc 0x44b21: debug/dwarf names "", the profile "serve.fn3"; loc 4 pc 0x44b4c: debug/dwarf names "", the profile "xo.run[Task[(), ()]]"
addr 127.0.0.1:40377
```
