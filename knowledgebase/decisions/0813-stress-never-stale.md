# 0813: A passing stress row never goes stale; race, fuzz, scaling and perf go stale on own code only

Status: Accepted (owner, 2026-12-11, xw #852 and #853; written by xo-lang-2, tasks #1998 and #2000). Supersedes 0812's depth rules (its full and short runs). Amends 0616's stress kind and 0717. Interop addendum below (owner, 2026-12-12, xw #858, task #2052).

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
   - not a minor cut (`-minor`, removed by 0820).
2. Only a module with no passing stress row needs a stress run: a new
   module (std/grapheme and std/width on 2026-12-11), or one whose row
   failed.
3. A failed stress row still counts against the module until a run
   passes.
4. 0812's full and short depths and its stage 2 (short runs in
   stdproven) are dropped. `stdcov -depth-replay` stays as a read-only
   report; it is cheap and records the history behind this decision.
5. Race (xw #853): a race row goes stale only when the module's own
   code changed (decision 0807's own-function rule when the row records
   one, else xo api-diff, else a code diff of its own files). Runtime
   code alone (reach:, the runtime functions its runs executed) no
   longer stales it.
6. Fuzz, scaling and perf (xw #853): a row goes stale only when the
   module's own code changed by 10 lines or more since the row's commit.
   - The count is cumulative, with comment lines and blank lines left
     out (stdcov's codeLines, without the `// owner: rt` files).
   - Fewer lines keep the row, and runtime code alone never stales it.
7. Interop, gotests, review and the other kinds keep their rules
   (0616, 0769, 0789, 0790, 0807).

## Consequences

- **stdcov -release** (release_own.go kindStale):
  - It skips the staleness checks for the stress kind. The result check
    stays: TestReleaseOwn covers a stress row that is old, one that names
    a missing commit, and one that failed.
  - It applies the race and 10-line rules. TestKindStale and
    TestKindStaleLineBar cover 9 and 10 lines, comment lines, and a race
    row with only runtime changes.
  - A row the line rule stales says "(N lines, at least 10; rerun)".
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

## Addendum: interop rows (owner, 2026-12-12, xw #858, task #2052)

An interop row goes stale only when the module's own source files change:
the files carrying its name (std/MODULE*.xo, std/native/MODULE*.xo,
std/native/llrt/MODULE*.xo, less test files and a file named for another
module, as std/sqlite.xo is not std/sql's) and the closure files whose
`// owner: MODULE` header names it (std/native/llrt/pg.xo for std/sql). A
code line counts (codeLines: whitespace and comments do not); one is
enough. Shared runtime the module reaches (tlsio for every network module,
rt, heap, poll: the `// owner: rt` files) never stales it, under any
`-stale` key: on 2026-12-12, 71626f09e (26 lines of tlsio) and 02975987d
staled 15 interop rows (dns, brotli, grpchealth, grpcreflect, amqptest,
cookiejar, debug, grpc...) that compare wire behavior the change did not
touch. Other kinds keep the rules above. stdcov's kindStale and
interopFiles hold the rule; TestKindStaleInterop shows a shared-file change
leaving a dependent module's row fresh and its own file's change staling it.
