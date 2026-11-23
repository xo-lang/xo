# 0757: Hot std call sites inlined from the std store (profile guided)

Status: Accepted (owner 2026-11-23, xw ask #333; written by Xo Lang 1,
task #712, at the owner's request of 2026-11-22). Opt in (`XO_SEP_PGO=1`);
the default build is unchanged. Go-style cross-module inlining with no
profile is task #813.

## Context

The default build compiles std apart (decision 0388) and inlines no std
function into a program: the facts std exports have a place for a
function's body (compiler/ssa stdfacts.xo `StdFact.inline`) that
nothing fills. The whole program build shows what that costs on loops
that call a small std function each turn
(bench/results/native-vs-llvm-2026-11-20.md: portable checked 3.036 on
arm64 against 1.038 whole, atomic add 1.687 against 0.719, text
cut_prefix on x86-64 1.611 against 0.762, native over LLVM).

A layout profile (decision 0403) already says which calls are hot:
`xo prof FILE.xoraw --layout=` writes `edge CALLER CALLEE WEIGHT` lines.

## Decision

Opt in first: `XO_SEP_PGO=1` with an `xo.layout` (decision 0403).

- Seeds: the callee of every `edge` line whose weight is at least 1% of
  the profile's samples (compiler/xo main.xo). The build prints
  `sep pgo: N seeds, depth D: NAMES`.
- A seed's body is built from source in the program's build instead of
  being an extern of std's object, and so is every std function it
  names, to a depth of 6 (`XO_SEP_DEPTH` changes it; compiler/ssa
  build.xo `pull_depth`, `note_pull`). The program's inliner then
  inlines them at the hot sites like any function of the program.
- A pulled copy is a weak definition under std's own symbol (`Module.pulled`;
  arm64 gen.xo, x86win.xo), so std's object and the copy link to one
  body, and std's objects keep calling it.
- A pulled copy keeps std's calling convention: its exported facts
  (`StdFact`, without views) are pinned (`Module.pinned`): the returned
  views (retview.xo) and borrowed parameters (rc.xo `pinned_borrows`) are
  std's, not proved again from the copy. It is no candidate for the
  unique list facts of decision 0322 (uniqvar.xo `uniq_candidates`):
  std's objects are callers the program does not see.
- The layout's seeds survive lower's link view and the check's retry
  (check/load.xo), so a std record or a retried check builds the same
  copies.

Std's store is not changed: the bodies come from std's sources, which
every build already has, not from a body kept in the facts
(`StdFact.inline` stays empty).
## Consequences

Measured 2026-11-23 on host 1 (linux/arm64, `xo bench --ab`, 5 rounds,
notes/xo-lang-1/p712: ab712b.out, ab712c.out, ab712d.out), each row's
own layout, B over A wall time:

| row | XO_SEP_PGO=1 / default | whole (XO_SEPCOMP=0) / default |
|---|---|---|
| text cut_prefix | 0.517 (0.467 to 0.539), better | 0.466 (0.459 to 0.492), better |
| atomic add | 0.997, better | 1.0, within noise |
| portable checked | 1.000 | 1.005 (1.001 to 1.01), worse |

- On text cut_prefix the profile closes 90% of the gap to the whole
  program build ((1 - 0.517) / (1 - 0.466)). Atomic add and portable
  checked have no gap to the whole build on linux/arm64: the gaps in
  native-vs-llvm-2026-11-20.md are to LLVM, not to separate compilation.
  On the Mac, portable checked retires the same instructions in all
  three builds (342.86M default, 342.84M whole, 342.87M PGO).
- Output: every row's result is the same in the three builds (ab712c).
- Size: +5472 bytes (text), +1328 (atomic), 0 (portable).
- Build time (the Mac, text row, warm caches, 3 builds each): about 105
  ms default against about 185 ms with XO_SEP_PGO=1.
- Only programs with an `xo.layout` pay; without one nothing changes.
- Next before a default: rows where the whole build wins by more than
  noise (the x86-64 rows of native-vs-llvm-2026-11-20.md), and a check
  that a stale layout (callees renamed) only loses seeds.

## Alternatives

- Bodies in std's facts (`StdFact.inline`, the stub's first idea): std's
  store grows by every small function's body for every program, hot or
  not, and the facts' format and its readers change. Building the few
  hot ones from source costs only the programs with a layout.
- The whole program build (`XO_SEPCOMP=0`): inlines everything, but
  loses separate compilation's build time for every program; it stays
  the ceiling this is measured against.
- Inlining without a profile (every small std callee): the build pulls
  std bodies at every call site of every program, the cost separate
  compilation was made to remove.
- A strong copy under a program-local name: std's objects would keep
  their own callers' copy, so the program carries two bodies of each
  pulled function.
