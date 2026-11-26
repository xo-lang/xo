# Where the GPU's time goes in a GLM-5.3-Flash token (task #995, 2026-11-26)

Maya-XS whole, pool 52,000 MB, 149 tokens generated, no other job on the Mac (12:36). Two profiles of the same
run shape; a profiled run is slower than a plain one (a GPU run a part, or counters a kernel), so read shares.

By part of a layer (`XO_G5_PROF=1`; 4,031 ms of GPU over the generation, 27 ms a token):

| part | ms | share |
|---|---|---|
| linear attention (25 layers) | 1,132 | 28% |
| sparse attention | 564 | 14% |
| router | 281 | 7% |
| experts, gate and up | 889 | 22% |
| experts, down | 646 | 16% |
| shared expert and the expand | 386 | 10% |
| the head | 133 | 3% |

By kernel (`XO_G5_KPROF=1`, the shim's counters): the GGUF dense matrix kernel (`g5gqlin`, 508 calls a token)
49%, the experts' two kernels 17% and 15%, the other 29 kernels 19% together. A trivial kernel costs 6 us a
call under the counters, so the number of kernel calls is not what costs.

Against what the memory allows (the GPU summed plain words at 690 GiB/s in an earlier measurement):

- The dense matrices: about 13 ms a token for 5.6 GB of packed weights, 1.6 times the time of just reading
  those bytes. Keeping them unpacked would triple the bytes and be slower, and take the room from the pool.
- The experts: about 10 ms a token for 2.1 GB (8 experts of 6.3 MB in 42 layers), 3.4 times the time of
  reading them: the low-bit codes' decoding is where time is left, up to 7 ms a token, and where three earlier
  kernel variants (a table lookup, half precision, wider groups) measured no better.

So there is no cheap cut in the GPU's own time with these files. What changes it is the weights' form: codes
that unpack cheaply (the MLX packed form of the 4 bit build decodes with shifts and masks, but its experts are
twice the size, which costs more in the pool than it saves here), or a model small enough to hold in memory in
such a form (bench/results/model-survey-2026-11-26.md).
