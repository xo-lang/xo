# 0820: Std evidence goes stale only past 40 changed lines of executed code; no minor rerun

Status: Accepted (owner, 2026-12-14, xw #884 and #885; written by xo-lang-2, tasks #2189 and #2190); amended the same day for the page (task #2192), superseding 0616 section 3's aging. Supersedes 0760's minor rule (`-minor`). Replaces the any-change trigger of 0789 and 0807 and 0813's 10-line bar for fuzz, scaling and perf. Keeps 0807's executed-function scoping, 0813's narrower kinds (stress never stale, race and the line kinds own code only, interop its own files only) and 0812's full-or-short split at the same constant.

## Context

Two rules made std evidence rerun far more often than its code changed:

1. 0760's minor rule (task #793): at a 0.N.0 cut, `stdcov -release
   -minor=v0.(N-1).0` called every evidence row short whose commit the
   previous minor's tag contains, so each minor reran all evidence,
   whatever changed. The owner, 2026-12-14 (xw #884): "Drop it. Remove
   this rule."
2. 0789 and 0807: a row went stale on any changed code line in its scope
   (own code, or the functions its runs executed, and the runtime its
   ran: or reach: header lists). A one-line fix in an executed function
   reran the kind. 0813 had already moved fuzz, scaling and perf to a
   10-line bar on own code. The owner, 2026-12-14 (xw #885, option "size
   threshold"): a record goes stale only when the code its run executed
   changed by more than 40 lines.

## Decision

1. No minor rule. `stdcov -release` takes no `-minor` flag; a cut
   reruns only stale evidence. A row is never stale for being older than
   a tag. With it goes the 0.57 backfill window of 0769 (proven-0769.txt,
   which read the same flag): every cut is 0.57 or later, so every Proven
   module needs interop and scaling (and invariants where 0769 asks).
2. A record is stale only when the code its run executed changed by more
   than 40 lines (`staleLines`, scripts/stdcov/stale0820.go): lines added
   plus deleted, comments, blank lines, whitespace and `use` lines left
   out, counted in one diff from the record's `commit:` to the release
   commit (so cumulative over every commit since). 40 lines keeps it; 41
   makes it stale.
3. The code its run executed, by kind:
   - stress: none (0813: a passing stress row never goes stale);
   - race, fuzz, scaling, perf: the module's own code (no `// owner: rt`
     file);
   - interop: its own source files (0813's addendum);
   - the rest (gotests, review, invariants): its own code and the runtime
     its row records, the functions of its ran: header, else the files of
     its reach: header; a row with neither counts every file of its
     closure.
   Where the row's ran: header records the module's own functions
   (ran-scope: own, 0807), own code counts only in the functions the runs
   executed, a changed constant only when an executed function uses it,
   and other top-level code (a type, a test block) only in a file one of
   them is in.
4. One constant: 0812's stress depth rule 2 (`depthLines`) is
   `staleLines`.
5. A row with no `commit:` is stale; one naming a commit the clone lacks
   is an ERROR (task #1620), as before.
6. `stdcov -release` names the count for each stale record:
   "executed code changed since C: N lines, over 40 (FILE N, ...;
   rerun)".

## Consequences

- A cut no longer reruns every kind of every module; reruns follow code
  size. The release report and `xw std` read the same rule.
- `xo api-diff` no longer decides staleness (0765 step 4a's own-code
  test): a 50-line change with the same API is stale, a one-line change
  of the API is not.
- A record can now hide up to 40 changed lines of executed code. The 12
  hour main checks still run the full suites, and stress rows are judged
  by 0813.
- The page reads the same rule (amendment below): evidence never ages by
  date.

## Alternatives

- Keep the any-change rule and only drop `-minor`: the owner chose the
  size threshold the same day.
- A different bar per kind: one constant, shared with 0812, is what the
  owner asked for.
- Count each commit's change separately: one diff from the record's
  commit is cumulative and does not count an edit undone later.

## Amendment, 2026-12-14: the page uses the same rule (owner, task #2192)

The website's std coverage page (`stdcov`'s `fresh()`) counted evidence
while its `source:` hash matched, or for 90 days and one minor release
after the run (0616 section 3), so a record went stale by age though no
code changed, and the page and the release check disagreed. Now a record
counts on the page while its hash matches or while `kindStale` (this
decision's rule, as `stdcov -release`) does not make it stale; its date
and later tags do not matter. `-today` is accepted and ignored. A
Proven mark's text names "decisions 0616 and 0820". TestFresh: a record
100 days old with a minor tagged after it and no code change is fresh,
41 changed lines make it stale.
