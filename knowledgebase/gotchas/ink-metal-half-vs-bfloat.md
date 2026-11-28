# An Ink kernel for 16 bit activations is compiled with the wrong IKH16

Status: Observed (2026-11-28, task #1051; the same mix-up in ikkvq the night before)

Symptom: a new kernel passes its unit test (which compiles everything with one `#define IKH16 bfloat`) and a short
run, but the real model's logits are wrong: ikxqfn read 20,256 tokens at KL 0.86 (perplexity 20.4 against 9.69) with
the first 100 greedy tokens equal for only 2.

Cause: `ink_src()` is half. The 16 bit path (`half16(bfloat)` in ink.xo) compiles its kernels with
`#define IKH16 bfloat` prepended and fills the fields there; the Ink literal's own `mk_kernel(src, ...)` compiles the
float32 build's half source. A kernel that reads what `ikxgathh` wrote (bfloat) but was compiled in the literal only reads
bfloat bits as half. The kernel call checker (XO1525) wants the field set in the literal, so the line has to stay there, and
the override in `half16()` is easy to forget.

Fix: every kernel that touches ikxgathh's output, the activations or the 16 bit weights is also assigned in `half16()` with
`bs`. The test "ikxqfn and ikxactn are compiled with the define of ikxgathh in half16" (ink_test.xo) fails when the line is
missing for ikxqfn, ikxactn, ikxqfh or ikxacth; add a new kernel's name to its list. The unit tests cannot see this: they
compile all kernels with the one define. The check that does is the teacher-forced KL against the default's logits
(speed1005/kl1051.sh) before any new 16 bit kernel becomes a default.
