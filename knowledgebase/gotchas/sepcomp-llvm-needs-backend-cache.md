# XO_SEPCOMP_LLVM=1 does nothing with XO_BACKEND_CACHE=off

Status: Observed 2026-12-03 (task #1207).

## Symptom

The first gate of #1207 ran the devllvm step with XO_SEPCOMP_LLVM=1
and every program passed, but the step took 2,092 s on host 2, slower
than the 1,638 s of the whole program build it was meant to replace
(the opt in measured 468 s cold in #1205).

## Cause

std's LLVM objects (std_variant_llvm, compiler/xo/stdcache.xo) are kept
in the backend cache directory. scripts/gate.sh exports
XO_BACKEND_CACHE=off for every step, so std_cache_dir is empty, the
variant is None and each build falls back to the whole program without
an error; with --phase-times it prints "cache std off
(XO_BACKEND_CACHE=off): the whole program is built". The #1205 runs set
XO_BACKEND_CACHE_DIR and left the cache on, so they did not see it.

## Fix

gate.sh's devllvm_sep_on turns the cache on in a new, empty directory
for the step (still a cold run) and devllvm_sep_off puts the gate's
values back; scripts/lead/gate_devllvm_select_test.sh checks both. Any
other caller of the opt in must leave the backend cache on; check a
build's --phase-times for the "std variant" or "cache std off" line, not
only that it passed.
