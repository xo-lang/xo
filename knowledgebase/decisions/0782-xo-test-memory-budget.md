# 0782: A default memory budget for each `xo test` process

Status: Accepted (owner decision #599, 2026-12-02; Xo Lang 1, task #1188).
Extends 0349.

## Context

Decision 0349 gave every native program a memory budget (XO_MAX_MEM),
but only xo itself has one by default. A test binary had none: a test
that allocates without end (a loop that never stops, a cache keyed by a
counter) grew until heavy.sh's HEAVY_MAX_GB or the operating system
stopped it, and the gate with it, on a host shared by other agents'
jobs. The owner asked (decision #599) that `xo test` set a default per
test binary, above the largest peak of std's and the compiler's tests.

The measurement (2026-12-02, linux/arm64 host 2, origin/main; scripts
m2.sh and m3.sh in the task's notes): every std module's tests (`xo test
--count=1 --std-module=M` for the top level modules, native/* and the
std/ forms of the ambiguous names) and `xo test --count=1 compiler/...`
(828 tests), each test process run through an XO_TEST_EXEC wrapper that
records its peak resident set (RUSAGE_CHILDREN, so a process the test
starts counts too), with XO_MAX_MEM=off. 714 processes. The largest
peaks: regexp 766 MB, brotli 73 MB, big 48 MB, ui 44 MB, prototext
34 MB, debug 28 MB, compiler 26 MB; every native/* module 15 MB or less.

## Decision

1. `xo test` passes XO_MAX_MEM to each test process it runs (the batch
   processes, a test run alone, property cases, shrinking replays):
   `--max-mem=SIZE` if given (0349's syntax: bytes, or a number with
   `K`, `M`, `G`; `0` or `off` for none; an invalid size is a usage
   error, exit 2), else XO_MAX_MEM as set in the environment (passed
   through unchanged, `off` included), else the default, 4G (4 GiB).
2. The default is more than 5 times the largest measured peak (regexp's
   766 MB). The budget counts mapped heap bytes, which bound the
   resident set from above (0349 item 1), so the margin also covers the
   heap's mapped but unused chunks, other hosts and backends.
3. A test past its budget fails as 0349 stops any program: status 70
   and `fatal error: memory budget exceeded: N MB mapped, more than
   XO_MAX_MEM (M MB)`, shown in the test's failure; the next test runs.
   The report and `fault: out of memory` are written to the process's
   real standard error (llrt stdio.err_fatal): a test binary's Stdio is
   the test world's, which lost those lines when the process ended, and
   the failure said only "the test exited with status 70" (found by this
   change's test, cmd/xo TestXoTestMaxMem).
4. The budget is in the test result cache's key (`--max-mem` is a run
   flag; XO_MAX_MEM was keyed already as an XO_* variable).

## Consequences

- A runaway test fails in seconds with a line that names the budget,
  instead of holding a gate host's memory.
- A test that starts xo (or another native program) passes the budget
  on: that child runs under the test's budget, not xo's own larger
  default. The measured peaks include such children. A test that needs
  more sets XO_MAX_MEM for that child, or the run uses `--max-mem`.
- Non-native backends (wasm under Node) read no XO_MAX_MEM; the word is
  passed and ignored.

## Alternatives

- A budget per test rather than per process: the heap's mapped total is
  per process, and batches run many tests in one; per process is what
  0349 measures.
- A fraction of physical memory, as xo's own default: a test's peak does
  not scale with the machine, and a fraction would let a runaway take
  tens of GB on the larger hosts.
- No default (opt in with --max-mem): the owner asked for a default.
