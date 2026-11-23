# A full LTO link of compiler/xo is killed on a 24 GB host

Status: Observed (xw-1, 2026-11-23, task #678)

## Symptom

On host 2 (24 GB) the golden trace's instrumented xo build
(scripts/goldsel/trace.sh, `xo build --backend=llvm ./compiler/xo` with
the coverage clang wrapper) ended with `clang: error: unable to execute
command: Killed` and `linker command failed with exit code -2`, after a
page of `ld.lld: warning: ... loop not unrolled` lines. The same build
passes on the Mac (96 GB).

## Cause

A single module llvm build at -O1 or above links with full LTO by default
(compiler/xo/split.xo single_lto): the whole of compiler/xo is optimized
and code generated inside one ld.lld process. Beside two other leases on
host 2, that process ran out of memory and the kernel killed it. The
`ld.lld: warning` lines are the sign the link is doing LTO.

## Fix

Build tools that do not need the optimized binary with
`XO_LLVM_LTO=none` (trace.sh does since 2026-11-23; its coverage guards go
in at each module's compile, so the trace is the same). For an llvm gate
that must link with LTO, run it where memory allows (not host 2, see the
llvm gate note in agent-tools.md) or as a memory lease (OFF_MEM=1).

A second trap on the same build (host 1, 2026-11-23): the default Linux link of xo is static with -nostdlib (no C library), so cov.o's fopen, dladdr and ftruncate were undefined at ld.lld. trace.sh builds xocov with XO_NOLIBC=0.
