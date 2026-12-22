# A deferred change to a `var` parameter was lost on `return`

Observed 2026-12-21, fixed the same day (progen.Aggregate seed 40).

Symptom: a function whose deferred code changes a `var` parameter or
receiver handed the caller the value from before that code ran when it
left by `return`, `?` or `?? return`. Leaving by the end of the body was
right. Every backend printed the same wrong output, so no comparison of
backends showed it, since the first SSA builder (6177a68fad, 2026-10-10).

Cause: `Builder.ret_at` (compiler/ssa/build.xo) read the `var` parameters
into the Return's operands, then lowered the deferred code (`exit_to`).
At the end of a body the block has run its deferred code before `ret_at`.

Fix: `ret_at` lowers the deferred code first. The returned value is still
evaluated before it. Golden: `defer_var_param_return`.

How to avoid: differential tests need an oracle outside the compiler for
the front end and the SSA builder (a model, or Go's answer), not only a
second backend.
