# A heap profile's sample table fills, then later allocations are not in it

Status: Observed (2026-11-01)

Symptom: `XO_PROF_HEAP_AT` late in a self build shows 244 MB in use of 3.3 GB,
and "allocated" stops at 263 GB.

Cause: 65,536 samples at `XO_PROF_HEAP_RATE=4194304` (4 MiB) fill at 262 GB;
nothing after that is sampled.

Fix: the rate times 65,536 must exceed total allocation (about 290 GB for a self
build): 16 MiB, `XO_PROF_HEAP_RATE=16777216`. Compare `allocated` with the
expected total before believing a profile.

## Freed samples of more stacks than the aggregate holds (task #1504)

Status: Observed (2026-12-05); fixed.

Symptom: a long `xo dev build-each` run's heap profile (and
testdata/prof/heapaggfull at rate 1) read 0 bytes in use, with a "samples
lost" count, at a rate whose total samples were far under the table's.

Cause: since decision 0458 a freed sample folds into an aggregate by
(stack, size) and its slot goes back. The aggregate holds 16,384 pairs;
a freed sample it had no room for kept its slot, so once the program had
freed samples of more pairs than that (build-each's many threads and
stacks), the 262,144 slots filled with freed samples and every later
sample was lost, the blocks still in use included.

Fix: heapprof.xo fold drops such a sample (counted, with its bytes) and
returns its slot; the profile section carries the counts after its table
and `xo prof` prints a "note: N freed samples ... had no room" line. In use
is whole; allocated and alloc_space leave the dropped samples out.
Test: internal/llvm TestProfHeapAggFull.

Also: a profile written at exit after main returns shows what main's
frees left, so a program that drops all its state (build-each) reads
about 0 in use there, correctly; use `XO_PROF_HEAP_AT` for a mid-run view.
