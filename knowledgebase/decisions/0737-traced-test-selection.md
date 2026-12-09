# 0737: traced test selection for program and compiler tests

Status: Accepted (owner, 2026-11-22, xw ask #264: steps 2 and 3; step 2,
#610, is on main as 06c3521b21; step 3, traces, is task #678). Earlier:
Proposed (owner, 2026-11-21: "yes" to claiming the ADR and filing steps
1 and 2).

## Context

A test block's `os` is a TestOs (MemFs, virtual clock, seeded Rand, FakeNet;
core 9.2), Xo has no global variables, and the native scheduler is seeded
(0350). So a test without `uses` has an outcome that is a function of the
code it executes and its seed: if no definition a test executed changed, its
outcome cannot change. In Go or Java this rule is unsound (a test may read
the clock, environment or files); in Xo it holds.

Today's selection guesses from outside: `--watch` and `--since` match names
in the source text (0267, 0701), the result cache replays only an unchanged
run (0439), and 0657 compares whole golden binaries.

Ceiling (tier 920, offload host log lead-tier920-off-cmd.log, timed steps
only): of 9,439 s, the deterministic steps (llvm 3,392, selfhost 2,240,
stdwasm 564, gen 446) are 6,642 s (70%); cmd 1,534 and stdcov 1,132 (28%)
are partly selectable; fuzz 131 (1.4%) is not. At 3 tiers a day that is
5.5 host hours a day selectable exactly, 2.2 partly. These are ceilings:
how many binaries change between consecutive tiers is not yet measured.

Step 1, first counts (xw-1, 2026-11-22, task #525; host 2, linux/arm64,
arm64 backend, every golden of test/golden built by both xos and compared
with scripts/identity; ~/xo-lead/notes/xw-1/525-build-breakdown.md):

- 7e1c1ce2e0 to 1df67288a1 (2 commits, one closure file, 14+/1-): 432 of
  432 binaries identical (the best case).
- 0f2ad3121a (compiler/ssa, generic instance thunks, 22+/16-) against its
  parent: 283 of 430 identical (66%), 147 differing, 0 failed.

So a pass change leaves about two thirds of the golden binaries identical.
Builds are path independent (three goldens built from two directories gave
identical binaries on the native and LLVM backends, 2026-11-22), so a
tier's new checkout path does not change a binary.

## Decision (in steps)

1. Measure: for the commit pairs of the last 10 tiers, build every golden
   (arm64, llvm, amd64) and every std module test binary with both xos and
   count the changed binaries. This bounds what steps 2 to 4 save.
