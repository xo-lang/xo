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
