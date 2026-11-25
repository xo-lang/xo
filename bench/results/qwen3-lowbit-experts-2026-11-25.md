# Low bit experts for the Qwen3 mixture of experts models (2026-11-25, tasks #934 and #936)

The question: with a pool smaller than the model (examples/llm/metal, qwen.xo), can an expert held at fewer bits
stand in for one that is not in memory, or replace it, and what does it cost. Mac Studio (M5 Ultra, 96 GB).
Scripts: bench/qwen-lowbit. Earlier results: qwen3-moe-by-need-2026-11-24.md.

## Result

Qwen3-235B-A22B with Unsloth's UD-Q2_K_XL experts (llama.cpp K-quants made from the full precision weights: every
layer's gate and up matrices Q2_K, its down matrix Q3_K in 86 layers and Q4_K in 8; 83.1 GB of experts for the MLX 4
bit model's 129 GB), read from the GGUF by new kernels (`XO_QWEN_GGUF`), the dense weights still the MLX 4 bit model's:

| the 235B, by need from a pool | 4 bit MLX experts | UD-Q2_K_XL experts |
|---|---|---|
| tokens a second, exact picks, 60 GB pool | 14.1 (q178) | 25.3 to 26.6 (q232) |
| tokens a second, soft picks over 0.3, 60 GB pool | 26.6 (q178) | 34.4 to 36.5 (q232) |
| tokens a second at a 48 GB pool, exact and soft | not run | 18.9 to 19.7 and 31.4 to 31.6 (q234) |
| perplexity, exact picks (below) | 11.625 (q229) | 11.892 (q232, q234) |
| perplexity, soft picks over 0.3 | 11.573 (q229) | 11.973 (q232), 11.921 (q234) |
| experts the 60 GB pool holds | 6,030 of 12,032 | 8,205 |
| experts read in a token, exact picks | 28.5 | 5.4 to 8.1 |
| a 2,008 token prompt | 12.8 s (48 GB pool, q179) | 4.4 s (60 GB, q232) |

Perplexity is over 1,000 tokens of this repository's spec/core.md after its first 40 (the forced run now prints it:
`forced: N of M picks agree; perplexity X`), one document: a difference of a percent is not a finding. After the
2,008 token prompt the tokens come at 17.0 to 17.5 a second exact and 27.9 with soft picks (that text's picks are
spread wider: 18 to 22 experts read in a token).

## What was measured on the way

Token agreement with the 4 bit model's own output (the forced run's count) favours whatever is made from those 4 bit
weights and was the wrong measure for a GGUF made from the full precision weights: Unsloth's UD-Q3_K_XL scored 183 of
200 by it (q228) and 2.7% over the 4 bit model's perplexity (q229).

Perplexity of the 235B, the low bit experts refitted into the 4 bit layout so that the unchanged engine ran them
(a floor for them), 60 GB pool:

| experts | exact picks | soft picks over 0.3 |
|---|---|---|
| MLX 4 bit | 11.625 | 11.573 |
| Unsloth UD-Q3_K_XL (Q3_K, a few layers Q4_K) | 11.940 | 11.849 |
| Unsloth UD-Q2_K_XL | 12.008 | 12.079 (q231) |
| 2 bits fitted from the 4 bit values (requant.py, a range a group of 64) | 14.354 (q230) | not run |

Soft picks over 0.3 cost nothing that this measure sees.

Agreement counts, kept for the comparisons within one family (of 200 tokens after the essay prompt unless said):

- The 30B coder, experts refitted from its 4 bit values, the share picked most in another run kept at 4 bits (q213,
  q214; a short prompt and a 12,008 token prompt): 3 bit stand-ins 197 and 190 with a tenth kept, 199 and 195 with a
  fifth, 199 and 198 with three tenths; 2 bit 195 and 189, 191 and 188, 194 and 190 (193 and 192, 198 and 193 with a
  fitted range); soft picks from a pool of the same share 169 and 172, 184 and 186, 196 and 193, and over 0.3: 197 and
  197, 198 and 193, 199 and 199. The top bits of the 4 bit codes (after SliceMoE) are as good at 3 bits and worse at 2
  (q215). Over 1,000 tokens and three prompts every expert at 2 bits picks 974, 988 and 986 (q216).
- The 30B coder with its experts packed at 2 bits (pack2.py; kernels qwxmlp8n2, qwxdown82, qwxdeqh2): the same tokens
  as that copy in the 4 bit layout, mapped, from a full pool and from a pool of a third (q219, q223); 9.27 GiB on disk
  for 16.02, 181.5 tokens a second after a short prompt for 169.5 and 142.5 for 134.3 after 12,008 tokens.
- The 235B with every expert at 2 bits from its 4 bit values, packed, a 60 GB pool holding 10,666 of 12,032 (q225):
  39.7 to 41.0 tokens a second exact and 45.0 soft, a 2,008 token prompt in 2.7 s; 164 of 200 tokens agree, the
  essay's title reads "Lighthallows", and its perplexity is 23% over the 4 bit model's (the table). With the experts
  picked most kept at 4 bits: 174 with a fifth (63% of the picks), 187 with 35% (83%), 187 with half (94%) (q226).
  Every expert at 3 bits from the 4 bit values: 182, 183 with soft picks (q227). The 30B did not foretell the 235B.

Not kept: giving the pool the experts picked most after a prompt's batch (17.5 to 16.7 tokens a second exact, 27.9 to
26.5 soft, q233; the same with 4 bit experts, q169).

## Memory

The 235B runs are one at a time under a watchdog on free memory. With a 60 GB pool the job peaked at 66.0 GB (q232);
at 56 GB the stricter reading (the lower of memory_pressure's free share and vm_stat's free, inactive and speculative
pages) went to 14 GB and the watchdog stopped the runs (q233); at 48 GB the lowest was 17 GB and the peak 53.2 GB
(q234). The 2 bit files of the whole 235B from pack2.py were 71 GiB (the scales and biases a group of 64 are 13 of
them), too many to hold mapped.

## Others' work this follows

HOBBIT (arXiv 2411.01433: low precision versions of less important experts on a cache miss), SliceMoE (2512.12990),
EdgeMoE (2308.14352), MC-MoE (2410.06270), MoQE (2310.02410: expert weights bear 3 bits, 2 bits wanted training), and
flash-moe (github.com/Anemll/flash-moe: Unsloth's 3 bit GGUF experts beside MLX 4 bit dense weights for
Qwen3.5-397B-A17B; its README gives perplexity 3.64 at 4 bits, 3.81 with those, 5.71 at plain 2 bits).
