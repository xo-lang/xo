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

How to avoid: when one LLVM build's time is out of line, look for the
one slow part before adding jobs (`-ftime-report` on its .ll, then its
largest functions by block count), and see
[llvm-machine-combiner-giant-function.md](llvm-machine-combiner-giant-function.md)
and [llvm-instcombine-sinking-debug-records-quadratic.md](llvm-instcombine-sinking-debug-records-quadratic.md)
for the other giant function costs.
