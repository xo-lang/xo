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

Corrected 2026-12-07: the first version of this section counted the IR's
fault calls by `call` only and missed every `invoke` (functions with
landing pads), so it put the IR and O2 rows too low and credited xo's
LLVM emitter with proofs it does not make (gotchas/fault-sites-invoke.md;
counts now from scripts/faultsites, which counts both).

The 53.5% static gap (native 408,792 checks against LLVM's 189,887 over
the same 189 programs) taken apart on text, bufio and httpparse (LLVM
23.1.3 `opt` on xo's IR, one module, no LTO; fault call sites):

| | text | bufio | httpparse |
|---|---|---|---|
| native binary | 2443 | 1740 | 4240 |
| native, `XO_PASSES=-inline` | 1674 | 1170 | 3227 |
| xo's LLVM IR as emitted | 2330 | 1724 | 4277 |
| after `opt` O2 | 1453 | 1260 | 2441 |
| LLVM binary | 1052 | 883 | 2011 |

- Native inlining copies a callee's checks into each caller (static
  copies, not more checks run): 769 of text's 1391 (55%), 570 of bufio's
  857, 1013 of httpparse's 2229.
- Without them, native's own ranges already keep fewer checks than xo's
  LLVM emitter hands LLVM (text 1674 against 2330; native keeps more in
  4 functions, the IR in 206).
- LLVM's O2 removes 877 on text (464 bufio, 1836 httpparse). One pass
  out at a time (text): simplifycfg 302, instcombine 232, ipsccp 126 (the
  interprocedural part, the same order as the oracle), correlated-
  propagation 79, indvars 35, sccp 20; LLVM's own inlining adds 55.
- LLVM's backend removes another 401 on text (377 bufio, 430 httpparse).

Fault call sites are a proxy: simplifycfg and the backend can fold or
merge fault paths as well as prove checks away. The per-function prize
is therefore what instcombine (known bits of the operands), CVP and
indvars prove, and how much of simplifycfg's and the backend's share is
proof rather than merging; the next measure counts the overflow
intrinsics left (`llvm.s*.with.overflow` whose overflow bit is still
used) instead of call sites.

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

- The per-function work above (the facts LLVM's instcombine, CVP and
  indvars use, task #1662), which moves more checks than this ADR would.
- A guard at the one call site that matters (as num.layout's, 51182e0b00).
