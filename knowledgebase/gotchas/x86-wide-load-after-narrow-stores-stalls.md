# A 16 byte load of words two 8 byte stores just wrote stalls

Status: Observed (2026-12-01, task #1077)

## Symptom

bench/perf/netip `compare` on the linux/amd64 host went from 24 to 30 ms
at fc8c0a6110 (call_saves, task #381), though the hot function,
list_sort[netip.Addr], had about the same instructions with the pass on
and off (`XO_PASSES=-call_saves`: 22 ms at that commit). The profile put
74% of the function's samples on one instruction after a `movdqu
8(%rsp), %xmm15`.

## Cause

call_saves left fewer free registers in the element swap, so two words
of the 40 byte Addr were spilled with two `movq %r11, 8(%rsp)` and
`movq %r11, 16(%rsp)`. x86_copy_runs (compiler/arm64/x86emit.xo) then
turned the copy of those two words out of their slots into one `movdqu`
load and store. A load gets its value from the store buffer only when
one earlier store covers it; a 16 byte load over two 8 byte stores
waits until both stores reach the cache, about a dozen cycles each
swap.

## Fix

x86_copy_runs keeps a run word by word when a store narrower than 16
bytes wrote one of its source words within the 24 straight-line lines
before it (`x86_stored_near`); lsr_test.xo "words stored just before
stay word by word". The arm64 copy_runs `ldp q` pairs are not changed:
not measured there.

## See also

- Intel's optimization manual, "Store forwarding" (a load must be fully
  contained in one earlier store to forward).
