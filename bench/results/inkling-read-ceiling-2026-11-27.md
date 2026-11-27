# The read's ceiling by operand type: matmul2d on Inkling 2 Mini's shapes, Xo's forms and mlx-lm's kernels (2026-11-27)

Task #1040 (owner, 2026-11-27, xw decision #496: ceiling first). The Xo Inkling engine reads a prompt 2.7 to
2.9 times slower than mlx-lm ([inkling-gap-2026-11-26.md](inkling-gap-2026-11-26.md)); 62% of its read is the
experts' and the dense products, all by MetalPerformancePrimitives' matmul2d. The question: can exact float32
reach mlx-lm's read, and what is each form's gap?

First looks: one process each on the Mac Studio (Apple M5 Ultra), nothing else of ours running, not rows of a reserved
window. Rates are multiply-adds a second in units of 1e12, from the GPU's own span of one run (the median of 7
after one not counted). The products: c [M, N] (float32) = a [M, K] times the rows of w [N, K], at the 16,468-token
read's batch (1,024 positions, 8 experts each: 8,192 rows).

## Xo: `metal mmbench` (examples/llm/metal/mmbench.xo; no model, buffers filled on the GPU)

Three forms. `dev`: both operands device tensors, tiles of 32 by 64 (the dense products' kernel ikmmx).
`tg16`: a 64 by 64 tile of w copied into threadgroup memory every 64 of K and the sums held in the op's
destination registers, tiles of 16 rows (the experts' kernel ikxqf, without its decode). `tg64`: the same with
tiles of 64 rows. "reduced" is matmul2d's reduced-precision flag (decision 0287's question for these
kernels; Xo's default is exact).


experts in (8,192 x 2,304 by 2,304):

| form | a | w | exact | reduced |
|---|---|---|---|---|
| dev | float | float | 11.9 | 19.2 |
| dev | float | half | 12.3 | 17.6 |
| dev | float | bfloat | 12.3 | 17.4 |
| dev | half | half | 24.3 | 25.3 |
| dev | bfloat | bfloat | 24.8 | 25.0 |
| tg16 | float | float | 5.5 | 6.5 |
| tg16 | float | half | 6.3 | 7.5 |
| tg16 | float | bfloat | 6.3 | 7.5 |
| tg16 | half | half | 7.7 | 7.7 |
| tg16 | bfloat | bfloat | 7.7 | 7.7 |
| tg64 | float | float | 10.0 | 17.4 |
| tg64 | float | half | 10.5 | 19.4 |
| tg64 | float | bfloat | 10.5 | 19.6 |
| tg64 | half | half | 21.6 | 21.3 |
| tg64 | bfloat | bfloat | 21.3 | 21.1 |

experts out (8,192 x 1,152 by 2,304):

| form | a | w | exact | reduced |
|---|---|---|---|---|
| dev | float | float | 12.1 | 20.3 |
| dev | float | half | 12.5 | 25.1 |
| dev | float | bfloat | 12.5 | 25.1 |
| dev | half | half | 26.1 | 26.1 |
| dev | bfloat | bfloat | 26.1 | 26.1 |
| tg16 | float | float | 5.5 | 6.5 |
| tg16 | float | half | 6.3 | 7.5 |
| tg16 | float | bfloat | 6.3 | 7.5 |
| tg16 | half | half | 7.6 | 7.6 |
| tg16 | bfloat | bfloat | 7.6 | 7.6 |
| tg64 | float | float | 10.0 | 17.7 |
| tg64 | float | half | 10.6 | 20.5 |
| tg64 | float | bfloat | 10.6 | 20.5 |
| tg64 | half | half | 21.7 | 21.7 |
| tg64 | bfloat | bfloat | 21.7 | 21.7 |

dense (1,024 x 2,304 by 2,304):

| form | a | w | exact | reduced |
|---|---|---|---|---|
| dev | float | float | 10.3 | 16.8 |
| dev | float | half | 11.2 | 22.0 |
| dev | float | bfloat | 11.3 | 22.1 |
| dev | half | half | 23.4 | 23.3 |
| dev | bfloat | bfloat | 23.4 | 23.7 |
| tg16 | float | float | 5.2 | 6.1 |
| tg16 | float | half | 6.1 | 7.2 |
| tg16 | float | bfloat | 6.1 | 7.3 |
| tg16 | half | half | 7.4 | 7.4 |
| tg16 | bfloat | bfloat | 7.4 | 7.4 |
| tg64 | float | float | 8.0 | 14.1 |
| tg64 | float | half | 8.7 | 16.6 |
| tg64 | float | bfloat | 8.6 | 16.8 |
| tg64 | half | half | 17.5 | 17.6 |
| tg64 | bfloat | bfloat | 17.6 | 17.5 |

The same product's first value by operand type (experts in, `dev`): float exact 575.2808837890625, float reduced 574.9273071289062, half 575.2944946289062, bfloat 575.2171020507812: the reduced flag
moves a float32 product in its 4th digit, as 16 bit operands do.

## Tile height (a second run with tiles of 32 and 48 rows; experts in, the `tg` form)

| tile rows | float32 exact, us a run | 1e12 a second | us a tile | half both sides, us a run | 1e12 a second | us a tile |
|---|---|---|---|---|---|---|
| 16 | 7,935 | 5.5 | 15.5 | 5,648 | 7.7 | 11.0 |
| 32 | 5,367 | 8.1 | 21.0 | 3,194 | 13.6 | 12.5 |
| 48 | 4,622 | 9.4 | 27.2 | 2,638 | 16.4 | 15.5 |
| 64 | 4,358 | 10.0 | 34.0 | 2,003 | 21.7 | 15.6 |

A run covers 8,192 rows (8,160 at tiles of 48: whole tiles only). A tile of 16 rows costs 15.5 us and one of 64
rows 34.0, so an expert's rows are cheapest in the tallest tile they fill: two units of 16 rows as one tile of
32 (21.0 us against 31.0), three as one tile of 48 (27.2 against 46.5, or 34.0 for a tile of 64 padded with
empty rows).

## Device operands at tiles of 64 rows (a third run; `dev64` against `dev`'s 32 rows)

| shape | float32 exact, 32 rows | 64 rows | float32 reduced, 32 rows | 64 rows | half, 32 rows | 64 rows |
|---|---|---|---|---|---|---|
| experts in | 9.2 | 12.5 | 16.3 | 18.3 | 16.7 | 30.4 |
| experts out | 12.1 | 12.5 | 20.6 | 23.3 | 26.1 | 50.3 |
| dense | 10.2 | 10.8 | 16.6 | 24.4 | 23.4 | 42.5 |

In exact float32 the taller tile gives little with device operands (the dense shape 5%; on the model ikmmx64
took 2.0% off the 16,468-token read and ikattvmd64 1.7%, bytes unchanged). In half it is the largest step in
this file: 23 to 42 at the dense shape, 26 to 50 at the experts' second product.

## mlx-lm: its own kernels on the real model's layers (mlx-lm PR 2086, the 4 bit MLX build)

`mx.gather_qmm` through the model's expert layers with rows sorted by expert, as the model calls it, the unpack
of the weights included; `mx.quantized_matmul` through a dense layer; `mx.matmul` on plain operands. Best of 15
evals after 3 (an eval carries MLX's own dispatch, so short products read low).

| product | input type | best, us | 1e12 a second |
|---|---|---|---|
| gather_qmm down_proj [8192 x 1152] by 2304 | float32 | 1248 | 17.4 |
| gather_qmm down_proj [8192 x 1152] by 2304 | float16 | 1015 | 21.4 |
| gather_qmm down_proj [8192 x 1152] by 2304 | bfloat16 | 1025 | 21.2 |
| gather_qmm gate_up_proj [8192 x 2304] by 2304 | float32 | 2466 | 17.6 |
| gather_qmm gate_up_proj [8192 x 2304] by 2304 | float16 | 1870 | 23.3 |
| gather_qmm gate_up_proj [8192 x 2304] by 2304 | bfloat16 | 1857 | 23.4 |
| quantized_matmul gate_proj [1024 x 2304] by 3072, bits 4 | float32 | 414 | 17.5 |
| quantized_matmul gate_proj [1024 x 2304] by 3072, bits 4 | float16 | 425 | 17.1 |
| quantized_matmul gate_proj [1024 x 2304] by 3072, bits 4 | bfloat16 | 307 | 23.6 |
| matmul [8192 x 2304] by 2304 | float32 | 1343 | 32.4 |
| matmul [8192 x 2304] by 2304 | float16 | 1018 | 42.7 |
| matmul [8192 x 2304] by 2304 | bfloat16 | 1027 | 42.3 |
| matmul [8192 x 1152] by 2304 | float32 | 730 | 29.8 |
| matmul [8192 x 1152] by 2304 | float16 | 578 | 37.6 |
| matmul [8192 x 1152] by 2304 | bfloat16 | 583 | 37.3 |
| matmul [1024 x 2304] by 2304 | float32 | 323 | 16.8 |
| matmul [1024 x 2304] by 2304 | float16 | 540 | 10.1 |
| matmul [1024 x 2304] by 2304 | bfloat16 | 414 | 13.1 |

## The Xo engine's own kernels in the model (XO_INK_KPROF=2, the 16,468-token read)

| kernel | what | 1e12 a second | source |
|---|---|---|---|
| ikxqf | the floating point experts, float32, tiles of 16 slots | 6.8 | 6.77 s for 4.6e13 multiply-adds, main 80ca0f04d3 |
| ikxqfh | the same with half operands (`XO_INK_XH`) | 10.7 | 4.29 s, main 3d87b0281f, a batch of 512 |

## What it says

- Exact float32 cannot reach mlx-lm. matmul2d's exact float32 rate tops out at 10 to 12; mlx-lm's expert
  product runs at 17.6 with float32 inputs and 23.3 with 16 bit ones.
- mlx-lm's rate with float32 inputs (17.6) is Xo's float32 rate with the reduced-precision flag at tiles of 64
  rows (17.4). Its kernels set that flag and unpack weights to a 16 bit type
  (~/xo-lead/notes/xo-ai/mlx-qmm-notes.md has the source lines); llama.cpp's do the same with half.
- bfloat and half run at the same rate. A float32 left operand with a 16 bit right one gains nothing in exact
  mode (12.3 against 11.9, `dev`): the fast path needs both operands in 16 bits, or the flag.
- In exact float32 the tile's row count is the lever left: the `tg` form goes from 5.5 at tiles of 16 rows to
  10.0 at tiles of 64, since the weight tile is brought in once for 64 rows where it was once for 16. The
  engine's experts use tiles of 16 slots. Tiles of 64 slots keep the bits when K stays in steps of 64 in the
  same op; an expert has about 64 users in a batch of 1,024 positions, so the last partial tile is the open
  cost. Not yet run in the model.

## Not shown

No model run of the Xo engine is in this file; the bench's `tg` forms copy an already unpacked tile, so the
engine's decode of 4 bit codes is not in their times. The MLX build's experts are stored as 8 bit `mxfp8`
codes where Xo's oQ4e build has 4 bit ones: the products are the same size, the unpack differs. One run of
each; no spread.

## Source

`~/xo-ai/mmb/run1.txt` (`mmb1mg mmbench`, examples/llm/metal/mmbench.xo before its tiles of 32 and 48 rows, 07:24),
`~/xo-ai/mmb/run2.txt` (`mmb3mg mmbench`, 6c5462348b, 07:37) for the tile heights, `~/xo-ai/mmb/run3.txt`
(`mmb4mg mmbench`, with the `dev64` form, 13:02) for the device operands at 64 rows,
`~/xo-ai/mmb/mlxkern1.log` and `mlxkern2.log` (`mlxkern.py` through bench/qwen-lowbit/guard.sh, 07:25),
`~/xo-ai/ink1001/run-rp18-16k.txt` and `run-rp16-16k-xh31.txt` for the engine's kernels.
