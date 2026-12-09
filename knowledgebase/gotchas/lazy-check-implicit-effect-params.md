# A call checked before its callee's body bound the callee's result effect

Observed and fixed 2026-12-06 (task #1614; exposed by task #1518,
fb1585c232).

Symptom: `xo build` of a program using azure v0.1.1 failed now and then
with XO0701 in runtime/bearer.xo: "this value's type has effects `fx`,
but the expected type `TokenCache[fx]` has `fx`". 5 of 16 concurrent
cold builds failed, 0 of 12 sequential ones; `xo check` passed. With
`XO_FE_SPEC=1` every build failed; with `XO_FE_SPEC_WAIT=1` none did.

Cause: `fn (p: BearerTokenPolicy) authorizer(...) -> Authorizer` leaves
out its result's effect argument, so the result holds an effect
variable that only the function's body binds. A call checked before that
body (handle_challenge's `f(req, resp, p.authorizer(req, ""))`) shared the
variable and bound it to the caller's receiver `fx`; the body, checked
after, then compared its own receiver's `fx` with the caller's. `xo check`
checks bodies in declaration order, where authorizer came first; a
dependency build checks a body lazily when the SSA builder reaches it
(decision 0517), and since task #1518 that check reports XO0701, so the
order the builder (and its speculative workers, under load) reached the
bodies decided. `xo check` fails the same way when the caller is declared
before the callee.

Fix: compiler/check effects.xo copy_open_evars: a call of a function
whose body is not checked yet gets its own copy of each open effect
variable of the result; settle_evar_copies joins the copies once the
body binds the callee's (before solve_effects, and in each lazy check).
Only functions whose effects their body decides get copies (not pub,
no `uses`, not std): a declared one's variable is bound by its use when
its body is not checked in the build, and copies left std/migrate's and
std/native/sql's calls pure (37 XO0701 in the first gate's checkall). A
body that leaves the variable open (std/native/sql's new_db, a `Db{...}`
with its pool None) lets the call decide it, as before: under
XO_BACKEND_CACHE=off, where std is checked from source, open_driver's
`new_db({}) with {pool: Some(p)}` otherwise failed (27 XO0701 in the
second gate; the default cache hid it on the Mac). Test: cmd/xo TestDepLazyImplicitEffects (the caller declared first;
`xo check` and builds with XO_FE_SPEC=1 and the default).

Avoid: an inference variable of a declaration is the declaration's, not
a call's; instantiate or copy it per use. To make a speculation-dependent
build failure deterministic, build with `XO_FE_SPEC=1` and with
`XO_FE_SPEC_WAIT=1`, and try `xo check` with the declarations reordered.

Again (task #1840, 2026-12-08, Observed): #1614's per-call copies broke
two shapes in released 0.60.0 (azure data/azappconfig, azidentity tests).
(1) The copy was bound at the call to its caller's own elided result
variable (`new_client(...) -> Client ! Str` returning
`Ok(client_with(...))`), which nothing decides: it read as pure against
the callee's `fx`. Settling now binds such a still-open variable to the
callee's effects. (2) The copy took the call's own effect argument, the
`fx` the substitution put in `gv_opts[fx]() -> Options[fx]`, so the
expected type `Options[sync]` reached the copy and not the call. Only
open variables of the callee's declared result, before substitution, are
copied now. Both reductions are in compiler/check/check_test.xo; each
needs the caller declared before the callee (the callee's body checked
later).
