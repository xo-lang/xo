# 0760: Std modules are Proven before a release ships them

Status: Superseded by 0774 (owner, 2026-12-01); the minor rule (`-minor`, every evidence commit after the previous minor's tag) superseded by 0820 (owner, 2026-12-14); item 3's release-notes clause also by 0801 (owner, 2026-12-08: Proven is an internal quality bar). Was: Accepted (owner, 2026-11-23: "Ensure all the std lib features going
forward are proven before we release them"; xw decision #332); item 1's
currency rule amended by the owner the same day, xw ask #335).

## Context

Std reached Proven on 2026-11-20 (96 of 96 modules, decision 0616's
evidence: race, stress, fuzz, review, perf). Modules added after that
landed without evidence: std/region, std/float16, std/safetensors and
std/gguf (xo-ai's work, merged 2026-11-23 in c09da193ed), which read
untrusted model files. Nothing stopped a release from shipping them.

## Decision

1. Every std module a release ships is Proven at the release commit:
   each evidence kind 0616 requires is committed under
   `std/evidence/MODULE/`, and the evidence is current (owner,
   2026-11-23, xw ask #335, option C):
   - a module's evidence is current while its own code is unchanged
     since the evidence commit (edits to its tests, testdata, comments,
     docs and std/changes do not count) and every std module it uses is
     itself Proven;
   - at a minor release (0.N.0) every evidence commit is also after the
     previous minor release's tag, so each minor reruns all evidence.
   The first draft required the `source:` hash (the whole use closure)
   to match; on 06c3521b21 that failed 88 of 100 modules, and the own
   code bar 87 (xw-1 #789 to #791: 82 modules have real code changes
   since their evidence).
2. The release cut checks it: `go run ./scripts/stdcov -release`
   (`-minor` at a 0.N.0 cut) lists each std module short of Proven and
   exits 1 while any remain (tasks #789, #793; toolchain.md release
   steps).
3. A module short of Proven at a cut gets its evidence first. Only the
   owner may ship a release with a module short of Proven, named in the
   release notes as experimental.
4. New std work plans its evidence in the same task: the task that adds
   a module or public API also runs or schedules its race, stress, fuzz,
   review and perf runs, so evidence is not left to a later sweep.
5. Perf rows: a module with no Go standard library twin compares against
   the reference implementation its format names (for safetensors and
   gguf, the Python readers), or says in `perf.md` that none exists.

The check (task #789, 2026-11-23): `go run ./scripts/stdcov -release`
(scripts/stdcov/release.go, TestReleaseCheck) prints each module short of
Proven with its reasons (a missing kind, a result that does not pass, a
`source:` hash other than the module's hash now) and exits 1 while any
remain. The kinds are stdcov's: race, stress, fuzz, review and gotests
where they apply, and perf except for a helper (perfHelpers) or a module
whose perf row is a committed bench/results file. The hash covers every
file in the module's use closure, so any edit to it (or to a std module
it uses) dates the evidence, not only an API or behavior change: on
origin/main at 06c3521b21, 88 of 100 modules were short, 4 with no
evidence and the rest with evidence older than their hash.

Amended (owner 2026-11-23, xw ask #335 answer C, task #793): the
check's default bar is the module's own code, not its closure hash. A
kind's evidence still counts when its `source:` differs, if no code of
the module's own (the closure's files that belong to no other std
module) changed between the evidence's `commit:` and the release
commit; a diff only in comments, blank lines or trailing space, a
`_test.xo` or testdata file, std/changes or the evidence itself is no
change. Every std module the module uses must be Proven the same way.
(Superseded by 0820: at a 0.N.0 cut, `-minor=v0.(N-1).0` also required
every evidence commit to be one the previous minor's release tag does not
contain, so each minor reran all evidence.) `-mode=hash` keeps the strict closure-hash
bar. On origin/main at b02aaa7440 the own-code bar left 87 of 100 short
(82 with code changes since their evidence, task #791).

## Consequences

- A release can wait on evidence runs (fuzz runs take hours); new std
  modules land early in a cycle so their evidence is in before the cut.
- The four modules above need evidence before 0.56 ships (task #788,
  xo-4c).
- Bug fixes to a Proven module rerun the evidence kinds the fix touches
  before the next release, not on each push (the Std Proven push rule
  for pushes is unchanged).

## Alternatives

- **Proven after release** (the practice before this decision): rejected
  by the owner; users would get unproven parsers of untrusted input.
- **Hold unproven modules out of the release build.** Rejected as the
  default: removing a module from a release breaks programs that import
  it, and the release tooling has no way to do it. Evidence first is
  simpler.
