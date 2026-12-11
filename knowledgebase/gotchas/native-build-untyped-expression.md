# A body reaches the native build with an expression the checker never typed

Observed: 2026-12-11 (task #1973), once, not reproduced.

## Symptom

`xo build` of bench/perf/grapheme (a tree where std/grapheme was not yet
in std/merged.txt) faulted in the SSA builder:

    fault: index 0 out of range for List of length 0 at ssa/expr.xo:292:32
    Builder.expr_at <- stmt_body (a return) <- if <- if <- body_of
    <- run_job_fe <- build_program_fe <- fe_cached_build

The body was std/grapheme's `rules`, a `return (state, bool, rule)` in
nested `if`s. Its tuple literal had no recorded type, so `nat_of` gave a
type with no elements. `xo check` of the same tree printed only the
expected XO1201 (grapheme.clusters, grapheme.count).

## Cause

Not established. The fault was on a front end cache miss (run_job_fe ->
run_job0), so no cache entry was replayed. The checker had no record of
the tuple: `nat_at` and `type_at` both missed its key (file, offset,
length, kind). The likeliest route is a body that the module check cache
(XO_CHK_CACHE=auto) took as checked, lowered from source without a check
that recorded its types. A `xo test --std-module=grapheme` ran a minute
before and may have written that module's check entry. The same files, the
same xo (key 6e54c0ce37c0084d), the same command order, and cold and warm
caches did not bring it back: it needed the user cache's contents at the
time, which are gone.

## Fix

The builder no longer faults on it. `Builder.untyped` (ssa/build.xo):

- reports XO1202 at the expression (an internal compiler error with a
  position);
- leaves the function unbuilt;
- sends a module the check cache skipped to the driver's full recheck
  (`skip_src`).

Since the cause is unknown, the guard covers every kind the checker
always types (expr_at's `typed_kind`). They are tuples, lists, maps, sets,
struct literals, unary and binary operators, calls, index, `?`, `if` and
`match`. A probe over compiler/xo and std's json, grpc, regexp, sql and
yaml tests (XO_FE_CACHE=off, 2026-12-11) found expressions lowered with no
record only among names, literals, parentheses and selectors. On a front
end cache miss, the message names the body's cache key (closure: its
function). Before the guard, a planted call or struct literal with no
record built silently with the unit type, a miscompile rather than a
fault.

compiler/ssa/untyped_test.xo plants the state by dropping the checker's
records of one tuple. Next time, keep the user cache
(`~/Library/Caches/xo`) before rebuilding: the chk/ and fe/ entries named
by the build's keys are what tell how the body skipped its check.

Exception (task #1986, 2026-12-11): a std declaration file's default
argument (`salt_len: Int = -1` in std/crypto.xo) is not checked as a
body and has no checker records; the guard stands aside while
`foreign_value` lowers it (Builder.foreign). 2d99fe93f6 broke the xcrypto
corpus on arm64 before this.
