# 0782: A default memory budget for each `xo test` process

Status: Proposed (Xo Lang 1, task #1188, owner decision #599, 2026-12-02).

Extends 0349: `xo test` gives each test process a default XO_MAX_MEM,
set above the largest measured peak of std's and the compiler's tests,
with `--max-mem` and XO_MAX_MEM to change it. Filled in with the
measurement and the change.
