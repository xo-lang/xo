# 0817: Atomic loads and stores on MutBytes

Status: Accepted (2026-12-12: the lead and xo-ai-2, xw #753 and #754, with the u8 forms added; proposed by xo-lang-2 for task #2103 and revised for the lead's xw #751: UInt64 for the u64 forms, the ops as compiler barriers). The lead decides
with xo-ai-2's OK (xw decision #860). Amends 0771 ("Xo does not read"
a MutBytes).

## Context

visor (list item 1, 2026-12-12) emulates VirtIO devices. A device polls
split or packed rings in guest RAM, which Hypervisor.framework maps into
the VMM: the driver writes descriptors, then publishes them with a
release store of `avail.idx` (split) or a descriptor's flags (packed);
the device reads that index or those flags with an acquire load, reads
the descriptors, and publishes completions with a release store of
`used.idx`. With `VIRTIO_F_EVENT_IDX` each side also needs a full
barrier between its store of an index and its load of the other side's
event index.

Today each of those accesses is an FFI call (`hv.gpa_read`,
`hv.gpa_write_u32`), one per descriptor field, and Xo has no ordered
access to memory it does not own:

- `Atomic[T]` (core 5.4) holds its own Int or Bool, not a place in a
  foreign buffer.
- `MutBytes` (decision 0771) is the window type for memory a C library
  handed out (a `use c` binding alone makes one), but Xo only takes its
  length, narrows it and reads files into it; it never loads from it.
- The runtime's atomics (decision 0200: `rt.slot_load`, `rt.slot_store`,
  `rt.fence` with an order argument) already lower to `ldar`, `stlr` and
  `dmb ish` on arm64 and to `load atomic` and `fence` in LLVM; they
  address a slot of a Xo value, not a raw address.

## Decision

Sixteen methods on `MutBytes` and one static function, all little endian (every
Xo target is), none a cancellation point:

```
fn (b: MutBytes) load_acquire_u8(at: Int) -> Int
fn (b: MutBytes) load_acquire_u16(at: Int) -> Int
fn (b: MutBytes) load_acquire_u32(at: Int) -> Int
fn (b: MutBytes) load_acquire_u64(at: Int) -> UInt64
fn (b: MutBytes) load_relaxed_u8(at: Int) -> Int
fn (b: MutBytes) load_relaxed_u16(at: Int) -> Int
fn (b: MutBytes) load_relaxed_u32(at: Int) -> Int
fn (b: MutBytes) load_relaxed_u64(at: Int) -> UInt64
fn (b: MutBytes) store_release_u8(at: Int, v: Int)    // v's low 8 bits
fn (b: MutBytes) store_release_u16(at: Int, v: Int)   // v's low 16 bits
fn (b: MutBytes) store_release_u32(at: Int, v: Int)
fn (b: MutBytes) store_release_u64(at: Int, v: UInt64)
fn (b: MutBytes) store_relaxed_u8(at: Int, v: Int)
fn (b: MutBytes) store_relaxed_u16(at: Int, v: Int)
fn (b: MutBytes) store_relaxed_u32(at: Int, v: Int)
fn (b: MutBytes) store_relaxed_u64(at: Int, v: UInt64)
fn (static: MutBytes) fence()                         // a full (sequentially consistent) barrier
```

