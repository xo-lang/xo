kind: interop
module: debug
result: pass
commit: 02975987d
source: ca1aeba536f7d6b604459e93aa1d07e50f7488999c00a4d92b76be565a22bf25
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" debug
measure: Go go1.26.11's debug/elf and debug/dwarf as std/debug's peer: 11 locations of a CPU profile, each named by the program itself, checked against the readers on the same binary (function, file and line), 5s

Interop evidence (decision 0769): std/evidence/debug/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/debug-interop.jaFCKG/xo
Go's debug/elf and debug/dwarf against std/debug's profile at 127.0.0.1:34459: ok 11 11
measure: Go go1.26.11's debug/elf and debug/dwarf as std/debug's peer: 11 locations of a CPU profile, each named by the program itself, checked against the readers on the same binary (function, file and line)
```
