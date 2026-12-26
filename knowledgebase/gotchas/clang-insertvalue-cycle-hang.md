# clang before LLVM 23 never ends on a dead loop that updates a struct

Observed 2026-12-22 (Apple clang 21.0.0; generator seeds 1027326 and
1027626, 2 of 1,000 programs; later 1401806, 402811, 976269, 975097 and
1978012). Worked around in Xo since 2026-12-26 (`compiler/llvm/scalars.xo`).

Symptom: `xo build --backend=llvm` prints nothing and never ends. `xo`
waits with no CPU time; its `clang -cc1` child runs at 100%, always in
`simplifyExtractValueInst` (`sample PID`).

Cause: an LLVM bug, llvm-project #187381, fixed by #190279 (merged
2026-04-07; Homebrew clang 23.1.7 builds both programs' IR). When jump
threading proves a loop unreachable, two `insertvalue` of a struct the
loop carries can be left inserting into each other. That is valid IR in
unreachable code, but the function follows the chain for ever. Xo's IR
holds struct values as aggregates, so a loop that updates a struct, with
a condition LLVM can compute after inlining, can be enough.

Fix: a struct or tuple is kept as the list of its scalar parts
(`scalars.xo`). Building one, changing a field, reading a field and passing
one to a block write no `insertvalue` and no `extractvalue` of one; the whole
value is built only for the store, call or return that takes it, and a value
that arrives whole (a call's result, a load, a parameter) is taken apart where
it is defined. So no `extractvalue` reads a chain of `insertvalue`. A string,
list, enum or function value is one part. A value of more than 64 parts, or
of 4,096 bytes, stays one LLVM value and can still hang. Cost (2026-12-26):
instructions run +0.6% at most in five benchmarks, code size slightly
smaller, build time about 5% more. Golden `struct_phi_hang` (reduced from
402811) hangs without it.

With an older xo: `--opt=O1`, or `XO_CLANG` naming a clang 23. The native
backends do not run clang's optimizer.

Tried without success:

- Emitting a field update as a new struct (new field first, the others
  read from the operand): fixes 1027626, not 1027326, where LLVM's SROA
  builds the same chain from a struct reloaded from memory.
- `-mllvm` options at -O2: `-jump-threading-threshold=0`,
  `-jump-threading-implication-search-threshold=0`,
  `-enable-constraint-elimination=false`, `-inline-deferral`.
- A phi for each part of a struct that a block takes, with the struct put
  together after the phis and read by `extractvalue` as before: fixes
  1401806 and 402811, and makes 976269 hang, which built before.
