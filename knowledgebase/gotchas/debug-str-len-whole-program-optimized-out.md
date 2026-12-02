# A Str's length word showed `<optimized out>` only in a whole-program build

Status: Observed (2026-12-02, task #1149)

## Symptom

`TestDebugSplitInline` failed on host 4 (linux/arm64, the 12-hour tier at
84d90b6007) and passed on the Mac and on host 2: at the inlined stop at
main.xo:18, `p label` printed `Str{obj: 0x..., len: <optimized out>}`
instead of `label = "n=2"`. It looked like a regression in the range since
the last green tier (11-23), but it was not: the test was new (4e51980e97)
and the failure depended on the build, not the commit.

## Cause

Two things together:

- The build mode decides the code. With std's precompiled variant
  (decision 0388, sepcomp) the program calls std's `num.append_int`. When
  the variant misses (a host whose std object does not match, or
  `XO_SEPCOMP=0`), the build is whole-program. Then `Str.len` is inlined
  right after the call, and its `mov $wd0, $wu0` (zero-extend) is the
  length word's last use. The register is dead past that point, so the
  variable's location list has only `DW_OP_reg19, piece 8`.
- `label` is a join's block parameter. The edge move into it was
  coalesced away, so its length word's vreg (`g.vals[v][1]`) is defined
  by no instruction. Only the edge argument's word (the call's second
  result) has the zero-extended copy.

## Fix

A Str made by one of the runtime's builders (`rt.rs_*`, `str.*`, or a
module function that only returns those; a literal) is fresh. It is not a
view, so its length word equals its zero-extended copy. dv_plan
(compiler/arm64/dwvars.xo) describes a fresh Str's length word with that
copy as well. For a join parameter, it also uses the word of the one value
every edge passes (`dv_join_source`, compiler/arm64/freshstr.xo).

Whether a function returns a fresh Str (`Func.fresh_str`) is made in the
reference counting stage (compiler/ssa/freshstr.xo, `Rc.mark_fresh`),
while the module has every body. The first version made it in the arm64
back end, where a function the reference counting cache gave is a shell
with no body (`lazy_shell`) and a back-end part holds only its own bodies:
a warm build answered false where a cold one answered true, and its
binary differed (gate on 461d4617c7: TestWarmBuildSequence and
TestModuleCheckAutoGeneric). The flag now travels with the function: the
entry codec (rc cache v18), `lazy_shell`, `Func.shell()`, the callers'
reference counting keys (`fr=`) and the back end's function keys
(` fresh`, fn cache v15).

## How to avoid

- Run a debug-info test both ways. `TestDebugSplitInline` has `sepcomp=1`
  and `sepcomp=0` subtests, so the whole-program build fails on the Mac
  too, not only on a host whose std variant misses.
- An answer about other functions (an interprocedural fact) is made
  where every body is present and carried in the caches' entries and
  keys, like `ret_view`; never recomputed from what a later stage holds.
- Before bisecting a tier failure, check whether the failing test is
  older than the last green run (`git log --diff-filter=A -S TestName`).
