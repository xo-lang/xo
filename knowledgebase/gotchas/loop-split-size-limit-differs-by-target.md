# A size limit on an optimization can split one program by target

Status: Observed (2026-12-05, task #1534)

## Symptom

bench/perf/region, float16, safetensors, aesmodes/block and strconv/atoi
ran at about Go's speed on the Mac and 1.2 to 4.2 times Go's on linux/arm64
host 1, from the same source and the same arm64 backend. region's setup (a
64 MB BytesBuilder fill) took 193.5 ms on host 1 against Go's 47; on the
Mac Xo and Go were equal.

## Cause

loop_split (compiler/arm64/loopsplit.xo) gives an inner loop without calls
its own register names, so a value that had a stack slot for the whole
function can sit in a register inside the loop. A function over
`SPLIT_MAX_INSTS` instructions (hot blocks, before allocation) is skipped.
region's main was just under the limit for darwin and just over it for
linux/arm64 (its final code: 4404 instructions for darwin, 4434 for
linux; why linux's is longer was not traced), so on linux the fill loop loaded and stored
the builder's length through `[sp, #N]` after every `strb`. The loop then
waits on a store and reload each iteration.

`xo asm --targets=linux/arm64 --fn=main.run DIR` against plain `xo asm`
showed it: darwin's loop held the length in a register (and had edge
blocks from the split), linux's reloaded it.

## Fix

`SPLIT_MAX_INSTS` 2000 to 3000 (task #1534): region on host 1 193.5 ms to
49.6 (ab-host, B/A 0.256), xo's self build within noise (B/A 1.012,
0.994 to 1.039). test/codegen/fillsplit holds the linux loop to no reload
after its store.

## How to avoid

A Linux-only (or darwin-only) speed gap in code that is not
platform-specific: compare `xo asm` for both targets before profiling the
library. A limit counted in instructions can sit between two targets'
sizes of the same function.