2. Binary keyed tier steps: extend 0657's selection from the gate to the
   tier; a golden or std test binary identical to the last passing tier's is
   not rerun. The llvm step's fixed floor (3,056 s with 0 of 717 goldens
   selected, gotchas/gate-fixed-floor.md) is removed in the same step.

   As built (task #610, 2026-11-22): the key is per golden subtest, not
   per step (a step of the continuous tier fails somewhere most runs, so a
   whole-step rule would skip nothing). internal/xotool goldenpass.go keys
   llvm TestGolden and arm64 TestGoldenRun on the binary's SHA-256 with
   the build-info id masked (0657's rule), every file of the golden's
   directory but its .xo sources (want.txt, args, stdin, data), the host's
   OS and architecture, the test name and its run settings (leak check,
   free check). The continuous tier (ctier.sh) records and skips
   (`XO_GATE_GOLDEN_PASS_DIR=/work/golden-pass`, `XO_GATE_GOLDEN_PASS_SKIP=1`);
   the 8-hourly tier records and never skips, so a full unselected tier
   still runs on its cadence. A failing run removes the golden's key, a
   fail and a pass of one golden in one merge remove it, so only a binary
   identical to the last passing run's is skipped. The skip saves the run;
   the build still happens (the key is the binary).

   Std module test binaries are not keyed: no step of the continuous tier
   runs them (stdcov and stdwasm run only in the 8-hourly tier, which never
   skips), so a key would save nothing until one does.

   Input keys (task #1836, 2026-12-08): the same subtests also get a key
   made before the build (internal/xotool goldeninput.go): the xo
   binary's SHA-256 and XO_CLI's flags; every file `xo build
   --backend=B --list-inputs DIR` names, by path and content; every file
   of the golden's directory; the host, the backend and the build
   options; the C side (the C compiler and clang, each by path and
   `--version`; CC, CFLAGS, LDFLAGS, SDKROOT, MACOSX_DEPLOYMENT_TARGET);
   every XO_* variable but the record, cache and path ones and gate.sh's
   XO_GATE_* knobs; and the run settings. A match with the last passing
   run's input key skips the build as well as the run ("cached pass:
   inputs identical to run R at SHA, which passed it"); a miss builds,
   and the binary key still applies. pass.json entries carry the input
   key and the run and commit that passed; a skip by binary adopts the
   new input key, a failure drops both. XO_GOLDEN_NOCACHE=1 turns input
   skips off. A golden whose sources `use c` a header outside its
   directory is never input skipped (system headers are not hashed).
   Any compiler change misses every key (the xo binary is in it); the
   traces of step 3 are what narrow a compiler change. Proofs on host 3:
   on this change's tree (2026-12-09, task #1836), 1,037 goldens on each
   backend: a no-change rerun cached 2,066 of 2,074 and skipped 7 more as
   binary identical (arm64 54 s and llvm 55 s against 210 s and 2,139 s
   recorded); a std/toml content edit built only its 4 users on each
   backend (llvm's 4 rebuilt to an identical binary and skipped as such),
   2,058 cached; a want.txt edit failed on both backends and passed
   once restored; a deliberate miscompile (float add emitted as sub in
   both backends, a new xo) cached none of the 23 float goldens and
   failed 23 on arm64 and 16 on llvm. The
   4 goldens that are never input keyed include a C header from outside
   their directory. Log: t1836 proof4 (lease l1-1836-proof4).
3. Execution traces: `XO_TEST_TRACE` records the defhashes (and the machine
   code hash of each function) a test executed; selection reruns a test only
   when its recorded set holds a changed hash. The compiler gets the same
   trace while it compiles each golden function, so a compiler change maps
   to the golden functions whose compile touched it.
   As built for the compiler's goldens (task #678, 2026-11-23): the trace
   is of functions, not defhashes. scripts/goldsel/trace.sh builds
   compiler/xo with the LLVM backend and clang's SanitizerCoverage (one
   guard per function, scripts/goldsel/cov.c records each guard hit and
   its PC, names.py names it with nm), compiles every golden once per
   backend (llvm, arm64) with that xo, and goldidx.py writes
   DIR/OS-ARCH-BACKEND/index.json (function to the goldens whose compile
   reached it) and DIR/T, the traced commit. golden-trace.sh builds it on
   each gate host every 8 hours (/work/golden-trace); offload-gate.sh
   passes XO_GATE_GOLDEN_TRACE, and gate.sh's llvm step
   (golden_trace_select) maps the diff T..HEAD to functions with
   scripts/goldsel/goldsel.py (a changed line belongs to the last top-level
   declaration at or before it; a new function or a changed type, const or
   global walks its `xo refs` callers to traced functions) and selects the
   union over both backends' traces plus the golden directories changed.
   It selects all whenever the trace cannot answer: no trace for this
   host's OS and architecture (a darwin trace never reaches the ELF linker),
   T not an ancestor of HEAD, uncommitted compiler or std changes, an
   unresolved line or a refs walk that ends with work left, or a change
   outside compiler/ that xo's `build --list-inputs` scope puts over 300
   goldens (std/native and llrt changes reach every golden's runtime).
   Soundness, measured (xw-1, darwin/arm64, scripts/identity on every
   golden at C~1 and C, xw1-678-sound2 and sound1): the three commits the
   trace selects 0 for (babb45be3a, 76b06345f3, 9829a71c84) differ in 0 of
   870, 867 and 864 arm64 binaries; the control 1eba925422 differs in 3
   goldens outside its 9 compiler selections, all from its std/native
   changes, for which the gate selects all. On llvm (linux/arm64, host 2,
   identity -jobs=11, 2026-11-23, sound-host2.log): babb45be3a,
   76b06345f3, 9829a71c84 and the control 1eba925422 each differ in 0 of
   870 llvm binaries (the same 4 goldens fail to build at each parent and
   commit), so no llvm golden was missed; 1eba925422's 3 arm64 differences
   have no llvm counterpart.
   Cost of a trace (host 1, linux/arm64, golden-trace.sh at 9360edd18a,
   2026-11-23, gtrun run8): the instrumented xo builds in 1,080 s (no LTO
   link, XO_NOLIBC=0 for cov.o), then 873 goldens trace in 207 s on llvm
   and 525 s on arm64: about 30 minutes, inside a plain 45-minute lease.
4. Pass replay: each compiler pass's recorded inputs (the 0382 cache
   entries) form a corpus; an edited pass reruns on them, and identical
   outputs prove no golden can change. Differences report as a behavior
   diff and continue only those functions downstream.

Never selected away: tests with `uses` (real capabilities), fuzz
exploration, stress and soaks, and a full tier run at least once a day that
checks the selection missed nothing.

## Consequences

Step 2, measured (xw-1, 2026-11-22, host 2, linux/arm64, 568f2fb87e built
with XO_BACKEND_CACHE=off, offload job gp610; log
~/xo-lead/agents/xw1gp610m.59225-cmd.log): two rounds of llvm TestGolden
and arm64 TestGoldenRun over 866 goldens, the second skipping.

| step | round 1 (records) | round 2 (skips) |
|---|---|---|
| llvm TestGolden | 924 s, 866 pass | 907 s, 865 skipped, 1 pass |
| arm64 TestGoldenRun | 220 s, 866 pass | 198 s, 865 skipped, 1 pass |

The skip is exact (one golden's key differed between the rounds, its binary
or a file in its directory, not yet traced, and it ran), but it saves little: the 866 runs sum to 96 to 97 s
(conc_scope_bg_outlive alone 21 s), so the steps are their builds. The
compiler-change floor of the per-push gate (HEAD's IR of every golden,
1,132 to 1,703 s in 17 gates of 2026-11-20 to 11-22,
gotchas/gate-fixed-floor.md) is not one binary keys can remove: it moves
to step 3, which must avoid the builds, not the runs.

## Alternatives

- Names-only selection (0701, today's `xo test --since`): a test reruns
  when a file whose name its module reaches changed. It is cheap and needs
  no build, but a change to std/native or the compiler names every test,
  so it saves nothing on the pushes that cost the most. Step 1's pairs
  (bench/results/selective-reruns-2026-11-24.md) show how often that is:
  7 of 9 tier pairs changed std/native or std/llrt, so names alone rerun
  every golden on them, while their binaries changed every arm64 golden
  on 6 of 9 pairs and 0.9% to 15.8% of them on the rest
  (2bd6ca2fa0..e16a72414b changed one std/native file and 136 of 860
  arm64 goldens). Kept as the first filter; not the selection.
- Whole binary keying only (0657): rerun a test whose masked binary hash
  changed. Exact, and step 2 showed it costs nothing to check, but the
  build it needs is most of the step's time (step 2: 907 of 924 s were
  builds), so it removes runs, not builds. Step 1 measures its ceiling:
  a mean of 2323 s of tier time a tier, 1.29 h a day at two full tiers a
  day. Kept for the steps that are their runs
  (selfhost, gen, the run half of llvm); not enough alone.
- Translation validation of changed functions: prove a compiler change
  leaves a function's output equivalent and skip the tests that reach only
  such functions. It could remove the builds 0657 cannot, but it needs an
  equivalence checker for Xo's IR, which does not exist, and a proof
  failure falls back to the full run. Deferred: step 3 tries the cheaper
  trace (per-function IR hashes before the backend) first, and translation
  validation is reconsidered only if traces leave the compiler-change floor
  (gotchas/gate-fixed-floor.md) above half its size.
