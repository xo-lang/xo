# An SSA pass that moves a value must not move one that can fault

Status: Observed (2026-12-02, xo-lang-1, task #395).

Symptom: a compiler change passed the codegen corpus and golden asm, but
the scorecard's build of compiler/xo with the new xo failed:
"the inlined arm64 module does not verify (... arm64.G.tail_call: b24:
v88 can fault while v6.10 is held 1 times (no landing releases it));
failing the build (XO_INLINE_STRICT=1)".

Cause: ssa sink_jump_args moved each pure value used only by its block's
jump to just before that jump. A checked `i + 1` (an overflow fault) is
pure for cse but can fault; moved after a retain of a List element, its
fault leaves the function with the count held, and decision 0085 says
nothing may be held at a fault without a landing. Only programs with
that shape (a counted element read and a checked add on the back edge)
hit it, and the corpus had none; compiler/xo did.

Fix: a pass that moves or merges values checks `value_self_faults(f, x)`
(ssa passes.xo) and leaves a faulting value where it is.
test/codegen/sinkfault holds the shape. Before pushing an SSA pass that
moves values, build compiler/xo with the new xo and XO_INLINE_STRICT=1
(`XO_INLINE_STRICT=1 bin/xo build -o OUT ./compiler/xo` under heavy.sh):
the stage 2 build is the largest program the verifier sees.
