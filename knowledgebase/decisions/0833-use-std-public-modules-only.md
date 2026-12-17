# 0833: `use std/...` resolves std's public modules only

Status: Accepted (owner, 2026-12-17, xw decision #948; task #2403)

## Context

A program's `use std/P` resolved whenever std/P.xo existed, at any depth:
`use std/native/http` loaded std's HTTP implementation file as if it were
a module, and any .xo file added under std/native/llrt or std/testdata
would have been importable too. `xo doc std` listed a different set (task
#2382: it missed nested modules such as std/term/vt, then gained a rule of
its own), so what the documentation listed and what compiled could
disagree.

The data before deciding (msg #2449, 2026-12-17): the only nested
`use std/D/N` in the xo repository (std, compiler, goldens, bench,
test/release-eval) is `std/term/vt` (two lines, bench/perf/termvt); the
public module repositories (aws 1,646 std uses, azure 12,807, gcp 3,441,
openai 29) have none; no file uses `std/prelude` or `std/internal`.
Std's own modules reach implementation files through `use native/...`,
a separate path space.

## Decision

One rule, compiler/check/locate.xo `std_public` (with `std_module_path`
for a std directory on disk), says which std paths are modules: `NAME`
for std/NAME.xo other than the prelude and std/internal, and `DIR/NAME`
for std/DIR/NAME.xo when std/DIR.xo exists and DIR is not native, llrt
or testdata. `xo doc std` lists exactly those, and a `use` in a module
that is not part of std resolves only those: another existing file of
std is the new error `XO0612` ([core 4.1](../../spec/core.md)), whose note
names the public module (std/native/http: std/http). A path with no file
stays `XO0601`; `use std/internal` keeps its own rule. Std's modules are
exempt.

## Consequences

- `xo doc std` and the compiler cannot disagree: cmd/xo
  TestStdUseMatchesDocList imports every listed module (no XO0601 or
  XO0612) and every other .xo file of std (XO0612).
- A program that imported an implementation file breaks with a message
  naming the module to use instead (CHANGELOG Breaking line). None is
  known.
- A new nested module needs its parent module file; a directory of
  helpers without one is not importable, which keeps std's layout free to
  hold implementation files.

## Alternatives

- Keep the rule for `xo doc std` only (the lead's first answer): the
  documentation would be right and the compiler would still accept paths
  the documentation does not show.
- A deny list (native, llrt, testdata) without the parent rule: a stray
  .xo file in any new directory would become a module by accident.
