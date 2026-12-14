# A heapos edit fails every darwin build: "_xo_thread_exit is named in cabi_c.xo_init but no function of the program defines it" (near code)

Status: Observed (2026-12-14, Lang 1, task #2163), fixed

## Symptom

After any edit of std/native/llrt/heapos.xo (one comment was enough),
every darwin build against the edited std failed, xotool's seed smoke
included (so no bin/xo built from the tree):

    xo: `_xo_thread_exit` is named in `cabi_c.xo_init` but no function of
    the program defines it (the runtime call rt.thread_exit: ...); 1 more

with `XO_BACKEND_CACHE=verify` also "the inlined native module does not
verify (... twrun.start: funcaddr @xo_x_tw_end ...)". It looked like a
poisoned shared cache: a private `XO_CACHE_HOME` or
`XO_BACKEND_CACHE_DIR` built, because a fresh cache holds no std variant
and so takes no near build. `XO_SEPCOMP=off`, `XO_STD_NEAR=off` or
`XO_STD_NEAR_CODE=0` built too. `XO_DUMP_FN` turns the near path off
([dump-fn-turns-off-near-path.md](dump-fn-turns-off-near-path.md)), so a
dump shows nothing. A release archive is not affected (users do not edit
std; an archive installed over a 0.60.2 cache built task programs, lead
#1236).

## Cause

Decision 0780's narrowed code set put 15 of heapos's 146 importers in
the set, cabi_c among them, and left the rest of the runtime to std's
store. The runtime's C ABI entries and the functions it names by symbol
(`rt.sym_addr("xo_thread_exit")`, `rt.fn_addr("tw_end")`) are the native
module's, which std's store does not hold, so a set holding part of the
runtime split them. This is the second case after
[std-near-code-missing-export.md](std-near-code-missing-export.md)
(#2018), whose reach fix covered only a code set function naming an
export the program does not build.

## Fix

compiler/xo/stdcache.xo `std_near_code`: a set holding a runtime module
(native/llrt/...) builds the full code set ("near code: the full code
set (the runtime module ... is in the set)"); the near build itself
(only the edited modules and importers from source) stays. Test:
internal/arm64 TestSepcompStdNearCodeRuntime.

To reproduce by hand: `xo dev stdcache --conc=0` and `--conc=1` with a
private `XO_BACKEND_CACHE_DIR` and `XO_STD=` a clean std copy, edit a
runtime file of the copy, then `xo build --phase-times`.
