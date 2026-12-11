# 0812: Stress reruns scale with the change

Status: Superseded by 0813 (owner, 2026-12-11, xw #852: a passing stress row never goes stale; stage 1's classifier stays as stdcov -depth-replay, a report). Was Accepted (owner, 2026-12-11, xw #851; drafted by xo-lang-2, task #1991).

## Context

0616 makes a module's stress kind (`std/evidence/MODULE/stress.md`) part
of Proven. 0717 makes a stress run 30 minutes with the memory mark at
minutes 15 to 17, and the kind passes on 2 of 3 runs. Each run covers
both backends (arm64 and LLVM) plus 0638's `--check=all` leakcheck run.
A row goes stale when stdcov's rules say the code it ran changed since
its commit:

- the module's own code (xo api-diff, then its own files);
- the runtime functions its runs executed (0790's `ran:` header), or the
  runtime files it was built with (0789's `reach:`);
- under 0807, own code only where the runs executed a changed function.

A stale row is rerun in full, at the same cost as a first run.

The lead counted every `stress.md` on main on 2026-12-11
(`~/xo-lead/scratch/stress-reruns.txt`). Since Proven was reached on
2026-11-20 there have been 86 stress reruns of 62 modules whose stress
kind had already passed. At the 2 h median of a full stress kind, that is
about 180 host-hours. They found 2 bugs:

- grpc #1935. The rerun followed new HTTP/2 multiplexing code, so in
  effect it was a first run of new concurrent code.
- log #1960 and #1962. Half of this came from the harness's own wants,
  not from std/log.

No rerun that was stale only through runtime reach or a small edit found
anything. About 20 bugs came from first runs (2026-11-16 to 11-19 and
2026-12-09 to 12-11).

So a full rerun pays off when it exercises code that has not been
stressed before (a new module, or new concurrent, I/O or protocol code).
It does not pay off when the module's code is the same as at its last
pass.

## Decision

### 1. Two depths of stress run

- **Full**: today's run, unchanged. 30 minutes, both backends, the
  `--check=all` leakcheck run, the 0717 memory bar (mark at minutes 15 to
  17, 2 of 3 runs).
- **Short**: 5 minutes, arm64 only, the module's own stress program and
  load shape, no `--check` run.
  - It passes on 0 mismatches and no fault.
  - It does not judge memory: 5 minutes is before 0717's mark. The memory
    verdict of the module's last full pass stands.
  - It is recorded in `stress.md` as a new row with a `depth: short`
    header, beside the full row it builds on (`full: COMMIT`, that row's
    commit).

### 2. Which depth a stale row needs

stdcov names the depth for each stale stress row. Full is needed when any
of these is true:

1. **No full pass yet.** The module has no passing full row: a new
   module, or one whose last full run failed.
2. **Large own change.** Its own non-test code changed by more than 40
   lines since the full row's commit. That is a module file whose
   `// owner:` is not rt, counting added plus deleted lines after
   comments and blank lines are stripped (stdcov's `stripComments`), and
   excluding `_test.xo` and `std/evidence/`.
3. **Concurrency, I/O or protocol change.** A changed line of its own
   code is in a function whose body or signature:
   - uses an effect of `net`, `fs`, `sync`, `proc` or `clock`;
   - or spawns, or uses `Chan`, `Mutex`, `RwLock`, `Atomic`, `Once`,
     `WaitGroup` or `Cond`;
   - or the change adds or removes such a `uses` effect.
   "Protocol" means the code a module's interop row exercises. For a
   module with an `interop.md`, a change to any function its interop
   program calls counts here too (the module's `ran:` functions from
   that row).
4. **Stress program changed.** The module's own stress logic (its
   cases, load shape, checks or wants, in `std/evidence/MODULE/stress/`)
   changed since the full row.
   - Clarification (lead ruling, 2026-12-11, xw #339): a mechanical
     edit applied to every program's shared memory-bar or harness code
     does not count. ef0cb20d53, 0717's new mark, is one.
   - The classifier treats a commit that changed 20 or more modules'
     stress programs as such a shared edit.
   - The memory verdict under a changed bar then comes from the module's
     next full run, which rule 5 bounds at 6 refreshes.
5. **Too many shorts.** The full row is older than 6 short rows: a full
   run every 6 refreshes catches slow drift that no single change shows.

Otherwise the stale row needs a short run. That covers a row stale only
through:

- runtime reach (0789, 0790);
- a dependency module;
- an edit of 40 lines or fewer outside the functions in rule 3;
- a test-only edit.

### 3. stdcov

- `stdcov -release` lists each stale stress row with its depth and its
  reason, e.g. `stress: stale, short (runtime reach: rt/sched.xo)` or
  `stress: stale, full (own code: 112 lines; rerun)`.
- A short row clears staleness only for changes since the full row's
  commit that classify as short. If a later change needs a full run, the
  short row does not cover it.
- `stdproven stress -depth short|full MODULE` runs the named depth, and
  `-depth auto` (the default) asks stdcov.

### 4. What changes in 0616 and 0717

- **0616's stress kind:** "a stale row is rerun" becomes "a stale row is
  rerun at the depth stdcov names".
- **0717:** applies to full runs only. A short run has no memory bar and
  is a single run.

## Consequences

- **Host time.** Most reruns should become short. Each takes about 5
  minutes instead of about 2 hours of a host's time, which frees hosts 2
  to 4 for first runs, fuzz and gates. The lead's count does not record
  each rerun's cause, so how many of the 86 would have been short is
  unverified. The classifier's first job, before it gates anything, is to
  run over main's history of those 86 rows and report the full/short
  split and the host-hours it would have saved.
- **Coverage kept.**
  - A mismatch or fault that the program's work reaches in 5 minutes is
    still found on every refresh.
  - New concurrent, I/O and protocol code still gets the full run, which
    is where the bugs were.
  - A full run every 6 refreshes (rule 5) bounds how far a module drifts
    from its last full run.
- **Coverage lost.**
  - Memory growth that only a runtime change causes (no own-code change)
    is not caught until the next full run, at most 6 refreshes later.
  - LLVM-only stress failures from runtime changes are not caught by
    short runs. The full-suite tier on main every 12 hours and the fuzz
    and race kinds still run both backends.
- **Work.** stdcov's classifier (rules 1 to 5, about 200 lines of Go,
  reading `git diff` and xo's own symbol tools for function bounds), the
  `-depth` flag in stdproven, the `depth:` and `full:` headers, and tests
  for each rule.
- **Rules 2 and 3 can be tuned.** The 40-line threshold and the effect
  list are a first cut. A missed bug in a short-classified change is the
  signal to widen them, recorded as an amendment.

## Alternatives

- **Keep full reruns** (today): about 180 host-hours for 2 finds, both
  of which rules 1 and 3 would still run in full.
- **No reruns, first runs only:** loses the check that a runtime or
  dependency change still lets the stress program run clean. Short runs
  keep that check for 5 minutes of a host.
- **Short runs on both backends:** doubles the short cost for a backend
  difference the full-suite tier already covers. It can be added if an
  LLVM-only stress failure ever shows up after a runtime-only change.
- **Classify by API diff alone** (xo api-diff unchanged means short): an
  internal rewrite of a server's connection handling keeps its API and
  would get only a short run. Rule 3 looks at the changed code instead.
- **A size threshold alone, no effect rule:** a 5-line change to a lock
  order is small and dangerous. Rule 3 catches it.

## Stages

- **Stage 1 (2026-12-11, task #1995):** the classifier, rules 1 to 5, in
  scripts/stdcov/depth0812.go (tests: depth0812_test.go).
  `stdcov -depth-replay 2026-11-20` replays it over every stress rerun
  in git's history since Proven: each rerun is a row after a passing row
  of the same module.
  - First replay: 100 reruns, 72 full and 28 short. The lead's 86
    counted row dates; the replay counts every distinct commit.
  - 51 of the 72 were full only through rule 4: one commit, ef0cb20d53
    (0717's new mark), changed every stress program's memory code.
  - After rule 4's clarification (shared edits do not count): 56 full
    and 44 short, about 81 host-hours saved at 2 h a full kind. With
    rule 4 off entirely: 53 full, 47 short.
  - grpc's 2026-12-11 rerun (after #1935's HTTP/2 multiplexing) is full
    through rule 3 (its connection code: net and clock effects, Chan).
  - png's 2026-12-11 rerun names a commit that is no longer in history (a
    rebased branch's) and counts as full.
  - The per-rerun list is in the lead's notes
    (notes/xo-lang-2/task-1995-replay.txt).
- **Stage 2:** stdproven's short runs (`-depth`) and stdcov -release's
  depth per stale row, after the lead reads stage 1.
