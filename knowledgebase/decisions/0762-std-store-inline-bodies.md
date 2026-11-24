# 0762: Small std bodies in the std store, inlined across modules with no profile

Status: Accepted (owner, 2026-11-24, ask #374, xw decision #376; stage 1
opt in, default on only by a later decision against this ADR's limits).
Proposed by Xo Lang 1, 2026-11-23, task #813; stage 1 built opt in, see
Progress. Asked for by the owner on 2026-11-23 after decision 0757.

## Context

Go writes the bodies of small functions into a package's export data and
inlines them into other packages with no profile (its budget is 80 nodes
of its IR). Xo's separately compiled std (decision 0388) has the field
for it, `StdFact.inline` (compiler/ssa/stdfacts.xo, "its body for the
inliner"), but no build fills it, so the default split build inlines no
std callee into a program: every std call is a call, however small the
body.

Decision 0757 (Accepted 2026-11-23) builds the hot std callees an
`xo.layout` names from source in the program's build, as weak copies
with std's calling convention pinned, and on text cut_prefix closed 90%
of the gap to the whole build (0.517 of the default against the whole
build's 0.466, host 1). That needs a profile, so only programs with an
`xo.layout` gain. The whole build (`XO_SEPCOMP=0`) inlines everything
it likes but rebuilds std with every program.

## Decision

Two stages, each opt in (`XO_SEP_INLINE=1`) until its measurements
below, then default on by a later decision.

### Stage 1: std marks its small functions; the program builds them from source

- Std's store build (`xo dev stdobj`, std_facts) marks each std function
  whose body after std's own passes is within the arm64 inliner's
  unconditional limits (`INLINE_MAX_INSTRS` 40 and `INLINE_MAX_BLOCKS`
  12, compiler/arm64/inline.xo), makes no closure, and is not
  generic (an instance is the program's already). The mark is
  `StdFact.inline`'s first byte (`1`: built from source), so the record
  format is unchanged and an old store reads as "none".
- A program's build treats a marked callee as decision 0757 treats a
  seed at depth 1: built from source as a weak copy under std's symbol,
  its exported facts pinned; its own callees stay std's externs. The
  program's inliner (arm64, x86-64) or LLVM then decides at each site as
  for the program's own functions.
- A marked function that the program's inliner does not inline is still
  built (its weak copy and std's body link to one); stage 1 measures
  that cost in build time and size.
- 0757's seeds and stage 1's marks combine: a profile's seed keeps its
  depth, a mark adds depth 1.

### Stage 2: the body itself in the store (Go's export data)

- `StdFact.inline` holds the function's SSA after std's passes
  (rccache.xo `encode_func`, with its types written by name, since a
  program's type table numbers them differently), for the marked
  functions only.
- The program decodes it instead of parsing, checking and lowering std's
  source: no source read, no check of std's body.
- The facts version (`STD_FACTS_VERSION`) moves to v4, so every store
  rebuilds.

Stage 2 is built only if stage 1's build time cost (below) is over its
limit; otherwise stage 1 is the design.

### What is measured, for each stage

Against the default split build, `XO_SEP_PGO=1` with each row's layout
(0757), and the whole build (`XO_SEPCOMP=0`):

- Run time: `xo bench --ab` on host 1 (linux/arm64), 5 rounds: the rows
  0757 measured (text cut_prefix, atomic add, portable checked), the
  native-vs-llvm-2026-11-20.md rows, and build_json and build_http.
- Build time: the Mac, warm caches, 3 builds each of the same rows, and
  the self build (`scripts/bootstrap-xo.sh s2`).
- Store size: the std store's bytes (`<user cache>/xo/std`), and how many
  functions are marked.
- Program size: `__text` of each row and of xo itself, per backend
  (arm64, LLVM; feedback rule: an LLVM column).

Then a profile-built xo (an `xo.layout` from the self build, 0757 on top
of stage 1) on the self build: its wall time against the default xo's.

Limits for a default: no row slower beyond noise; build time at most 5%
over the default (build_json, build_http, the self build); xo's `__text`
at most 2% larger.

## Progress

- Stage 1 (task #813, 2026-11-24), opt in with `XO_SEP_INLINE=1`: std's
  store marks its small functions and a program's build pulls them from
  source as 0757's weak copies. The pull runs to a fixed point: a build
  that followed a default build of the same program (one backend cache)
  pulled 44 of text cut_prefix's 94 marked callees and left
  `sep.mark_left` at -1, since the default build's cached facts hid the
  rest (internal/arm64 TestSepInlineAfterDefaultBuild fails before the
  fix with 44 against 94 and passes after).
- First run time row, host 1 (linux/arm64, `xo bench --ab`, 4 rounds,
  none loaded; ~/xo-lead/notes/xo-lang-1/p813/ab813c.out), text
  cut_prefix scaled to about 0.7 s, default built first: `XO_SEP_INLINE=1`
  pulls and inlines 94 of 94 (mark_left 0) and runs at 0.754 of the
  default (0.699 to 0.796); before the fixed point it was 0.987, within
  noise. `XO_SEP_PGO=1` with the row's layout is 0.436 (0.409 to 0.444).
  Binary size: default 3,997,864 bytes, stage 1 3,952,352, PGO 4,003,080.
- Left before a default: the other rows, build time and `__text` per
  backend as listed above.

## Consequences

- Programs gain without a profile wherever a std call to a small body
  sits on their hot path (Str and List helpers, Map lookups, the text
  and byte predicates); the expected bound is the whole build's result
  on each row, and rows where the whole build wins nothing gain nothing.
- Build time rises by the marked functions a program reaches (parsed,
  checked and lowered from source in stage 1); stage 2 removes the parse
  and check if that is too much.
- Std's object still holds every marked body (std's own callers and a
  program's non-inlined copies link to it), so std's store grows only
  by the marks (stage 1) or the encoded bodies (stage 2).
- The pinned facts (0757) keep the calling convention, so a copy and
  std's body agree whichever the linker keeps.
- Correctness tests: the goldens on every backend with
  `XO_SEP_INLINE=1`, std's module tests in the split build, and a test
  that a marked function's copy and std's body give the same result
  (internal/llvm and internal/arm64 sepcomp tests, as 0757's).

## Alternatives

- Bodies from source with no mark (every std callee pulled, depth 1):
  the whole of std's reachable code is built again, the cost of the
  whole build without its gains in the large functions.
- Go's way directly (stage 2 first): needs a type remap between std's
  and the program's type tables before anything can be measured; stage
  1 measures the gain first with what 0757 already built.
- LLVM's LTO over std's bitcode: only for the LLVM backend, and its link
  time is the whole build's.
- Leave it to profiles (0757 only): programs without an `xo.layout`, the
  usual case, keep every std call.
