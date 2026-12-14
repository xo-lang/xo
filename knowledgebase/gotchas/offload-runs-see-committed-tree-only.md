# A bench or evidence knob in an uncommitted file never reaches the offload host

Status: Observed (2026-12-14, ds-3, task #2215)

## Symptom

A perf row was re-run three times with what were meant to be three different workload
multipliers, and all three produced the same numbers. The multiplier was set by editing
`bench/perf/brotli/twin.txt` (that file's third column is the program's own arguments,
read by `internal/twincheck/twincheck.go:326`: `"XOPROG GOPROG [ARGS]"`). The edits were
never committed, and every run measured the *unmodified* case.

The tell, in hindsight: the second and third tables were **byte-identical** to the first
(`69.2 | 71.6 | 1.040`), which two independent timing runs on a loaded host would never be.
That identity was the evidence that the change had not arrived, and it was read at the time
as the opposite ("the case is unstable").

## Cause

`~/xo-lead/agents/stdproven-offload.sh:606` ships the worktree to the host as a **git bundle
of commits**:

    git bundle create -q "$bundle" "$ta" "$tm" $since

`git bundle create` packs committed objects only, so an uncommitted edit to a tracked file is
not in the bundle, and the host runs the last commit's version. `offload.sh` does the same
(`:966`). Nothing warns: the run is valid, fast and green, and the log shows the run name,
the host, and a `measure:` line - all describing the *old* input.

## What to do

- Commit the change before running it. Any tracked file the run reads counts: `twin.txt`,
  `bench/*/main.xo`, evidence inputs, `.xo` sources.
- Prefer a separate commit for the knob over folding it into a later one, so a re-run can
  name the commit it used.
- If two runs of one case produce identical figures, treat that as "the change did not
  arrive" before treating it as "the case is stable".

## Distinguish from

- [`ec2-bundle-sent-head.md`](ec2-bundle-sent-head.md): a *different* bundle bug (the EC2
  scripts sent HEAD instead of the requested sha, now fixed).
- [`xobuild-dirty-build-as-ancestor.md`](xobuild-dirty-build-as-ancestor.md): concerns builds
  of dirty trees being recorded under HEAD, not what a bundle carries.
- [`host-bundle-std-mismatch.md`](host-bundle-std-mismatch.md): which std a host bundle's xo
  reads, not which working-tree changes travel.

## Cost

Three offload runs on a busy shared host, and a wrong conclusion reported to the lead ("the
case is unstable at every multiplier") that had to be retracted. The noise finding it was
built on was real, but it described one case run four times, not three multipliers.
