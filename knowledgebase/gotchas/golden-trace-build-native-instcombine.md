# The golden trace's instrumented xo took 36 to 78 minutes: one clang on x.build_native

Status: Observed (2026-12-01, task #1093)

Symptom: scripts/goldsel/trace.sh's instrumented build of xo (LLVM,
`XO_LLVM_LTO=none`, -O2, `-fsanitize-coverage=func,trace-pc-guard,pc-table`)
grew to 36 to 78 minutes on host 2, against the scheduled golden trace's
90 minute lease. On a quiet host 2 with two clang jobs it took 1,351 s,
of which the cc phase was 1,329 s; one part, prog.0.o, took 776 s at
3.9 GB while the others took 43 to 106 s. Four clang jobs on a busy host
made it slower (2,006 s, prog.0 1,553 s): the length is one clang, not
the number of jobs.

Cause: the split (compiler/xo/split.xo) balances its parts by IR bytes,
and every part was 66 MB, but clang's time is not linear in bytes.
prog.0 holds `x.build_native` (compiler/xo/main.xo, about 1,900 source
lines, 7,276 IR blocks; the next largest function of the build has
1,055). `clang -ftime-report` on prog.0: 917 s, InstCombinePass 583 s,
code generation 249 s. The coverage guards add a block edge and a call
per block, which makes the function larger still. xo's own
GIANT_FN_BLOCKS (8,000) did not reach it.

Fix: trace.sh's clang wrapper runs scripts/goldsel/optnone.sh on each
module, which marks a function of more than 4,000 blocks
(`XO_TRACE_OPTNONE_BLOCKS`) `noinline optnone`. With x.build_native
marked by hand, prog.0 took 85 s and the build 845 s (host 2,
notes/xo-lang-2/l1093-p1.log). Through optnone.sh (which also marks
x.llvm.Gen.inline_rt and x.arm64.G.inline_rt) the build took 680 s and the
whole trace (995 goldens on each backend) 1,838 s at 6.6 GB peak, host 2,
2026-12-01 (notes/xo-lang-2/l1093-trace.log). The trace keeps every guard: coverage is
per function, and a function that is not optimized inlines nothing.
Test: scripts/lead/goldtrace_optnone_test.sh (TestLeadShell).

Follow-up (task #1096, 2026-12-01): build_native is split into phase
functions (build_llvm, link_target, win_amd64_target, win_arm64_target,
build_wasm_native, lib_opts, lib_outputs, fn_cache_dirs, after_emit,
undef_check, layout_opts), 1,918 source lines to 554. A plain
`xo build --backend=llvm ./compiler/xo` (caches off) on host 3 went from
1,219 s to 497 s: the slowest part's clang from 625 s (prog.0.o) to
67 s (prog.9.o), the LTO link 332 s to 143 s, xo's peak heap 8,342 MB to
7,296 MB (notes/xo-lang-2/l1096-before4.log, l1096-after4.log). On host 2
both builds were OOM-killed at the LTO link (ld.lld 21 GB). optnone.sh
stays: x.arm64.G.inline_rt (6,880 blocks) and x.llvm.Gen.inline_rt
(6,147) are over its 4,000. Test: internal/repotest TestBuildNativeSplit
caps build_native and its phase functions at 700 lines.

How to avoid: when one LLVM build's time is out of line, look for the
one slow part before adding jobs (`-ftime-report` on its .ll, then its
largest functions by block count), and see
[llvm-machine-combiner-giant-function.md](llvm-machine-combiner-giant-function.md)
and [llvm-instcombine-sinking-debug-records-quadratic.md](llvm-instcombine-sinking-debug-records-quadratic.md)
for the other giant function costs.

Follow-up (task #1099, 2026-12-01): the two inline_rt functions are split
into chains of about 250 source lines (inline_rt, inline_rt_2, ...; each
piece tries the next for a name it does not match). The largest function
of xo's LLVM build is now x.arm64.G.regalloc at 3,894 blocks (was
x.arm64.G.inline_rt at 6,880), under optnone.sh's 4,000, so optnone.sh
marked nothing and is removed with its test and trace.sh's wrapper loop.
A plain LLVM build of xo on host 3 took 470 s before and 483 s after
(notes/xo-lang-2/l1099-before.log, l1099-after.log): the split is for the
instrumented build. trace.sh's instrumented build (no LTO, coverage flags)
with no function marked took 705 s on host 3, its slowest clang 144 s
(prog.7.o, 1.6 GB; notes/xo-lang-2/l1099-aftercov.log), against 680 s
through optnone.sh before and 776 s for one unmarked clang before #1096. Test: internal/repotest
TestInlineRTSplit caps each piece at 400 lines.

Guard (task #1104, 2026-12-01): internal/llvm TestXoIRFunctionBlocks
(in `go test -short`, about 12 s) emits xo's LLVM IR with `xo asm
--backend=llvm ./compiler/xo` and fails on any function over 5,000
blocks; it failed at 143fc67d22^ (inline_rt 6,880 and 6,147) and passes
at the split (largest x.arm64.G.regalloc, 3,894). A function past the cap
is split, not the cap raised. Listed in infrastructure/agent-rules.md.
