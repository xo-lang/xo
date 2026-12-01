# llvm.loop.unroll.full unrolls up to a million iterations

Status: Observed (2026-10-22, decision 0338's first gate)

Symptom: with the loops with Float arithmetic marked
`llvm.loop.unroll.full` and `-pragma-unroll-threshold=300`, nbody and
xo's own build were fine, but clang's compile of a ten line dot/axpy
test program ran over 13 minutes (cc1 at full CPU, killed). The same IR
without the mark on one loop compiled in 4 s.

Cause: the marked loop was main's outer loop, `while r < 20000` with
`t += dot(a, b)` in it: a known trip count of 20,000 around two loops
inlined into it. A loop marked `unroll.full` with a known trip count is
handled by LLVM's pragma path, whose iteration limit is
`-pragma-unroll-full-max-iterations` (1,000,000 by default); the size
limit `-pragma-unroll-threshold` did not keep clang from the work.

Fix: pass `-mllvm -pragma-unroll-full-max-iterations=32` with the
threshold, to the compile and to the LTO link (compiler/xo split.xo
unroll_flags). Marking only innermost loops instead lost nbody's gain
(2,305 M against 1,160 M: its outer 5 body loop must unroll too).

Also: when testing a clang hang, a `perl -e 'alarm N; exec @ARGV'
clang ...` wrapper stops only the driver; its cc1 child keeps running.
Add `-fintegrated-cc1` so the compile runs in the process the alarm
stops.

Also (2026-11-03, Xo Lang 1): the option is LLVM 19's (llvm-project
#78648; Apple clang 17), and clang 18, Ubuntu 24.04's, refuses it: every
LLVM build there failed with "Unknown command line argument
'-pragma-unroll-full-max-iterations=32'", though CLANG_MIN is 16. xo now
passes it only to a clang that knows it (compiler/xo clang.xo
unroll_cap_ok) and, for an older one, marks no loop for a full unroll
(the module's unroll_full off, compiler/llvm func.xo), since without the
cap such a mark can run for minutes; only the threshold goes to it.

Also (2026-12-01, task #1056, Xo Lang 1): a build path that compiles the
IR with flags of its own must take the cap too. 8a83e7a849 (2026-11-15)
made a darwin build with a dSYM and no LTO compile the IR to objects
first (ir_objects) with the compile flags alone, which dropped the cap
while the IR still marked loops; golden f32_to_bits_edges (a 100,000
iteration product loop) then ran clang -O1 past the 20 minute build
limit at 8 GB on the Mac (LoopFullUnrollPass, found with `clang -mllvm
-opt-bisect-limit=-1`: the last pass printed is the one running). The
dSYM path now takes split_compile_flags of the link flags
(compiler/xo split.xo ir_object_flags), as split_build does. To see the
flags xo gives clang, list the build's child processes with `ps -ww -o
args=` while it runs.
