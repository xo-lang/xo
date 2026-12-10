# 0724: arm64 loop splitting from a first allocation

Status: Accepted (xo-lang-1, 2026-11-19, task #426)

## Context

The arm64 register allocator is greedy: each value gets one location for
its whole life, with no live range splitting. A value defined before a
hot inner loop and used after it, in a function whose calls force many
values into callee saved registers or slots, often lands in a slot for
the whole function, so the loop reloads it on every iteration (brotli's
`rb_match` and `create_backward_references` showed `ldr x, [sp, #N]`
before the loop compare). A naive split of every inner loop (rename
every value live through it) cost 0.24% more instructions on brotli
enc11: it renamed values that were fine in a register and added moves on
the loop edges.

## Decision

A default on pass `loop_split` (compiler/arm64/loopsplit.xo; off with
`XO_PASSES=-loop_split`) splits in two phases:

1. In a function with a non tail call, at most `SPLIT_MAX_INSTS` (2000)
   instructions in hot blocks (cold blocks, such as fault messages under
   fault_cold, do not count; 2026-11-19, task #450) and an innermost loop with no call, switch, entry or
   return, it allocates once as usual and keeps the locations. A loop
   with such a block counts as the blocks its header reaches without
   one, when they hold a cycle back to the header and no other loop's
   header (2026-11-19, task #438): a rare call, and an inner loop only
   reached past it, leave the common path split.
2. For up to 16 such loops with at most 8 edges in or out (not
   counting exits to fault paths, of which at most 48; task #450) and at least
   11 general registers live in it, if a value the loop names had no
   register in the first allocation, every value named in the loop and
   live across its edges (not wide, not live into a landing pad of a
   faulting point in the loop, and either named in the loop or in a
   register in the first allocation) gets a new name inside the loop;
   edge blocks copy between the names with a parallel move flagged
   `IF_SPLIT`, which the allocator takes as a hint to give both names
   the same register.
3. If any loop was split, the function is allocated again; otherwise
   the first allocation is kept as is.

Liveness is computed once per function and reused across its loops
(innermost loops are disjoint, so a split changes only its own loop and
edges).

## Consequences

- bench/perf/brotli enc11 0.19% fewer instructions (callgrind,
  linux/arm64), enc6 unchanged (+0.007%); `xo bench --ab` on host 1
  within noise (1.000, 0.991 to 1.004; a version without the size cap
  measured cpu 0.965 against an older base). Outputs are identical.
- 67 of brotli's 1955 functions change. Building compiler/xo takes the
  same time (emit phase within noise with the size cap; without it the
  second allocation of the largest functions made emit 50% to 100%
  longer).
- test/codegen/loopsplit checks that the loop no longer reloads its
  bound from the stack; it fails with `-loop_split`.
- Splitting the call free part of a loop (task #438, 2026-11-19):
  bench/perf/brotli enc11 6,499,614,129 to 6,209,902,866 instructions
  (4.46% fewer, callgrind, linux/arm64); update_nodes' j loop, which
  calls rb_match on about 1 in 30 iterations and runs an inner loop
  after it, had 14 stack loads and stores per iteration and has 1.
  Outputs are identical. test/codegen/loopsplit work_rare fails
  without it. Renaming the read only values a pad reads as well (the
  outside name living on through the loop for the pad) measured 0.4%
  worse than leaving them and was dropped.
- The second allocation is kept only when every instruction still finds
  registers to reload its spilled operands into (split_scratch_ok,
  2026-11-19): split names held across a loop left a madd of three
  spilled names in xo.mlog.vals no free register, and compiler/xo did
  not build; such a function keeps its first allocation.
- x86-64 (task #481, 2026-11-20): the x86 path (isel.xo, its own
  allocation after x86_retarget) never ran the pass. It now does, with
  three differences. `SPLIT_MIN_LIVE` is 6 (8 on Windows): System V has
  five callee saved general registers, not ten. shrink_split has run
  before it there, so the edge blocks are added to its region and edge
  tables (x86_split_blocks). And a name that still has no register
  inside its loop after the second allocation is not split: the
  function is split again without those names and allocated a third
  time (G.split_made, G.split_ban). Without that rule each such value
  was copied between two slots at every loop edge (a push and pop
  pair): update_nodes' j loop was entered through seven of them and
  bench/perf/brotli ran slower split than unsplit (enc11 1.052, enc6
  1.074, enc1 1.083 of the unsplit build). With it, on the linux/amd64
  host over 30 interleaved rounds against the Go twin (the host not
  exclusive, load 7): enc11 1.054 of Go unsplit and 1.033 split (split
  over unsplit 0.977), enc6 0.995, enc1 1.010, the decoders 0.988 to
  1.003; outputs identical. update_nodes' j loop keeps its counter,
  its two shift words, the mask and the distance in registers.
  Building compiler/xo for linux/amd64 takes the same time (emit 18.2
  and 19.1 s split, 22.1 and 18.5 s unsplit, on the Mac). The amd64
  sample and the pass hunt's goldens pass (53 goldens, 13 sets of 50).
  test/codegen/loopsplit work_rare has the amd64 pattern (a multiply
  by a slot in the loop); it fails with `-loop_split`. x86 needs no
  split_scratch_ok: a spilled operand with no free scratch register
  borrows one (x86_scratch_b). Floats too (task #458): x86-64 has
  no callee saved vector register, so a Float live across any call had
  a slot for its whole life; a later call free loop adding into it ran
  a load, an add and a store through the slot on every iteration. Split,
  it stays in a register: the 30M iteration accumulate loop of the
  zipf ablation program took 87 to 101 ms unsplit and 27 to 34 ms split
  on the linux/amd64 host (7 runs each, load 10;
  test/codegen/loopsplit facc). Not done: the same rule on arm64, where
  a name spilled on both sides costs a load and a store at each edge.
- Landing pads still read their live ins in one location, so values
  live into a pad are never renamed; the call blocks of a loop stay
  outside the split part, the loop's other blocks are split.
- x86-64 (task #1927, 2026-12-10): a split allocates the whole function
  again, and with five callee saved registers the rest of the function
  can come out worse: prelude list_sort[netip.Addr] kept insertion
  sort's index and an element word in slots in a loop it did not split
  (its Addr compare calls memcmp), 6.1M more instructions (1.5%) for 20
  sorts of 20,000 Addrs (callgrind, linux/amd64). On x86-64 a split is
  kept only when the blocks away from the split loops (not the loops, not
  the blocks on their edges, not the edge blocks) cost no more in stack
  slot operands, weighted by loop depth, than in the first allocation
  (loopsplit.xo x86_alloc_cost). The neighbors are left out because the
  depth weights give a loop's rare call path its hot path's weight
  (codegen loopsplit work_rare). arm64 is unchanged (its 10 callee saved
  registers: list_sort's count does not move there).

## Alternatives

- Split every inner loop: more moves than reloads saved (+0.24%).
- Real live range splitting in the allocator (second chance binpacking
  or splitting at spill time): the right long term fix, much larger.
- Raise the size cap: the bigger functions' second allocation dominated
  the build's longest function.
