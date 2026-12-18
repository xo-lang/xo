# 0834: MutBytes works on wasm

Status: Accepted (lead, task #2426, 2026-12-18). Amends 0817, 0819 and
0821 (their wasm notes).

## Context

Decisions 0817 (atomics), 0819 (copy and fill) and 0821 (Xo-owned
memory) said no `MutBytes` exists on wasm because no `use c` binding
exists there, and each wasm arm of the prelude faulted ("MutBytes.X on
wasm, where no MutBytes exists"). Decision 0759 had already given wasip1
`use c` (clang's wasm32 target, linked into the module), and `MutBytes`
windows over C memory reach Xo there: TestWasmUseCGoldens failed seven
goldens on every run (use_c_mutbytes_atomic, _atomic_align, _copy, _own,
_ring, _with_bytes, use_c_write_ranges), and MutBytes.alloc's goldens
carried the fault as their wasm answer. spec/std.md never limited
MutBytes to native targets.

## Decision

`MutBytes` is every target's, as the spec gives it. A wasm instance runs
one thread, so on wasm the ordered loads and stores are plain ones and a
read-modify-write (cas, fetch_add, swap) is a load and a store; the
target checks keep the ordered intrinsics, which only the native emitters
lower, out of a wasm build. copy_from, copy_from_mut, fill, to_bytes,
with_bytes, is_zero and into_mut_bytes use the same code as natively.
MutBytes.alloc on wasm takes a zeroed Bytes block with no page alignment
(there is no mapping to align to). A misaligned atomic access faults
with XO-F011 through the wasm fault path.

`File.write_at` (and so write_ranges) on wasm writes with fd_pwrite on
wasip1 and wasi:filesystem's descriptor.write at an offset on wasip2
(rt.fs_file_write_at); it failed through rt.fs_set_err, which a WASI
module cannot call.

## Consequences

- The seven use_c goldens pass on wasip1; mutbytes_fill_u8, mutbytes_rmw,
  mutbytes_rmw_align and mutbytes_with_bytes lose their fault
  want_wasm.txt and give want.txt's answers on wasm.
- prelude's "MutBytes.alloc: host page aligned" test stays a wasm skip
  (its subject is the native page alignment).

## Alternatives

- Keep the faults and give the use_c goldens fault answers on wasm:
  leaves a spec'd type unusable on one target with no reason but the
  old notes.
