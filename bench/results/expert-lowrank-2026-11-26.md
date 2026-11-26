# Are GLM-5.3-Flash's experts low-rank? (task #991, 2026-11-26)

Question (owner, on Samsung's LittleBit, arXiv 2506.13771: weights as a low-rank product of two binary
matrices with learned scales, under 1 bit a weight after quantisation-aware training): can this engine learn
from it. A factorised form needs the matrices to be near low-rank, or training has to make up the whole
difference. This measures the first, with no training and no model run.

Method: `bench/qwen-lowbit/expert_lowrank.py MODEL_DIR` (numpy): 20 matrices of the MLX 4 bit build (layers
3, 11, 20, 28, 37; experts 3 and 77; gate 2,048 x 4,096 and down 4,096 x 2,048), dequantised as the reference
W. Relative error |W - W'| / |W| of the best rank r matrix (the floor of any rank r form), of a binary factor
form at rank r built as I read the paper's Dual-SVID initialisation (not checked against its code; one least
squares scale added), and of an affine quantiser at 2 bits and 1 bit a weight (min and max a group of 64), for r
at 0.1, 0.3, 0.5 and 1.0 bits a weight (r = bpw x m x n / (m + n)). The last row is a random Gaussian matrix.

| matrices | 0.1 bpw (r 137) | 0.3 bpw (r 410) | 0.5 bpw (r 683) | 1.0 bpw (r 1,365) | 2 bit affine | 1 bit affine |
|---|---|---|---|---|---|---|
| gate (10): best rank r | 0.899 | 0.739 | 0.600 | 0.302 | 0.435 | 1.612 |
| gate (10): binary factors | 0.960 | 0.904 | 0.861 | 0.796 | | |
| down (10): best rank r | 0.900 | 0.740 | 0.600 | 0.303 | 0.448 | 1.642 |
| down (10): binary factors | 0.961 | 0.904 | 0.861 | 0.796 | | |
| random Gaussian: best rank r | 0.911 | 0.756 | 0.616 | 0.314 | 0.450 | 1.654 |
| random Gaussian: binary factors | 0.965 | 0.909 | 0.865 | 0.796 | | |

(The 20 matrices differ from their means by under 0.015 in every column.)

Result: no. The experts' spectra are those of a random matrix to within 3%: at half a bit a weight even the
best real valued rank 683 matrix keeps 64% of the energy (error 0.60) where a random matrix keeps 62%, and the
untrained binary factor form is at an error of 0.86, twice the 2 bit quantiser's 0.44. There is no low-rank
structure in these experts for a factorised form to start from, so everything such a form reached would have
to come from training the whole model with it (the paper's quantisation-aware training with distillation on
7B and 13B dense models), which is not a job for this machine and has no result for a mixture-of-experts model
of this size.

Caveats: the reference is the 4 bit build (its own quantisation error, about 0.1, is in W and is itself
random); weight error is not model quality, and the paper's point is that training recovers what the
initialisation loses. What this does settle is that the cheap forms (a truncated SVD, a factorisation fitted
an expert at a time to its weights) have nothing to find.

What is left: an expert fitted on its inputs' statistics, not its weights (the experts see inputs from a
narrow part of the space, where a low-rank map may do: needs activations recorded from runs), and the
mixed-precision allocation papers (bench/results/glm5-hybrid-2026-11-26.md), which need no training.
