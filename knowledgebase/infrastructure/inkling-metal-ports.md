# Inkling Metal engine: ported kernels and their licenses

Last verified: 2026-11-28

`examples/llm/metal/kernels/ink.metal` holds kernels ported or restructured from two outside projects. Each
kernel names its source where it stands; the file's head lists them and carries the notices.

| Kernel | Source | License | Header in ink.metal |
|---|---|---|---|
| ikxn_fp4, ikxn_e4m3 | mlx 0.32.5 fp4.h, fp8.h | MIT, Apple | file head, MIT notice |
| ikattfa, ikattfak | mlx-lm 0.32.3 inkling2 kernels.py | MIT, Apple | file head, MIT notice |
| ikattfn, ikattfnk | mlx 0.32.5 steel attention nax | MIT, Apple | notice above ikattfa |
| ikatp1, ikatp2 | mlx 0.32.0 sdpa_vector.h (sdpa_vector_2pass_1, _2) | MIT, Apple | file head, MIT notice |
| ikattfb, ikattfd3, ikattfm | oMLX patches/inkling2/fused.py (long_attention) | Apache 2.0, oMLX authors | file head, kernel comment |
| ikldt, ikldown, iklgates, iklout | oMLX kernels.py loop controller | Apache 2.0 | file head, kernel comment |
| ikpord, ikattvgp, ikattvgm | oMLX verify_attention structure (jundot/omlx at 633d6cf629) | Apache 2.0 | file head, kernel comment; no oMLX code copied |

The Apache notice in the file head names the copyright holder and the license URL (whether the oMLX
repository ships a NOTICE file is unverified). The kernels are rewritten in Xo's Metal for Xo's
buffers, not copied.

Defaults (task #1050, 2026-11-28): `XO_INK_FUSE` has bits 2^48, 2^53, 2^55 and 2^57 on. 2^51 (ikrouterp,
another order of the router's sums) stays a switch; the precision default is the owner's (xw #501). The
stacked answer set missed 4 of 360 against the old default's 6 (Fisher p 0.83); the logs are
`~/xo-lead/agents/l1128-ms6-cmd.log` and the counts script `p1128-fisher.py` under `~/xo-lead/notes/xo-lang-1/`.

Prefill attention (task #1050, 2026-11-28, xw #510): `XO_INK_NAX` defaults to 2, oMLX's banded NAX kernel (`iknax` in kernels/ink.metal: WN=2, BQ=32, 4,096 key passes, fp32 state between, gate fused) on every layer; 1 is sliding layers only, 0 the earlier `ikattfn*` kernels. KL vs f32 over 20,000 tokens 0.003198 (earlier default 0.003233). `iknaxprep` makes the bfloat queries and sinks; xo-ai's `qh`/`sk` writes in ikqkv/ikqkvk replace it in a follow-up.
