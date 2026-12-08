# A codegen negative naming a symbol that is never emitted passes forever

Status: Observed (2026-12-07, tasks #1683 and #1698).

## Symptom

A `-"..."` pattern in test/codegen ("no call to X") kept passing after
the code it guarded changed, because the name it looked for no longer
appeared in any output:

- strs's three fault negatives after 1f92d8b175 renamed the fault stubs'
  callee (#1683);
- 12 negatives on helper calls (`bl _?xo_h`, `callq _xo_h`, in bproj,
  enums, lists, maps, retview and strs): `xo dev codegen` builds with
  `xo asm --fn` (task #753), where helpers are local `Lxo_drop1` labels,
  never `xo_hHASH`, so the pattern could not match from then on;
- intrinsics' gcm_bulk `-"_xo_f_cpu_2eghash"` and `-"_xo_f_cpu_2eaes__ctr"`:
  both functions are gone, and gcm_bulk has no portable path.

## Cause

A negative passes on any text without the name, a renamed or vanished
one included.

## Fix

`xo dev codegen` refuses a negative naming an `xo_` symbol (runtime
`xo_x_`, user `xo_f_`, helper `xo_h`, or one group of alternatives) unless
a positive pattern in the same file, on any backend, names it too: a call
the compiler still makes, or for an always inlined function its own label
(`"\n_?xo_f_peek:\n"`). Helper negatives match both forms,
`bl (_?xo_h|\.?Lxo_)` (ELF local labels start with a dot). A negative with nothing to twin is deleted, not kept.
