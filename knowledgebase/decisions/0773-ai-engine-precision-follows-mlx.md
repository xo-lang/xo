# 0773: The AI example engine's default precision follows mlx-lm's method

Status: Accepted (owner, 2026-11-27, xw #501)

Moved 2026-11-30: the AI code this decision names lives in the private repository xo-lang/llm (task #1055, xw decision #516); its paths are written xo-lang/llm:PATH. The decision stays in xo.

## Context

The Inkling engine in xo-lang/llm:engine/metal computed everything in exact float32. It generates faster than
mlx-lm and llama.cpp at every context length measured, and read a prompt 2.4 to 2.9 times slower than mlx-lm
(bench/results/inkling-gap-2026-11-26.md). Task #1040 measured why
(bench/results/inkling-read-ceiling-2026-11-27.md): the read's time is products by MetalPerformancePrimitives'
matmul2d, which tops out at 10 to 12e12 multiply-adds a second in exact float32 on this GPU, while mlx-lm's own
kernels run at 17.6 to 23.3e12 because they set the primitive's reduced-precision flag and hand it 16 bit
operands; llama.cpp's kernels do the same. No kernel shape in exact float32 reaches that rate.

On the model (bench/results/inkling-precision-2026-11-27.md): the flag in the dense and expert products takes
28% off the read at 16,468 tokens (12,960 to 9,283 ms) and 20% at 65,788, generation unchanged; on a
20,256-token text perplexity goes from 9.6866 to 9.7391, the mean KL to the float32 distribution is 3.1e-3
nats, and the most likely next token is the same at 241 of 256 positions.

Decision 0287 keeps Xo's own floating point strict (no fused multiply-add, no fast math, Go's results bit for
bit). That decision is about the language, the compiler and std.

## Decision

The AI example engine's default precision follows mlx-lm's method: matmul2d's reduced-precision flag on
float32 operands in a batch's dense products and expert products (`XO_INK_MM=2` and `XO_INK_XMM=2`, the
defaults). Exact float32, the engine as it was, stays as an opt-in for testing: `XO_INK_MM=1 XO_INK_XMM=1`.
The aim is to match mlx-lm first and then to beat it; half operands (`XO_INK_XH`), half caches
(`XO_INK_KVH`) and anything beyond mlx-lm's own setting stay measurement switches, off, until the owner
decides on them.

Decision 0287 is unchanged and stays the rule for the language, the compiler and std: this decision is scoped
to the example engine's GPU kernels, where the comparison is with engines that compute this way.

Extended the same day (owner, xw #504 to #506: replicate mlx-lm's read by its own methods): the default
also takes mlx-lm's operand type and read step. A batch's expert, dense and gate products run with 16 bit
operands, bfloat (the type of mlx-lm's stream and of its weight tiles; `XO_INK_XH=15` with bfloat is the
default, `XO_INK_XH16=half` gives IEEE half, `XO_INK_XH=0` float32 operands with the flag), and the prompt is
read 2,048 positions a batch, mlx-lm's own step (`XO_INK_BX=1024` gives the batch of before). The exact
opt-in is unchanged: `XO_INK_MM=1 XO_INK_XMM=1` is float32 throughout.

And its attention (the lead, 2026-11-27, under the same direction): a batch's attention runs as mlx-lm's
one-pass kernel by default (`XO_INK_FUSE` 37129256847; Lang 1's port, 40b1b2706f), half operands inside and
float32 sums. The exact opt-in keeps the chain of float32 kernels (2769518479).

And its cache storage (the lead's ruling, 2026-11-27, under the same direction; the plan's step D): the key
and value caches are held as bfloat16, mlx-lm's own type (`XO_INK_KVH=3`, the default in the default
precision; task #1045). xw decision #489 (float16 caches are measured, then the owner decides) still holds
for IEEE half caches, which stay a measurement switch (`XO_INK_KVH=1`); it is superseded for mlx-lm's own
storage by xw #506. The rule for the flip was fixed before the second measurement: task #1016's answer set
run twice with each setting, bfloat16 the default unless its misses exceeded float32's with a one-sided
Fisher exact p under 0.10; they were 6 and 2 of 360, p 0.14. The exact opt-in keeps float32 caches.

## Consequences

- The engine's output is no longer bit for bit that of the float32 reference (xo-lang/llm:engine/inkref) in a
  batched read. Checks that compare bytes (a new kernel against the one it replaces, a batched read against
  a token at a time) run with the exact opt-in; the kernels' unit tests compile the exact source.
- One token at a time (generation) does not use these kernels: its speed is unchanged. The tokens generated
  after a batched read can differ from the exact engine's, since the read's states differ in their last digits
  (24 of 24 tokens the same after a 5,113-token prompt, the first 10 of 24 after a 16,468-token one).
- A change to these kernels is checked in both precisions: bytes under the exact opt-in, and the read's time
  and the teacher-forced measure under the default.
- Results from before this decision were measured in exact float32; the results files say which default a
  table was measured with.

## Alternatives

- Stay exact (the default until now): the read stays 2.4 to 2.6 times behind mlx-lm, since the gap is the
  precision and not the kernels' shape.
- (Chosen later the same day as 16 bit bfloat operands, with the flag; see the Decision's extension.) Half operands instead of the flag: the same speed on the model at tiles of 16 slots and a little closer to
  float32 (perplexity 9.7189, 245 of 256), faster once the half kernels run in tiles of 64 (7,447 ms at 16,468
  tokens in a first look). Not chosen as the default now: the owner's aim is mlx-lm's own method first; it is
  the candidate for the step after.
- The flag and half operands together: no faster than either and no closer.
