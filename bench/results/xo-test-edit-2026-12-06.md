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

## After task #1625 (2026-12-06)

The ssa phase above was the front end built twice: `crypto.token`'s
callee `native/llrt/digest.b64` was missing from std's object and facts,
so every edit joined all of std's trees and built again
(gotchas/generic-std-callee-not-in-std-object.md). With the fix, `xo bench
--ab` on host 1, the same reproducer, each run a fresh one-line edit of
gen4.xo then `xo test DIR` (A: xo at a124698b24, B: the fix; each side its
own XO_CACHE_HOME, backend cache and reproducer copy, primed; both run
through the same wrapper script; 4 rounds after 3 warmup, load 8.13 to
8.75, none loaded):

| metric | A median | B median | B / A | 95% interval | verdict |
|---|---|---|---|---|---|
| wall_ms | 457.0 | 261.6 | 0.572 | 0.554 to 0.606 | better (n=4) |
| cpu_ms | 516.3 | 327.5 | 0.634 | 0.605 to 0.66 | better (n=4) |
| max_rss_kb | 256890 | 129764 | 0.505 | 0.501 to 0.506 | better (n=4) |

One edit's phases after the run: A ssa 223.98 ms with the rebuild, B ssa
33.24 ms without it. Script: notes/xo-lang-1/t1625/ab1.sh, log t1625/ab4.log.

## After the 0.59.1 crash fix (2026-12-06)

2aa9c95984 builds every `use c` program whole again (a separate build
ran std's no-C-library start under glibc's threads and crashed on linux
7.0; gotchas/nolibc-start-with-libc-pthread.md). The reproducer has a C
dependency, so its edits lose separate compilation and the #1625 row
above no longer holds. Same script and host as that row (`xo bench --ab`
on host 1, A: xo at f5fc044dad, the fix's parent; B: 2aa9c95984; 4 rounds
after 3 warmup, load 7.24 to 7.78, none loaded):

| metric | A median | B median | B / A | 95% interval | verdict |
|---|---|---|---|---|---|
| wall_ms | 258.2 | 938.4 | 3.634 | 3.558 to 3.693 | worse (n=4) |
| cpu_ms | 318.7 | 1412 | 4.431 | 4.361 to 4.515 | worse (n=4) |
| max_rss_kb | 130122 | 624252 | 4.797 | 4.535 to 4.98 | worse (n=4) |

One edit's phases after the run: A ssa 32.45 ms, B ssa 226.15 ms (the
whole program). The way back is a std object whose start matches the C
library (glibc's TLS and pthread with std built separately). Script:
notes/xo-lang-1/t0591/ab-cownld.sh, log t0591/ab-cownld.log.

## After task #1634 (2026-12-06)

36796ad3d8 compiles a linux `use c` program separately again, against
std's variant for programs linked with the C library (`xo dev stdcache
--libc`). Same script and host as the rows above (`xo bench --ab` on host
1, A: xo at b3b7dc737f, the fix's parent; B: 36796ad3d8; B primed until
its C library variants were reused; 4 rounds after 3 warmup, load 7.29 to
7.83, none loaded):

| metric | A median | B median | B / A | 95% interval | verdict |
|---|---|---|---|---|---|
| wall_ms | 919.0 | 258.5 | 0.281 | 0.272 to 0.384 | better (n=4) |
| cpu_ms | 1391 | 319.1 | 0.229 | 0.222 to 0.303 | better (n=4) |
| max_rss_kb | 629938 | 130274 | 0.207 | 0.204 to 0.208 | better (n=4) |

One edit's phases after the run: A ssa 228.56 ms (the whole program), B
ssa 32.05 ms. B's 258.5 ms matches the #1625 row's 261.6 ms before the
crash fix. Script: notes/xo-lang-1/t1634/ab1634.sh, log t1634/ab1634.log.
