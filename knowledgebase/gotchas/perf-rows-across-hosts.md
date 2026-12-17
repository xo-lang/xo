# A perf row compared with one from another host reads as a regression

Observed 2026-12-08 (task #1747, xo-lang-2).

## Symptom

A std perf rerun fails (`result: fail`, Xo / Go above 1.05) where the
previous row passed, and the diff of `std/evidence/MODULE/perf.md` looks
like a slowdown: timego parse 0.942 (2026-11-15) to 1.112 (2026-12-08),
bcrypt 1.000 to 1.068. A bisect then finds no commit: the oldest commit
measures as slow as main.

## Cause

The rows ran on different machines. The 2026-11-15 rows ran on linux/arm64
host 1; `stdproven perf` through stdproven-offload.sh now runs on the
linux/amd64 host by default. Xo / Go ratios move with the architecture and
the host (code generation per arch, the host's Go toolchain), so the two
ratios measure different things. The header's `host:` label said so, but
nothing compared it.

## Fix

- Since task #1748 every perf row records `arch:` (GOOS/GOARCH of the run),
  and a run that replaces a row from another host or arch prints a warning
  and writes `replaces: a row from HOST (ARCH), another machine: not
  comparable with this one`.
- Compare a perf row only with one of the same `host:` and `arch:`. To
  judge a change, rerun the old row's host (`OFFLOAD_ENV=offload.env` for
  host 1, `SP_ARCH_PIN=1`) or measure both commits on one host.
- Before a bisect for a perf drop, read both rows' `host:` lines.

## Observed again 2026-12-10 (task #1950, xo-lang-1)

`go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" region`
run directly in a worktree on the Mac measured on the Mac: `-host` is only
the row's label, so the file said `host: linux/amd64` over darwin/arm64
times (region scalar 1.188 against 1.053 on the amd64 host; every time
about half). Only the warning line ("this one on linux/amd64
(darwin/arm64)") gave it away. Run perf through
`~/xo-lead/agents/stdproven-offload.sh WT NAME -- perf -host LABEL MODULE`,
which runs on the amd64 host, and check the row's `arch:` before committing.

## Observed again 2026-12-17 (task #2408)

`stdproven perf -host "linux/amd64"` (or no `-host` at all) wrote the header
`host: linux/amd64`, while `stdcov` counts only `linux/amd64 host`, so 64
passing amd64 rows read as Early (the perf axis 59 Early). The rows did run
on the amd64 host: every one has `arch: linux/amd64`, which `stdproven`
writes from the machine that ran it, and the batch logs show the exclusive
lease on offload-amd64. One row was genuinely wrong: `std/evidence/toml/perf.md`
of 2026-12-14 said `host: linux/amd64` over `arch: darwin/arm64` (a direct run
on the Mac before task #2176's host check); it was retaken on the amd64 host.
Fix: `stdproven` `.write` labels the amd64 host `linux/amd64 host` (in perf,
serverperf and `stdproven-offload.sh`'s `-host` rewrite), `stdcov` accepts a
legacy bare `linux/amd64` only with `arch: linux/amd64`, and the 64 rows were
relabeled.
