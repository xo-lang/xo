kind: interop
module: debug
result: fail
commit: 1c03abeaa
source: 6be06635d49d13c3002c5b6d91fa01685dc41bd5ba35ac5b710597ab098ca4d4
date: 2026-12-10
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" debug
measure: run.sh printed no measure line, 5s

Interop evidence (decision 0769): std/evidence/debug/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/debug-interop.flSLQV/xo
Go's debug/elf and debug/dwarf against std/debug's profile at 127.0.0.1:37317: panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x10 pc=0xffe18]

goroutine 1 [running]:
debug/dwarf.(*Entry).AttrField(...)
	/usr/local/go/src/debug/dwarf/entry.go:396
debug/dwarf.(*Entry).Val(...)
	/usr/local/go/src/debug/dwarf/entry.go:387
debug/dwarf.(*Data).LineReader(0x29f460?, 0x1ea4f6882150?)
	/usr/local/go/src/debug/dwarf/line.go:150 +0x28
main.check({0xffffceea6d28, 0x16}, {0xffffceea6d3f, 0x1c}, 0xf36a6, 0x2)
	/work/spds1-1933-debug2/internal/goref/debugpeer/main.go:264 +0x5f0
main.main()
	/work/spds1-1933-debug2/internal/goref/debugpeer/main.go:196 +0x1e4
addr 127.0.0.1:37317
```
