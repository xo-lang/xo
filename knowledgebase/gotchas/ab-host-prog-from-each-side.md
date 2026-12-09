# ab-host builds the program from each side's own tree

Status: Observed (2026-11-19 and 2026-12-09, xo-lang-2). Warned by ab-host.sh
since task #1877.

Symptom: an `ab-host.sh BASE NEW NAME -- PROG ARGS` run reports a large
"worse" (B/A 6.35 for bench/perf/brotli enc1 8) when only NEW's commit
changed the benchmark program, here to add a repeat argument: A ran the
program once (31.8 ms), B eight times (202 ms).

Cause: scripts/lead/ab-host-remote.sh builds PROG from each worktree,
`cd "$W/$s/$prog"` for s in a and b, so BASE's copy of the program runs
on A's side with the same arguments.

Fix: a change to the benchmark program for an --ab goes on both sides.
Commit it on BASE too (`git worktree add -b NAME DIR BASE`, then
`git cherry-pick` the bench commit) and pass that commit as BASE. The
local commits need no push: ab-host bundles them. Check that the A and
B medians are in the range one run of each gives before reading B/A.

Again 2026-12-09 (task #1877): an --ab of 541463aee against 40d83212f
with `bench/perf/netip compare 5` read B/A 4.60 (17.2 against 79.1 ms)
and was reported as a regression. 4c228b8fb4, inside the range, gave the
program its REPS argument, so the base ran one pass and the new side
five. The lead had already taken it toward the release's known issues
before the retraction. Since #1877, ab-host.sh prints

    ab-host: WARNING: PROG differs between A and B; ...

with the commits that changed PROG (its ab-progdiff part, tested by
scripts/lead/ab_host_progdiff_test.sh). Read the warning before B/A. For
a bisect across such a change, pick arguments both versions read alike
(`compare 1`, where the old program ignored the count), or count
instructions with callgrind on that form.
