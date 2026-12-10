kind: interop
module: debug
result: fail
commit: 1c03abeaa
source: 6be06635d49d13c3002c5b6d91fa01685dc41bd5ba35ac5b710597ab098ca4d4
date: 2026-12-10
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" debug
measure: run.sh printed no measure line, 2s

Interop evidence (decision 0769): std/evidence/debug/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/debug-interop.okUQSI/xo
Go's debug/elf and debug/dwarf against std/debug's profile at 127.0.0.1:35141: panic: runtime error: slice bounds out of range [:10] with length 9

goroutine 1 [running]:
main.check({0xffffee2e9d2a, 0x16}, {0xffffee2e9d41, 0x1c}, 0xc488f, 0x2)
	/work/spds1-1933-debug/internal/goref/debugpeer/main.go:214 +0x11ac
main.main()
	/work/spds1-1933-debug/internal/goref/debugpeer/main.go:196 +0x1e4
addr 127.0.0.1:35141
```
