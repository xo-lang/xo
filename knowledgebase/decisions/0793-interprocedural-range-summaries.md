# 0793: interprocedural range summaries for the native range analysis

Status: Proposed 2026-12-07 (xo-lang-1, task #1653 stage 2)

## Context

The native range analysis (compiler/arm64/ranges.xo; branch-aware since
task #1653 stage 1, e2707f0f06) is per function: an entry parameter's
interval is the whole Int range, and a call's result is bounded only by
retle's parameter relations. std's float formatting keeps checks LLVM
drops because num.layout (910 instructions, landing pads, one call site,
not inlined) knows nothing of nd = ndigits(dig), which is 1 to 18: a
guard standing in for that one fact takes layout's overflow checks 16 to
8 and its shift checks 6 to 2 on linux/arm64.

## Estimate (task #1653, 2026-12-07; xw decision #761's bar)

#761: build this if it removes at least 10% of the overflow checks left
after stage 1 across bench/perf, or 2% on an `xo bench --ab` row.

Measured with a scratch whole-program oracle (never landed): every
function generated once (or twice) to record each direct call's Int
argument intervals, unioned per callee and argument, and each function's
returned intervals, then used for entry parameters and call results in
the real generation. Address-taken functions, main and exports got no
parameter interval. A whole-program build is a closed world, so this is
an upper bound for the private-functions-only rule above; the second
round can be generous on recursive cycles.

bench/perf, 189 programs, native linux/arm64 at 65aa0c8fa4, backend
cache off: overflow-fault call sites 416,557 without the oracle, 405,425
with one round (2.7% fewer), 402,352 with two (3.4%); shift checks
3,759, 3,158, 2,962. No program gained more than 4.5% (httpparse,
amqptest). On float_fmt, num.layout's single fact already landed as a
guard (51182e0b00: callgrind -1.9%, `--ab` within noise).

Result: 2.7% to 3.4%, about a third of the 10% bar; no `--ab` row would
reach 2%. Not built; this ADR stays Proposed.

### What LLVM's lead is made of

The 53.5% static gap (native 408,792 checks against LLVM's 189,887 over
the same 189 programs) is mostly not missing proofs. Taken apart on text,
bufio and httpparse (LLVM 23.1.3 `opt` on xo's IR, one module, no LTO;
counts are fault call sites):

| | text | bufio | httpparse |
|---|---|---|---|
| native binary | 2443 | 1740 | 4240 |
| native, `XO_PASSES=-inline` | 1674 | 1170 | 3227 |
| xo's LLVM IR as emitted | 1622 | 1252 | 2457 |
| after `opt` O2 | 1186 | 1076 | 1841 |
| LLVM binary | 1052 | 883 | 2011 |

- Native inlining copies a callee's checks into each caller (static
  copies, not more checks run): 769 of text's 1391 (55%), 570 of bufio's
  857, 1013 of httpparse's 2229.
- With inlining off, native and xo's LLVM emitter (compiler/llvm
  ranges.xo, before LLVM runs) keep about the same checks on text and
  bufio (+52, -82). On httpparse native keeps 770 more: functions where
  the LLVM emitter's ranges prove every check and native's prove none
  (dwline.parse 24, tls12srv.extension 25, tls13srv.extension 24,
  blake2b_compress_n 45, tzrules.expand 17). That is the largest
  per-function prize: porting the facts compiler/llvm/ranges.xo uses
  there into compiler/arm64/ranges.xo.
- LLVM's O2 removes another 436 on text (176 bufio, 616 httpparse).
  Taking one pass out at a time (text): ipsccp 99 (the interprocedural
  part, the same order as the oracle), correlated-propagation 77,
  instcombine 43, indvars 24, sccp 5; LLVM's own inlining adds 44.
- The rest is LLVM's backend (text 1186 to 1052; httpparse goes up,
  1841 to 2011).

Without the inlining copies, text's gap is 622 (1674 to 1052): 52 in
the emitters' ranges, 436 in O2, 134 in the backend. ipsccp, the
interprocedural part, is 99 of it (16%); the per-function part is the
emitter-ranges difference (dominant on httpparse) plus CVP, instcombine
and indvars-like reasoning. Next: a per-function
diff of the facts the two range analyses use on dwline.parse and
tls12srv.extension, then port the missing ones with the functions as
codegen tests.

## Decision

Not built (the estimate above is under #761's bar). If built later:
result intervals (a function's Int result from its returned values),
and parameter intervals of a private function from its call sites
(private functions are module-local, so std compiled apart still sees
each original call site), carried in the facts and cache keys the way
retle's relations are.

## Consequences

None while Proposed. Fault-call counts of native and LLVM binaries are
not like for like: native inlining copies checks, so compare with
`XO_PASSES=-inline` or per function.

## Alternatives

- The per-function work above (the LLVM emitter's facts in native
  ranges), which moves more checks than this ADR would.
- A guard at the one call site that matters (as num.layout's, 51182e0b00).
