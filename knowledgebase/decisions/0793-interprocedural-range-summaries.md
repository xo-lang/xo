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
- Fault call sites are not checks on the LLVM side either: LLVM's
  simplifycfg sinks fault calls into shared blocks. Counting the
  overflow intrinsics left (`llvm.s*.with.overflow`, the real checks),
  text keeps 2299 as emitted and 2082 after O2, but only 1453 fault
  calls; without simplifycfg the calls go up 302 while the checks go
  down 31. The backend's further drop (1453 to 1052 calls) is the same
  kind of merging.
- Real checks per function, inlining off on both sides: native 1674,
  LLVM O2 2014 on text (bufio 1170 against 1316, httpparse 3227 against
  2630). Native's ranges already prove more on text and bufio. LLVM's
  O2 proofs on text: instcombine 338, ipsccp 166 (interprocedural),
  correlated-propagation 113, indvars 48, sccp 36 (overlapping what
  native proves).
- Still, LLVM keeps fewer checks than native in 117 functions on text
  and 327 on httpparse: at least 198 and 366 checks (the top 30
  functions; about 11% of native's): tzrules.parse_with 46 against 2,
  tlsticket.parse 31 against 0, tls12srv.extension 25 against 0,
  tls13srv.extension 24 against 0, num.dbox 25 against 5, mostly byte
  reader offsets after length checks. Task #1662 ports those facts.
- Code size: native's out-of-line fault stubs are 138,528 bytes of
  text's 678,120-byte __text (3071 sites, 11.3 instructions each);
  LLVM's shared fault blocks are 42,912 of 599,632 (a split build
  without LTO). Sharing a stub tail per function and fault kind is
  about 31 KB; a pc table for fault positions instead of per-site moves
  about 35 KB net (estimates from the disassembly, task #1662).

The static 53.5% is therefore native inlining copies and LLVM's
merged fault paths, not a proof gap; the proof gap is the per-function
list above.

## Executed checks (task #1662, 2026-12-07)

The estimate above counts checks in the code. Counting the checks a run
executes (callgrind on host 2, linux/arm64, every instruction reading the
overflow flag plus each multiply check's smulh; tool
`notes/xo-lang-1/t1653/dyncheck.py`, outside the repository), native runs
more than LLVM: text float_fmt 1,113,211 against 420,436, text split
220,704 against 113,029, bufio lines 1,606,885 against 1,246,632.

Every source line native keeps and LLVM drops in those runs needs a fact
from another function, which LLVM has because it inlines that function:
ndigits8 returns 1 to 8, trimmed's exponent comes from dbox, layout's dp
from append_float, tail16's i and n are not negative, and read_until's
limit is read_line's 1048576. Raising native's inline limit for a one
call site function with landing pads (150 to 1000 instructions) changed
no executed count and grew __text 0.8% to 8.3%.

This ADR's oracle (XO_RANGE_ORACLE=3, the same commit with it off and on,
backend cache off) removes 40% of float_fmt's executed checks (1,113,211
to 673,071) but only 0.92% of its instructions (99,619,279 to 98,698,728);
split -0.05% (45,798,452 to 45,776,766), bufio lines 0.00% (299,544,974
to 299,538,691). The program runs about 5 ms, too short for an --ab to
resolve 2% (B/A 1.028, 95% interval 0.966 to 1.083). Under decision
#761's bar either way: the ADR stays Proposed.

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
