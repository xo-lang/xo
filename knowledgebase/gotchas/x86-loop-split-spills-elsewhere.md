# A loop split on x86-64 can spill in a loop it did not split

Status: Observed (2026-12-10, task #1927)

## Symptom

bench/perf/netip compare ran about 3% slower than before on linux/amd64
(task #1887). prelude list_sort[netip.Addr] ran 419.4M instructions for
20 sorts of 20,000 Addrs against 400.8M before (callgrind); with
`XO_PASSES=-loop_split` 413.3M. The split loop itself was no slower.

## Cause

loop_split (decision 0724) keeps the first allocation's locations, gives
a call free inner loop its own names, and allocates the whole function
again. On x86-64, with five callee saved registers, that second
allocation moved them: insertion sort's swap loop, which calls memcmp in
the inlined Addr compare and so is not split, kept its index (i - 1)
and an element word in stack slots (a store and a load each per swap).
The ban on a name spilled inside its own split loop did not see it: the
cost landed in another loop.

## Fix

x86-64 keeps a split only when the blocks away from the split loops cost
no more in stack slot operands (depth weighted) than in the first
allocation (loopsplit.xo x86_alloc_cost). test/codegen/sortaddr guards
the swap's index in a register. To find such a cost: callgrind with
`--dump-instr=yes --compress-strings=no --compress-pos=no` in the
linux/amd64 Docker image (the amd64 host has no valgrind), the per
instruction counts of the function, A against B; the change shows as a
few extra instructions in blocks run about a million times, not in the
hottest loop.

## The guard was all or nothing (Observed 2026-12-12, task #2067)

On the rule above alone, a change anywhere in the function could undo
every split in it: after task #1938 (de7384b284) the split of
bench/perf/simd's main cost 2.1 more away from its loops (two depth-0
slot operands and one cold), so the whole split went and the 1M-trip
Float32 sum stored and reloaded its accumulator through a slot each
trip: add 31.2 ms against Go's 14.2 on the amd64 host, 15.3 before
(bisected on the host with a cross built bench per commit). The x86
split cost now comes in three parts (away, in the split loops, edge
blocks), and a split that at least halves its loops' slot operands for
more than its edge blocks and the code away cost is kept too;
list_sort[netip.Addr] (32256 to 29696 in its loops for 1600 in edges)
still is not. test/codegen/sumsplit guards the sum. The amd64 Docker
image (xo-linux-test:amd64-...) has no valgrind either: apt-get install
it in the container (bench/perf/http/callgrind-docker.sh does).
