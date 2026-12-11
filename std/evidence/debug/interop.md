kind: interop
module: debug
result: fail
commit: 1c03abeaa
source: 6be06635d49d13c3002c5b6d91fa01685dc41bd5ba35ac5b710597ab098ca4d4
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" debug
measure: run.sh printed no measure line, 4s

Interop evidence (decision 0769): std/evidence/debug/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/debug-interop.3iuEjW/xo
Go's debug/elf and debug/dwarf against std/debug's profile at 127.0.0.1:42001: FAIL 7 of 11 locations differ from debug/elf and debug/dwarf: loc 1 pc 0x442940 (main): debug/dwarf main.xo:0, the profile .:0; loc 2 pc 0x4439c9 (serve): debug/dwarf main.xo:27, the profile main.xo:58; loc 3 pc 0x444b21 (serve.fn3): debug/dwarf main.xo:18, the profile main.xo:53; loc 4 pc 0x444b4c: debug/dwarf names "xo_f_xo_2erun_5bTask_5b_28_29_2c_20_28_29_5d_5d", the profile "xo.run[Task[(), ()]]"; loc 5 pc 0x4e1c2c (cabi.fiber_main): debug/dwarf sched.xo:279, the profile cabi.xo:1090
addr 127.0.0.1:42001
```
