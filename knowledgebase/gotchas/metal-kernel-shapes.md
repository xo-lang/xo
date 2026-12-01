# Metal compute kernels: what a run costs, and four shapes that look faster and are not

Status: Observed (xo-lang/llm:engine/metal, 2026-11-21 to 2026-11-23; Apple silicon, Metal compute through `use c`)

## Symptom

A kernel that reads no weights takes 10 to 23 microseconds a run, a
token of Gemma 4 26B spends 13% of its time in one such kernel, and
changes that reduce the work on paper (more rows a SIMD group, one
kernel in place of four, weights held in memory) make generation
slower.

## Cause

Measured with the GPU's own stamps (`XO_METAL_PROF=1`: a compute pass a
run, a counter sample at each pass boundary; `metalgen moetimes` and
`gmarginal`):

- A run costs a floor of about 5 microseconds, then its weights at the
  memory's rate (400 to 650 MB a millisecond for a layer's product, 940
  for the 369 MB head).
- A thread's loads cost about 25 to 35 ns each, one after another, and
  a run takes its longest thread's time however many SIMD groups run
  beside it. A norm made again in every SIMD group (22 loads a lane for
  2,816 values, three norms in one kernel) is why a kernel with no
  weights took 23 microseconds.
- A threadgroup is not spread over the GPU as a grid of SIMD groups is.
  One norm in a threadgroup of 1,024 is cheap; a product in it is not.
- Leaving a kernel out, or running it twice, to find its cost points at
  the wrong kernels: runs overlap their neighbours.

## Fix

- Make a norm once: a threadgroup of 1,024 where each thread takes a
  few values and the sums cross the group through threadgroup memory
  (`xfin1`, `xnr1`, `gnr1`, `gpa1`, `gpl1`), or a SIMD group a vector
  (`xqkvn1`). Gemma 4 26B went from 183 to 185 tokens a second to 220
  to 222, and E4B from 164 to 166 to 186 to 188.
- Merge runs whose work is independent into one grid; do not chain
  dependent steps in one threadgroup.
- Measure with the stamps before changing a kernel.

Shapes that lost, each measured:

- More rows a SIMD group in a product (2, 4 or 8 for 1): slower at
  every count, since each lane's chain grows.
- Four dependent small runs as one threadgroup kernel: 76 to 106
  microseconds against 28 for the four.
- `mlock` of the mapped weights: generation 240 to 168 tokens a second,
  and the first use's second only moves into load.
- Reading the mapped weights ahead on other threads, or binding them
  from several threads, before the first prompt: no gain or slower.

`metalgen kcheck` compiles every kernel of every source variant with no
model: a kernel that only one setting reaches otherwise fails when a
model loads with that setting.
