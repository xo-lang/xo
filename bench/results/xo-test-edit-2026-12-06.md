# `xo test` after a one-line edit: 0.58.0 against main, 2026-12-06 (task #1567)

The outside evaluation that raised task #1567 timed `xo test` on xo 0.58.0 after one-line
edits of a 10-file, 3,227-line module that uses std/http and a `use c` binding, with a
shared user cache. This file compares that release with main on the same reproducer.

## Setup

- Host 1 (linux/arm64), one exclusive timing lease per xo; load average at the start of
  the timed edits was 7.30 for main and 3.58 for 0.58.0 (each xo was built on the host just
  before its run).
- xo: v0.58.0 (59c8b0d596) and main at 18e7283826 (reports 0.59.0), each built from source
  on the host.
- The reproducer (notes t1567/repro.tgz, the evaluation's module), one cache per xo
  (`XO_CACHE_HOME`), primed until std's separate variant and test variant were reused, then
  5 one-line body edits of gen4.xo, each followed by `xo test --phase-times .`.
- "Served" is the decision 0283 prototype (opt in): `xo serve` started with
  `XO_SERVE_INPROC=1`, client `XO_SERVE_TEST=1`, 5 further edits.
- Every run: 17 passed, 0 failed, 1 skipped (the ffi test needs `--real`).
- Script: notes/xo-lang-1/t1567/phase.sh (phase-srv.sh for the served rows); logs
  t1567/phase-main.log and t1567/phase-058.log.

## Results

Wall time of `xo test` after each edit, ms:

| xo | edit 1 | edit 2 | edit 3 | edit 4 | edit 5 | median |
|---|---|---|---|---|---|---|
| 0.58.0, one-shot | 1361 | 1060 | 1051 | 1046 | 1047 | 1051 |
| main, one-shot | 512 | 463 | 472 | 460 | 464 | 464 |
| main, served (opt in) | 342 | 334 | 340 | 334 | 335 | 335 |

Top phases, median of the 5 edits (`--phase-times`; a dotted phase is part of the one
before the dot):

| xo | 1st | 2nd | 3rd |
|---|---|---|---|
| 0.58.0, one-shot | ssa 237.4 | fe.build 183.8 | cc 124.3 (the link by cc) |
| main, one-shot | ssa 226.6 | check 54.8 | fe.build 27.0 |
| main, served | ssa 102.9 | check 55.9 | assemble 27.4 |

Main's link is no longer among the top phases: Xo's ELF linker links the C part's objects
since task #1572 (link.write 7.3, link.store_prepare 6.2, link.layout 4.8 ms), where 0.58.0
linked by cc (124.3 ms). The served worker's resident size was 414,928 KB.

## Reading

- Main runs the edit's `xo test` in 0.44 of 0.58.0's time (464 against 1,051 ms median),
  0.32 when served (335 ms, opt in).
- What changed between them: the link by Xo's ELF linker with glibc (#1572, #1613), the
  front end's reuse (fe.build 183.8 to 27.0 ms), and borrow inference and inlining no
  longer among the top phases.
- What is left: the ssa phase, 226.6 ms of 464 one-shot (102.9 served), task #1625.
- These are medians of 5 paired edits on one host, not an `xo bench --ab`.
