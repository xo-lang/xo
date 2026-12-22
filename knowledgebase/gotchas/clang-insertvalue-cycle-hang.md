# clang before LLVM 23 never ends on a dead loop that updates a struct

Observed 2026-12-22 (Apple clang 21.0.0; generator seeds 1027326 and
1027626, 2 of 1,000 programs). Not worked around in Xo.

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

Workaround: `--opt=O1` (checked on both programs), or `XO_CLANG` naming a
clang 23. The native backends do not run clang's optimizer.

Tried without success:

- Emitting a field update as a new struct (new field first, the others
  read from the operand): fixes 1027626, not 1027326, where LLVM's SROA
  builds the same chain from a struct reloaded from memory.
- `-mllvm` options at -O2: `-jump-threading-threshold=0`,
  `-jump-threading-implication-search-threshold=0`,
  `-enable-constraint-elimination=false`, `-inline-deferral`.

Not tried: a phi for each scalar field instead of one of the struct,
which would leave no chain between iterations.