- **u8** (lead, xw #754): all four orders, for visor's one byte
  virtio-blk status writes; `ldarb`/`stlrb` and `ldrb`/`strb` on arm64,
  a plain byte move on amd64; a byte is always aligned, so no alignment
  check.
- **The fence's name.** Std has no `sync` module, so the fence is
  `MutBytes.fence()`, beside the accesses it orders.
- **Value types.** The u8, u16 and u32 forms take and return `Int` (the
  value zero extended; a store takes the low bits). The u64 forms take
  and return `UInt64` (lead, 2026-12-12, xw #751): visor keeps guest
  physical addresses, page table entries and 64-bit ring fields as
  `UInt64` (decision 0815), and an `Int` holding a value with bit 63 set
  reads and prints as negative.
- **Width in the name.** A width given as an argument would be a
  runtime choice; one method per width is one instruction with no
  branch, and the name says what the ring layout says (`le16`, `le32`,
  `le64`).
- **Orders.** Acquire loads and release stores are what VirtIO's
  publish and consume need; relaxed ones read and write descriptor
  fields after an acquire or before a release without a barrier each
  (a plain access could be torn or reordered by the compiler; relaxed
  is still one untorn access). `MutBytes.fence()` is the event index
  barrier (Linux's `virtio_mb`). No sequentially consistent loads or
  stores and no read modify write (CAS, add) in this step: VirtIO needs
  none, and a CAS on guest memory is a later decision with its own user.
- **Alignment.** `at` plus the window's address must be a multiple of
  the width (the absolute address: a window's base from C may itself be
  unaligned). An unaligned access faults with a new code, `XO-F011`
  ("unaligned atomic access on MutBytes: address A, width W"), rather
  than splitting into two accesses: a split access is not atomic, and
  arm64's `ldar` and `stlr` fault on it in hardware anyway. A fault
  inside the window's bounds check comes first: `at < 0` or
  `at + width > b.len()` is the bounds fault `slice` already gives.
- **Codegen.** arm64: `ldarh`, `ldar w`, `ldar x`; `stlrh`, `stlr w`,
  `stlr x`; relaxed `ldrh`, `ldr w`, `ldr x` and `strh`, `str w`,
  `str x`; `MutBytes.fence()` is `dmb ish`. LLVM: `load atomic iN, ptr P
  acquire, align N` (`monotonic` for relaxed), `store atomic ... release`,
  `fence seq_cst`. amd64 (TSO): plain `movzx`/`mov` for every load and
  store, `mfence` for the fence. On every target the ops are also
  compiler barriers (lead, xw #751): no load or store moves across an
  acquire load or a release store, and none across the fence, in Xo's
  SSA passes (they treat the ops as ordered memory operations, as
  decision 0200's `rt.slot_*` with an order) or in LLVM (whose atomic
  orderings already forbid it). On amd64 that is the whole of the
  ordering, since the instructions are plain moves. Each access is the bounds and alignment
  check (a compare and a test of the low bits, both branches to the
  fault) plus one instruction; a loop over descriptors whose bounds the
  compiler can prove hoists the check as it does for `Bytes` indexing.
- **wasm.** No `use c` binding exists on wasm, so no `MutBytes` either.
  The methods type-check there and fault behind a compile-time target
  check (the wasm backend has no lowering of the ordered intrinsics, and
  none is reachable); `MutBytes.fence()` lowers as `rt.fence` does.
- **Recorded runs.** The loads are not recorded as effect results (the
  Proposed text said they would be): a replay that needs a ring's
  values is a later change under its own task.
- **What 0771 said.** "Xo does not read it" becomes "Xo reads it only
  through these loads": a MutBytes still never becomes a `Bytes`, and
  no other method reads it. The lifetime rule is 0771's: the C library
  that made the window keeps its memory alive while Xo holds it.

## Tests (with the implementation)

- codegen pattern tests (`test/codegen`, `xo dev codegen
  --backend=arm64,llvm,amd64`) that each method compiles to the single
  instruction above plus its check, with no call;
- a codegen test that a plain `Bytes` store written before a
  `store_release_u32` stays before it in the output (arm64, llvm and
  amd64), and a plain load written after a `load_acquire_u32` stays
  after it;
- a golden that runs every width and order on a window a test C binding
  hands out, the bounds fault and `XO-F011` at an odd address;
- a two-thread ring test (a producer task storing with release, a
  consumer loading with acquire, 50,000 entries through a 64 slot ring,
  every value checked) on every backend's goldens.

## Consequences

- visor's ring polling drops one FFI call per field (about 10 per
  descriptor chain) for one instruction each.
- A new fault code (`XO-F011`) and 17 names in the std surface.
- `MutBytes` becomes readable, which any later API (plain `get_le`,
  `put_le` on a window) can extend under its own decision.

## Alternatives

- **An `AtomicView` type over a MutBytes** (`b.atomic_u32(at)`,
  then `get_acquire()`/`set_release()`): checks alignment once, but a
  second move-only type and a value per field for code that reads each
  field once.
- **One generic method with width and order arguments**
  (`b.load(at, 4, Order.Acquire)`): one name, but the instruction
  depends on two runtime values unless both are constants; the compiler
  would have to require constants, which the type cannot say.
- **Keep the FFI calls**: no language change; visor measured the calls
  as its cost (the request).
- **Plain (non-atomic) `get_le`/`put_le` on MutBytes with
  `sync.fence()`**: covers descriptor reads with fewer names, but a
  plain access to memory another thread writes is a data race the
  compiler may tear or reorder; relaxed atomics cost the same
  instruction and are defined.

Amended by 0834 (2026-12-18): MutBytes exists on wasm (wasip1 `use c`, decision 0759); its wasm notes here no longer hold.
