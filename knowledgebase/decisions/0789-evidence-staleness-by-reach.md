# 0789: std evidence goes stale by the module's reach, not every shared runtime file

Status: Any-change trigger replaced by 0820 (owner, 2026-12-14: stale only past 40 changed lines of executed code; the scopes stay). Accepted 2026-12-06 by the owner (xw ask #743, decision #744; proposed by xo-lang-2, task #874; amends 0769 and the release check of 0760 as amended by task #829). `stdcov -release` uses reach by default; `-stale=rt` and `-stale=api` remain for comparison. Amended by 0807 (Accepted 2026-12-08: own code stales a row only where its runs executed).

## Context

The release check (`go run ./scripts/stdcov -release`, decision 0760, task
#829) marks a module's evidence stale when its own code changed since the
evidence's `commit:`. A module's own code is its own files (std/M.xo, its
std/native files, the llrt files whose header names it) and every shared
runtime file of its closure (`// owner: rt`, release_own.go ownerOf).

On 2026-12-06 that check on origin/main marked 65 decision 0769 rows stale
(interop, scaling, invariants; task #874). A diagnostic calling stdcov's own
ownChanged, apiDiff and changedSince per row found one cause behind all 65:
std/native/llrt/bigmod.xo (`// owner: rt`), changed by one perf commit,
7739e399aa (task #1578). In 59 rows `xo api-diff std/M` exits 0, so the
module's code did not change at all. Rerunning them costs hours of host
time per runtime commit and measures nothing new for modules whose programs
never call bigmod (otp, csv, crypto's scaling program).

A runtime change can still change a module's behavior or speed, though:
bigmod is the RSA hot path, so jwt's and tls's scaling and interop depend on
it. The lead (2026-12-06) asked for a key narrower than "every rt file" and
sounder than "the module's API".

## The keys, counted on 2026-12-06 (origin/main)

Distinct module rows `stdcov -release` marks stale for code changes, per
kind, under each key (an earlier count of 68 and 33 counted ui's rows
twice):

| kind | rt (today) | api | reach |
|---|---|---|---|
| interop | 32 | 3 | 19 |
| scaling | 32 | 3 | 11 |
| invariants | 1 | 0 | 1 |
| race | 68 | 61 | 68 |
| stress | 68 | 60 | 68 |
| fuzz | 72 | 65 | 71 |
| all | 273 | 192 | 238 |

For interop, scaling and invariants every row is stale through one
runtime file, std/native/llrt/bigmod.xo, and reach removes 34 of 65 rows.
For race, stress and fuzz the module's own code changed in 186 of 208 rows
(api-diff 1 or 2: real reruns under any key); of the other 22, reach
removes one (otlp fuzz), because every test binary holds the test
runtime's files (twrun, prof, heapprof, dwline, dump), which changed too.

Reach was measured from each row's program built with `XO_KEEP_ASM=1`: a
scaling row's std/evidence/M/scaling program; an interop or invariants
row's `xo test --std-module=SM` binary (SM as the row's run.sh writes it);
a race, stress or fuzz row's module test binary. An rt file counts as
reached when a function label of it (`xo_f_bigmod_2e...`) is in the kept
assembly. jwt's interop binary holds 21 bigmod functions, otp's none;
crypto's scaling program (sha256, hmac, aes) holds none. Scripts and
tables (xo-lang-2's scratch, not tracked): l2-874s-reach-all.sh,
l2-874s-reach/rows.tsv, l2-874r-reach.sh, l2-874r-why.tsv.

Correction (2026-12-06, after acceptance): the table understates reach.
Its reach column tested each row's program only against the rt files the
earlier diagnostic listed (bigmod.xo alone), not against every rt file
that changed. With every changed file (`reach:` headers written by
`stdproven reach` at 6c7b4f8f0c), all 59 interop, scaling and invariants
rows still to rerun stay stale: each program links llrt budget.xo,
scan.xo, sigsub.xo and unwind.xo, which runtime commits of 2026-12-05 and
2026-12-06 changed (bdd40afb7c, a977dbc470, 023489642e, 369b24c1c7,
8af66ebffa). The rule is unchanged; reach saves reruns only on runtime
changes outside the files every program links, such as bigmod.

## Decision

For every evidence kind (the lead, 2026-12-06: a change outside a
module's binary cannot change its race, stress or fuzz result either), a
row is stale when:

1. the module's own code changed: `xo api-diff std/M COMMIT HEAD` exits 1 or
   2, or api-diff cannot tell and a comment-blind diff of the module's own
   files (without the rt files) differs; or
2. a runtime file in the row's `reach:` header changed in code since the
   evidence's commit.

`reach:` is a new evidence header line after `host:`: the `// owner: rt`
files whose functions the row's program holds, comma separated (empty for
none). `go run ./scripts/stdproven reach MODULE KIND...` writes it for
existing evidence (a backfill, built at HEAD); once this is accepted, every
evidence run writes it too. A row without a `reach:` header keeps today's
rule. A runtime file every binary links (the allocator, the scheduler,
the test runtime) is in every `reach:` list, so its change still stales
every row.

Per file, not per function: an inlined function leaves no label of its
own, so a function level reach would miss it; any label of the file marks
the whole file reached.

## Consequences

- One runtime commit no longer costs a rerun of every row: 238 of 273
  here instead of 273. The saving is in interop and scaling (34 rows);
  race, stress and fuzz save one row today, because their modules' own
  code changed or their test binaries hold the changed test runtime.
- Runtime files every program links (alloc, sched, pool and the like) are
  in every `reach:` list, so a change there still stales every row. That
  is intended.
- `stdproven reach` builds the row's program once more (minutes for a
  large test binary); an evidence run will add that build.
- A row whose program cannot be built for reach, or whose test binary runs
  no test without `--real` (tls's 6 skipped tests on 2026-12-06), gets no
  `reach:` header and keeps today's rule.
- `stdcov -release` takes `-stale=rt|api|reach`, reach the default since
  the owner accepted this (2026-12-06). api is for comparison only: it misses a runtime
  change that changes a module's scaling.

## Alternatives

- api only (6 rows): too loose for scaling, as above (lead, 2026-12-06).
- The front-end definition hash (`xo query hash` over the module's API,
  which folds in referenced definitions, core 4.3): blind to std/native
  and llrt. tls's 119 surface items hashed equal across 7739e399aa
  although tls reaches bigmod.
- A function level call graph from the compiler: a new output, and it
  misses inlined functions; the assembly labels already exist.
- Keep today's rule: sound, but a full interop and scaling rerun per
  runtime commit.
