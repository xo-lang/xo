# A worktree's std tests ran another worktree's std

Status: Observed (2026-12-05, macOS arm64, task #1473)

Symptom: testing in a fresh worktree with another worktree's binary
(`../ds-2-1450/bin/xo test --std-module=std/otlp --run=...`) ignored this
worktree's edits to std/otlp_test.xo. A new test did not appear, and a
deliberate syntax error at the end of the file and in std/otlp.xo changed
nothing. Fresh caches (XO_CACHE_HOME, XO_MODCACHE, XO_TEST_CACHE=off) did
not help; the run listed only the tests the other worktree's std held.

Cause: check.std_dir (compiler/check/locate.xo) reads $XO_STD, else the
first of `<exe dir>/../lib/xo/std`, `<exe dir>/std`, `<exe dir>/../std`
that holds prelude.xo, else "std" in the working directory. A worktree's
bin/xo sits in bin/, so `../std` is that worktree's std: the binary reads
its own worktree's std wherever it is run from, and the cwd's std never
enters.

Fix: run a worktree's std tests with its own bin/xo (scripts/xobuild under
heavy.sh), or pass `--std=$PWD/std` to a borrowed binary. Then edits to
the cwd's std apply (and --std points the internal/goref lookup at the
same tree).
