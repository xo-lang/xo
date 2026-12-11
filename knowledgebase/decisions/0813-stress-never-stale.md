# 0813: A passing stress row never goes stale

Status: Accepted (owner, 2026-12-11, xw #852; written by xo-lang-2, task #1998). Supersedes 0812's depth rules (its full and short runs). Amends 0616's stress kind and 0717.

## Context

0812 (accepted earlier on 2026-12-11) would have rerun a stale stress row
at one of two depths: full or a 5-minute short run. Its stage 1 replay
(scripts/stdcov `-depth-replay 2026-11-20`, notes in the lead's
`notes/xo-lang-2/task-1995-replay.txt`) found 100 stress reruns since
Proven. With 0812's rule 4 clarified, 56 would have been full and 44
short.

The lead's count from the same history (`stress-reruns.txt`) found 2 bugs
from those reruns:

- grpc #1935, a first run of new HTTP/2 code in effect;
- log #1960 and #1962, half of it the harness's own wants.

About 20 bugs came from first runs. The owner judged that even short
reruns cost more than they find.

## Decision

1. A module's stress kind is met once `std/evidence/MODULE/stress.md`
   holds a passing row. No later change makes it stale:
   - not the module's own code, the runtime, a dependency, or the
     stress program;
   - not a commit the clone lacks;
   - not a minor cut (`-minor`).
2. Only a module with no passing stress row needs a stress run: a new
   module (std/grapheme and std/width on 2026-12-11), or one whose row
   failed.
3. A failed stress row still counts against the module until a run
   passes.
4. 0812's full and short depths and its stage 2 (short runs in
   stdproven) are dropped. `stdcov -depth-replay` stays as a read-only
   report; it is cheap and records the history behind this decision.
5. Race, fuzz, perf, interop, scaling and review evidence keep their
   staleness rules (0616, 0769, 0789, 0790, 0807).

## Consequences

- `stdcov -release` (release_own.go) skips the staleness checks for the
  stress kind; the existing result check stays (TestReleaseOwn covers a
  stress row that is old, names a missing commit, and failed).
- **Host time.** Stale stress reruns stop: about 2 host-hours a module,
  100 times since 2026-11-20 by the replay. Hosts 2 to 4 go to first
  runs, race, fuzz and gates.
- **Lost:** a regression that only a long stress run shows, from a later
  change to an already proven module. What still covers that ground:
  - the race kind, which still goes stale and runs the stress program
    under `--race` for 10 minutes (0616);
  - the full suites on main every 12 hours;
  - the fuzz kind.
- A stress program that changes (new cases, new wants) is not rerun by
  this rule. An agent who changes a program runs it once as part of that
  change.

## Alternatives

- **0812's full and short reruns:** 44 of 100 reruns would have been
  short (about 81 host-hours saved), but 56 full reruns remain for the 2
  finds above.
- **Keep stale full reruns (0616 as it was):** about 180 host-hours for
  those 2 finds.
- **Rerun on every minor cut only:** the owner chose no reruns. A minor
  cut does not change what the stress program exercises.
