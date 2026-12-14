# 0807: std evidence stale on its own code only where its runs executed

Status: Any-change trigger replaced by 0820 (owner, 2026-12-14: stale only past 40 changed lines in the executed functions; the scoping stays). Accepted 2026-12-08 (owner, via the lead's recommendation 5; lead review). Written by xo-lang-2 for task #1843. Amends 0789 rule 1 and 0790 item 2.

## Context

`stdcov -release` showed 77 of 104 modules short of Proven on
2026-12-08, nearly all because evidence was older than the module's own
code. Decision 0789 rule 1 stales every evidence kind of a module on any
change to its own code (xo api-diff 1 or 2, or a code diff when api-diff
cannot tell), so one edit to an error message reruns six kinds of
evidence, though the race, stress or fuzz runs never executed the edited
function. Decision 0790 already narrows the runtime side to the functions
the runs executed (`ran:`, from `--cover=func` profiles), but kept the
module's own code at rule 1.

Two defects surfaced while reading the code:

- `ran:` meant two things. stdproven's fuzz runner wrote its per-test case
  counts as `ran: TEST=N` (26 fuzz files on 2026-12-08), and 0790's
  recorder writes the executed functions as `ran: PATH: fn, ...` (25
  files). stdcov read a counts line as an empty function record, so a
  runtime change never staled those 26 fuzz rows; and recordRan replaced
  the counts a partial fuzz run resumes from.
- stdcov's function finder did not match a method (`fn (r: T) name`), so
  a changed method counted for the function above it.

## Decision

1. **Record the module's own functions.** An evidence run records in
   `ran:` the functions it executed in the runtime's files (as 0790) and
   in the module's own source closure (stdproven's source hash files; no
   test file), and adds `ran-scope: rt, own`.
2. **Own code stales a scoped row only where it ran.** For a row with
   `ran-scope: rt, own` and a function record, a change to the module's
   own code makes the row stale only when:
   - a changed function is in the row's `ran:` record (a changed line
     counts for its enclosing function or method; a changed top-level
     constant for the functions that use it); or
   - a file changed outside any function (a struct, an enum, a type, a
     `use`) and the runs executed a function of that file; or
   - a line in a test block of a recorded file changed (a test block has
     no function of its own in a profile).

   A function the runs never executed (new, or not reached) does not
   stale the row, whatever xo api-diff says. The runtime part is 0790's.
3. **Unscoped rows keep today's rules**: 0789 rule 1 for own code, 0790
   or 0789 for the runtime.
4. **`ran:` is only the function record.** The fuzz runner writes its
   counts as `cases:`, and still reads a `ran:` of counts in a file
   written before this. stdcov treats a `ran:` without `PATH: fn` groups
   as no record.
5. stdcov's function finder skips a method's receiver, and a line in a
   test block, struct, enum, interface, type, impl, const, let or var
   declaration has no enclosing function.

## Consequences

- An edit to a function the evidence runs did not execute (an error
  path no test reached, a new function, a helper only another kind's
  program uses) no longer reruns the row. The evidence claims what ran,
  as 0790 already says for the runtime.
- The count drops only as evidence is rerun: rows written before this
  have no own-function record, so they keep rule 1 until their next run.
  The short count before and after this change on 2026-12-08 is in task
  #1843's report.
- The 26 fuzz rows whose `ran:` was counts are no longer exempt from
  runtime changes: they go through 0789's reach or rule 1, as rows with
  no record do, so some may now show stale that were wrongly current.
- 0807 does not let untested code count as Proven: a new function, or
  one no evidence run reached, still needs coverage through stdcoverage
  and TestStdAPICovered, which are unchanged. 0807 only decides when a
  run's evidence is still current, not whether the module is tested.
- `ran:` grows by the module's executed functions (tens to a few
  hundred names). stdproven writes it, nobody edits it.
- Inlining is no gap: the coverage pass gives each function its hit
  byte before the optimization passes (compiler/ssa/cover.xo, task
  #1627), so an inlined or specialized copy of a body marks the function
  it came from, and a closure marks its enclosing function, as stdcov's
  changed-line rule counts it. 0789's per-file caution was for link-time
  reach, which has no such record.

## Alternatives

- **Per-file own reach** (a changed own file stales the row when the runs
  executed any function of it): simpler, but most modules are one or two files, so it would
  save almost nothing.
- **api-diff only** (stale when the exported API changed): misses a body
  change that changes behavior, which is what the evidence measured.
- **Count test edits**: stdcov's own code has no test files today, so a
  test edit stales no row; recording them would stale rows on every new
  test. Left as is.
