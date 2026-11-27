# Fusing GPU kernels into one threadgroup ran 4.5 times as long as the chain it replaced

Status: Observed (2026-11-27, task #1030, Inkling 2 Mini on an Apple M5 Ultra).

## Symptom

Inkling's message gate is three dispatches: `ikctlh2` (64 hidden numbers, a threadgroup of 256 threads a
number), `ikctlo` (2,304 values, a thread a value, 128 multiply-add pairs each) and `ikrms` (a norm, one
threadgroup of 256). To save two dispatches a gate, a first fused kernel (`ikgate`, never pushed) did all three
in one threadgroup of 256 threads a position: a thread made its share of every hidden number, then its 9 of the
2,304 values, then the norm. Every sum was in the same order and the unit test against the chain passed.

Generation got much slower (xo-ai's rows, `~/xo-ai/ink1001/f1030.out`, 2026-11-27):

- short prompt: 52.11 to 28.80 tokens a second (a token 18,484 to 33,947 us on the GPU);
- 16,468 token prompt: 41.75 to 25.30 (23,199 to 38,749 us);
- by kernel at 16,468: `ikgate` 938,309 us over 2,304 runs, 407 us a run, where the kernels it replaced
  (`ikctlo`, `ikctlh2` and the gates' share of `ikrms`) took 210,329 us.

## Cause

A dispatch through the shim costs a few microseconds: the nine kernels of a token that read almost nothing
(`ikrms`, `ikconv`, `ikqkv` and others) average 7.4 us a run in the same profile, and the dispatch microbenchmark
(task #1026) puts the shim's own share at 1.3 to 1.55 us. A kernel's time above that is the longest run of work
one thread does by itself: about 0.13 us a multiply-add pair that reads memory, from `ikctlo` (128 pairs a
thread, 24 us a run).

The chain is fast because it is wide: `ikctlh2` spreads its 295,000 pairs over 16,384 threads and `ikctlo` its
295,000 over 2,304. The fused kernel put the same work on 256 threads, about 2,300 pairs each, so a thread's own
run went from 128 pairs to 2,300 and the kernel from 44 us (the three together) to 407. Two saved dispatches
were worth about 14 us.

A norm over 2,304 values cannot share a dispatch with a map a thread a value either: a threadgroup holds at
most 1,024 threads, and a sum across threadgroups needs another dispatch.

## Fix

Fuse only where the width is kept:

- the same kernel over more rows of its grid: a layer step's three gates side by side (`ikctlh2g`, `ikctlog`,
  `ikrmsg`: three "positions" with their own scratch rows), 9 dispatches as 3, a thread doing what it did;
- two kernels with the same threadgroup shape, where the second reads what the first's same thread just made:
  the norm into the mix over depth (`ikrmsmixq`, both threadgroups of 256), the queries' copy into `ikqkv`
  (`ikqkvg`).

Before writing a fused kernel, count the multiply-add pairs its busiest thread runs and compare with the
kernels it replaces: if that number grows by more than the dispatches saved are worth (about 7 us each, at
0.13 us a pair: about 50 pairs a dispatch), the fusion loses.

See also [metal-thread-walks-its-own-run.md](metal-thread-walks-its-own-run.md), the same cost from the other
side. The rows of the fusions that kept the width (51.996 to 58.099 tokens a second short, 41.649 to 45.833 at
16,468, the same bits) and a table of a token's kernels against a memory-bandwidth floor are in
bench/results/ink-fuse-2026-11-27.md.
