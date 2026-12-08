# A breakpoint at an inlined call's entry stopped in the callee's frame

Status: Observed (2026-12-07, task #1682)

**Symptom.** On windows/amd64, `xo debug` with the LLVM backend:
`b main.xo:9`, `run`, `p n` printed `error: <optimized out>` for
`let n = 41` (TestDebugConstStr/llvm, found by the 0.59.1 release verify).
The stop read `stopped at breakpoint 1: ... obj.rs_with_cap [inlined] at
obj.xo:1575`. The native backend and the build before e7f30a7a4d were
right.

**Cause.** e7f30a7a4d (task #1649) made a line breakpoint also stop at
the entry of each call inlined at the line. Line 9,
`show(os, "${n} ${k}")`, inlines the string builder obj.rs_with_cap,
whose entry came first. The stop selected frame 0, the inlined callee,
and `p n` found that function's own parameter `n` (the builder's
capacity), optimized out there, not main's `n`. The DWARF was right:
main's `n` had its location at that address.

**Fix.** A stop at a line breakpoint selects the innermost frame at the
breakpoint's file and line (compiler/debug bpt.xo `stop_frame`), as gdb
shows a stop at an inline call site, and the stop text names that frame.
`next` from it steps over the inlined call. Reading the DWARF of a
windows build cross-built on the Mac (`XO_CLANG` and `XO_WINSYSROOT`
from toolchain.md, `xo build --asm=FILE`, `llvm-dwarfdump`) found this
without a round trip to the box: `xo asm` writes no debug information.

**Test.** compiler/debug core_test.xo "a stop at an inlined call's entry
shows the line's frame (task #1682)"; cmd/xo TestDebugConstStr/llvm on
the Windows box (`win-debug-run.sh`).
