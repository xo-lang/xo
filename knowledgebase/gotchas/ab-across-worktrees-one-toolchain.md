# An `--ab` across two worktrees with one toolchain hides the change

Observed 2026-12-10 (task #1939).

Symptom: `xo bench --ab WT-A/bench/perf/brotli WT-B/bench/perf/brotli` (A
older, B newer, the change in `std/`) reported every metric "within
noise", with instruction counts on the two sides equal to the last
decimal (30287304819 against 30286629836, 0.004% apart).

Cause: `xo bench --ab` builds both programs with the `bin/xo` that
invokes it, and that toolchain supplies its own `std/` to both builds. A
`std/` change is therefore compiled into neither side's program: A and B
differ only by their program sources, not by the library under test.

Fix: give each side its own toolchain. Either copy `bin/` into the base
worktree and build A with it (first check the counts differ), or use
`~/xo-lead/agents/ab-host.sh BASE NEW NAME -- PROG ARGS...`, which
builds each rev with its own toolchain on the host. `ab-host.sh ... --
self` measures the compiler itself and takes no program arguments.
