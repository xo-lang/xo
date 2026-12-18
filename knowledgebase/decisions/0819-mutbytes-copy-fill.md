# 0819: Bulk copy and fill on MutBytes

Status: Accepted (2026-12-13: the lead's design, with xo-ai-2's OK in
xw #874; task #2121, visor list item 8). Extends 0771 and 0817.

## Context

visor moves whole buffers between guest RAM and its devices: a virtio
block request's data, a network frame, a zeroed page. A `MutBytes`
(decision 0771) is a window on that memory, and 0817 gave it ordered
single accesses, but a bulk move was one `store_relaxed_u8` per byte or
an FFI call to `memcpy`. Both are slow, and the FFI call hides from
Xo's checks what the window allows.

## Decision

Three bounds checked methods on `MutBytes`:

- `dst.copy_from_mut(src: MutBytes) -> Int`: copies
  `min(dst.len(), src.len())` bytes from the start of `src` to the start
  of `dst` and returns that count. The windows may overlap (memmove).
- `dst.copy_from(src: Bytes) -> Int`: the same from a `Bytes` (memcpy; a
  `Bytes` never shares a window's memory).
- `dst.fill(v: Int)`: every byte of `dst` set to `v`'s low 8 bits
  (memset).

The count rule is Go's `copy`: callers narrow either side with `slice`
first, and a short side is not an error. The accesses are plain, not
atomic: memory another thread or a device reads at the same time is
ordered with 0817's acquire and release accesses or `MutBytes.fence()`
around the bulk operation, as the documentation says. None of the three
is a cancellation point. A `MutBytes` still never becomes a `Bytes`
(0771, 0817): reading a window back into a `Bytes` is not part of this.

They lower to the runtime's memmove, memcpy and memset on every native
backend (the prelude's `rt.mem_move`, `rt.mem_copy`, `rt.mem_set`, which
need no new intrinsic). No `MutBytes` exists on wasm, so a wasm build
that names one faults, as 0817's accesses do, and is allow-listed in
target_branches_allow.txt.

## Consequences

- A guest buffer moves in one call, at memcpy's speed.
- Code that shares a window with another thread must still place the
  0817 accesses itself; the bulk methods order nothing.
- The golden use_c_mutbytes_copy covers each method on a window from a
  C binding: short and long sources, a `Bytes` view, both overlap
  directions, and C reading the bytes back.

## Alternatives

- Byte-at-a-time loops over `store_relaxed_u8`: correct but about a
  hundred times slower for a page.
- `copy_to(dst: Bytes)` too: rejected here, as a window never becomes a
  `Bytes` (0771).
- Faulting when the lengths differ: rejected for Go's `copy` count,
  which callers already know.

Amended by 0834 (2026-12-18): MutBytes exists on wasm (wasip1 `use c`, decision 0759); its wasm notes here no longer hold.
