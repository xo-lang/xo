# 0760: Std modules are Proven before a release ships them

Status: Accepted (owner, 2026-11-23: "Ensure all the std lib features going
forward are proven before we release them"; xw decision #332).

## Context

Std reached Proven on 2026-11-20 (96 of 96 modules, decision 0616's
evidence: race, stress, fuzz, review, perf). Modules added after that
landed without evidence: std/region, std/float16, std/safetensors and
std/gguf (xo-ai's work, merged 2026-11-23 in c09da193ed), which read
untrusted model files. Nothing stopped a release from shipping them.

## Decision

1. Every std module a release ships is Proven at the release commit:
   each evidence kind 0616 requires is committed under
   `std/evidence/MODULE/`, with a `source:` hash equal to the module's
   hash at that commit (`go run ./scripts/stdproven hash MODULE`). A
   module whose public API or behavior changed since its evidence counts
   as not Proven until the evidence is rerun.
2. The release cut checks it. A release check lists each std module
   short of Proven and refuses the cut while any remain (task for xw-1:
   a `--check` the release steps run before `scripts/release.sh`).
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
