# ink prefill NAX attention: the output gate is part of the kernel

Status: Observed (2026-11-28, task #1050)

Symptom: a new prefill attention kernel (`iknax`) gave KL 1.57 against bf16 and a wrong top token from step 0, though the attention itself matched a host reference.

Cause: the engine's attention kernels (`ikattfn*`) do not store the raw attention. They store `(o / l) / (1 + exp(-g))` with `g = proj + (sb0 + row) * pw + p[13] + head * 128 + fn`, the sigmoid output gate. A kernel that writes only the attention is silently wrong.

Fix: `iknax` fuses the gate into the store (`store_gated`, the `G`/`gld` arguments of `attention_nax_bdv`). When adding an attention kernel, compare against the default kernel's output buffer `m.ho`, not against a host softmax.
