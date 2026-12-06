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

Guard (2026-12-05, task #1589): `xo test --std-module=M` run inside an Xo
checkout (an ancestor of the working directory holding std/prelude.xo and
compiler/) whose std/M files differ from those of the std beside the
binary exits 2, naming the checkout's std for --std. --std or XO_STD
names the tree on purpose and skips the check; the same files (a cached
xo's copy of this checkout's std) pass. A directory test (no
--std-module) is not checked: it tests its own directory, and its std
imports come from the binary's tree.

Second observation (2026-12-05, task #1519, ds-2): an effect property
run with `../ds-2-peer/bin/xo test --std-module=grpc --fuzz --real --ref`
answered from that worktree's std/grpc, so the std change under test was
not exercised at all: its 4,000 cases "passed", and a deliberately
corrupted expected answer kept passing too. Effect properties hide this
best, because the test file compiles from the cwd while every `use
std/...` resolves beside the binary. The same run with this worktree's
own bin/xo failed as it should. Build bin/xo (scripts/xobuild, heavy.sh
bulk class) before trusting any module run.
