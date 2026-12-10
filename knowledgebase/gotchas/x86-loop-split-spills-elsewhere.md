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
