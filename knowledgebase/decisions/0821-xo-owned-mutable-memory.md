# 0821: Xo-owned mutable memory and more MutBytes operations

Status: Accepted (owner, 2026-12-14, xw decision #891) with two
conditions: (1) before step 3, show `with_bytes` works for its main use,
std hashing and compression of a borrowed `Bytes` (if they go through
interfaces or function values the escape rule rejects them: fix the
API or the rule, and report which); (2) measure `MutBytes` growing from
2 to 3 words on existing C window code and report it. Steps 1 to 4 in
order; step 5 only after its measurement. Step 1 built 2026-12-14.
Drafted by xo-lang-1 (task #2224) from xo-ai-1's audit of visor's C
shim.
Extends 0754 (`NumBuf[T]`), 0771 (`MutBytes`), 0817 (its atomic loads
and stores) and 0819 (its bulk copy and fill).

## Context

visor (the VMM written in Xo) keeps part of its device work in C
(hv/visor_hv.c, 1857 lines on 2026-12-14) because Xo cannot own mutable
memory that a device, a vCPU thread or C may touch, and cannot read such
memory without a copy. The audit named four shim groups as the test
cases; each is read here as it is on 2026-12-14:

1. **GPU surfaces** (`vhv_surf_create`, `_destroy`, `_transfer_2d`,
   `_read_rect`; called from virtio/gpu.xo): C mallocs a `width *
   height * 4` pixel block per surface, keeps it in a table under a
   mutex, copies rectangles into it from guest RAM (row by row, through
   the guest's scatter list) and out of it into a 36 MiB thread local
   buffer, which the `vhv_bytes` result copies again into a Xo `Bytes`
   (spec/core.md 4.5: a const pointer struct result is copied). Xo
   cannot hold the pixels itself: `NumBuf[UInt8]` is Xo-owned and
   mutable, but nothing else may touch it, and it has no bulk copy
   from a `MutBytes`.
2. **Scatter gather** (`vhv_gpa_gather`, `_gather_rect`; vmm/machine.xo,
   virtio/pci.xo): the same walk of a guest's (address, length) list
   into the thread local buffer, then the copy into `Bytes`: two copies
   of every byte where one would do.
3. **Zero page test** (`vhv_mem_is_zero`; vmm/machine.xo): a word at a
   time scan of guest RAM. In Xo today it is one `load_relaxed_u64`
   call a word, each checked for bounds and alignment.
4. **A window on guest RAM** (`vhv_gpa_mut_bytes`, `vhv_gpa_read`):
   `vhv_gpa_mut_bytes` is already a `MutBytes` (0771) and stays; its
   address lookup (`resolve_gpa`, the VMM's own region table) is
   visor's, not std's. `vhv_gpa_read` hands back the same memory as a
   const struct, so every read is copied into a `Bytes`.

The audit's list of what Xo lacks: (a) memory Xo allocates and owns
but can expose as a `MutBytes`, with a copy out and a zero test; (b)
atomic read-modify-write on a `MutBytes` (visor's C does fetch_add and
exchange on its own state words today, visor_hv.c lines 227, 239 and
1617, which move to Xo with (a)'s memory); (c) a read of a window as
`Bytes` without a copy, with a rule for what it sees while a guest
writes; (d) guest RAM held by more than one task (a `MutBytes` is move
only, so each device task makes its own C call today); (e) a socket
send straight from a window; (f) a strided rectangle copy, only if a
row loop measures slow; (g) `Float32`, `Float`, and signed 16 and 32
bit loads and stores (no visor use found on 2026-12-14; the audit asks
for them for devices to come).

## The first question: NumBuf[T] or a new type

`NumBuf[T]` (0754) is a typed, move only, Xo-owned buffer: `zeroed`,
`at`, `set`, `freeze`. Its contract is that Xo is the only writer:
`freeze` turns it into a `View[T]` without a copy because nothing else
can change it, and the compiler may keep a loaded element in a register.
Memory a device or another thread writes breaks both.

`MutBytes` (0771) has the opposite contract: memory that others may
change at any time, which Xo touches only through operations that say
how (0817's atomic accesses, 0819's explicit bulk copies). Every
operation the audit asks for is of that kind.

**Proposed: `NumBuf[T]` keeps its contract and gains only a one way door
into `MutBytes`; Xo-owned shared memory is a `MutBytes` with an owner,
not a new buffer type.** Reasons:

- One type for "memory others may touch" keeps 0817 and 0819's
  operations in one place; a second byte buffer type would need each
  of them again, and visor code taking guest RAM (a C window) and a
  device buffer (Xo's) would need both.
- `NumBuf` keeps what its contract gives (`freeze` without a copy, the
  optimizer's freedom).
- The cost is one word in a `MutBytes`: the owner of its block (0 for a
  window a C library handed out, as today), so a window over memory Xo
  allocated frees its block when the last window over it goes.

## Decision (proposed)

### (a) Xo-owned memory behind a MutBytes

```xo
fn (static: MutBytes) alloc(n: Int) -> MutBytes         // n zero bytes Xo owns; page aligned from 4096 bytes up
fn (var b: NumBuf[UInt8]) into_mut_bytes() -> MutBytes  // b's memory, no copy; moves b
fn (b: MutBytes) to_bytes() -> Bytes                    // one copy of the window (plain reads, as 0819's copies)
fn (b: MutBytes) is_zero() -> Bool                      // every byte 0 (plain reads, a word at a time)
```

A `MutBytes` gets an owner word. `alloc` and `into_mut_bytes` set it to
a counted block; `slice` counts one more holder, so a narrower window
keeps the block alive; the block is freed when the last window goes. A
C window's owner stays 0 and its lifetime stays the library's (0771).
As built (step 1): the owner is the `Bytes` that holds the block (the
runtime counts it, so `slice` and drop need no code of their own), a
`NumBuf`'s storage moves in as it is, and the C binding gives a
`MutBytes` result an empty one (compiler/ssa json.xo c_result_field).
A block is the heap's like any `Bytes` (its big blocks are mapped and
unmapped by the heap), aligned from 4096 bytes up to the host's page
(16 KiB on darwin/arm64, what `hv_vm_map` takes; Linux's from the
auxiliary vector; n + page - 1 bytes, the window at the first page
boundary), and under 4 GiB, a `Bytes`'s bound. A block from a new
mapping is zero already and is not written, so its pages are committed
only when touched (heapos.fresh; a reused block is zeroed). Guest RAM
is then `MutBytes.alloc` too, in regions under 4 GiB each mapped with
`hv_vm_map`, so `with_bytes` reads it with no copy (owner, lead #1654
and #1656, 2026-12-14; it was a C window, which no `Bytes` can view).
There is no way back to a `NumBuf`: once other code may hold the
window, Xo cannot assume it is the only writer.

`to_bytes` and `is_zero` use plain loads: like 0819's copies they are
not atomic, and memory another thread writes meanwhile gives some mix
of old and new bytes (each byte one that was stored), never a fault.

visor's surfaces become `MutBytes.alloc(w * h * 4)` in a table under an
Xo `Mutex`; `transfer_2d` becomes the scatter list walk in Xo with
`copy_from_mut` of guest RAM into each row's `slice`; `read_rect`
becomes `to_bytes` of each row's slice (or (f)). A gather becomes one
`alloc` kept by the device (as C's thread local buffer is) and
`copy_from_mut` per entry, sent through (e) or `to_bytes`: one copy
where there were two. `mem_is_zero` becomes `is_zero` on the page's
slice.

### (b) Atomic read-modify-write

```xo
fn (b: MutBytes) cas_u32(at: Int, old: Int, new: Int) -> Int          // the value found; new stored when it was old
fn (b: MutBytes) cas_u64(at: Int, old: UInt64, new: UInt64) -> UInt64
fn (b: MutBytes) fetch_add_u32(at: Int, n: Int) -> Int                // the old value; wraps at 2^32
fn (b: MutBytes) fetch_add_u64(at: Int, n: UInt64) -> UInt64          // wraps at 2^64
fn (b: MutBytes) swap_u32(at: Int, v: Int) -> Int                     // the old value
fn (b: MutBytes) swap_u64(at: Int, v: UInt64) -> UInt64
```

Each is sequentially consistent (the order a driver expects of a C11
`atomic_*` read-modify-write with no order named), returns the old
value, and faults as 0817's accesses do (outside the window, or
`XO-F011` for an address that is not a multiple of the width). The
compare and swap returns the value it found rather than
`Atomic[T].compare_and_swap`'s `Bool`, because ring and lock code loops
on that value. 8 and 16 bit forms and `fetch_or`/`fetch_and` are left
out until a use needs them. Lowering: arm64 LSE (`casal`, `ldaddal`,
`swpal`) where the target has it, else an `ldaxr`/`stlxr` loop; amd64
`lock cmpxchg`, `lock xadd`, `xchg`; riscv64 `amoadd`, `amoswap` with
`.aqrl` and an `lr`/`sc` loop for the compare and swap (Zacas is in
neither rva20u64 nor rva22u64); LLVM's `atomicrmw` and `cmpxchg` with
`seq_cst`. None on wasm, which has no `MutBytes`.

### (c) A borrowed read-only Bytes view

```xo
fn (b: MutBytes) with_bytes[T](f: fn(Bytes) -> T) -> T   // f reads b's memory as Bytes, no copy
```

The `Bytes` that `f` gets is the window's memory itself. Two rules make
it safe:

- **It does not outlive the call.** The checker rejects (a new `XO02xx`
  code, claimed with code-claim.sh when built) a body where `f`'s
  parameter, or a slice of it, is returned, stored where it outlives
  the call, captured by a closure that outlives it, sent to a task or
  channel, or passed to a function that may keep it. "May keep" is the
  compiler's escape result for that parameter; a call it cannot see
  through (an interface method, a function value) counts as keeping. A
  copy (`x.clone()`) is not the parameter and may go anywhere; `x.to_str()`
  and slices are views of the same memory (decision 0330), so they are
  the parameter (corrected in step 3: this text first listed `to_str`
  as a copy).
- **Concurrent writers.** Memory a device or another thread writes
  while `f` runs is read with plain loads: each byte read is a byte that
  was stored, but two reads of the same byte may differ, and nothing
  orders them against the writer. Memory safety never depends on it:
  within a `with_bytes` body the compiler does not drop a check because
  an earlier read of the same byte passed it, and the length is the
  window's, which never changes. Code that needs a consistent snapshot
  copies first (`to_bytes`) or orders its reads with 0817's acquire
  load of the word the writer publishes, as a VirtIO device does.

`vhv_gpa_read`'s users become `with_bytes` on a guest RAM slice, no
copy. The second rule is what visor's C relies on today.

### (d) Guest RAM shared between tasks

```xo
struct SharedMem {}                                  // copyable; any number of tasks hold one
fn (b: MutBytes) share() -> SharedMem                // moves b
fn (s: SharedMem) len() -> Int
fn (s: SharedMem) slice(at: Int, n: Int) -> SharedMem
// 0817's atomic loads and stores, (b)'s read-modify-write, (g)'s typed
// loads and stores, fence(), and the explicit copies:
// copy_to(dst: MutBytes, at: Int) -> Int, copy_from(src: Bytes, at: Int) -> Int,
// copy_from_mut(src: MutBytes, at: Int) -> Int, fill(v: Int), to_bytes(), is_zero()
```

`MutBytes` stays move only (0771): one holder, which may also take
`with_bytes` and be a read's destination (`read_ranges`). A `SharedMem`
is what several device tasks and the vCPU threads hold at once. It
allows only the operations whose meaning under concurrent writers is
already defined (the atomics, the plain and unordered explicit copies,
the fence) and no `with_bytes`, since no single holder can promise what
the others do. It is counted like (a)'s owner, so an Xo allocated
region is freed when the last `SharedMem` and `MutBytes` over it goes;
a shared C window stays the library's to unmap (visor unmaps guest RAM
when the machine stops). A device task that wants `with_bytes` on a
descriptor copies it into its own `MutBytes` first (a descriptor is 16
bytes).

### (e) Zero copy socket send

```xo
fn (c: TcpConn) write_mut(b: MutBytes) -> Result[Int, IoError]     // also UnixConn and TlsConn
fn (c: TcpConn) write_shared(s: SharedMem) -> Result[Int, IoError]
```

The window is borrowed for the call: the task waits until the kernel
has taken the bytes (`send` and `writev` copy them into the socket
buffer before they return), so nothing outlives the call. What is sent
is what the memory holds when the kernel reads it (rule (c)). A TLS
connection encrypts into its record buffer, a copy either way: it gets
the methods for one signature, with no speed claim. `sendfile`,
`MSG_ZEROCOPY` and io_uring fixed buffers are out: they keep the memory
past the call, which guest RAM cannot promise.

### (f) Strided rectangle copy: only if measured

Not in the first build. A rectangle is one `slice` and one
`copy_from_mut` (0819, a memmove) a row. The measurement that would add
it: `vhv_surf_read_rect` of a 1920 x 1080 rectangle at x = 64 (every
row strided) in C against the Xo row loop, `xo bench --ab` on the Mac;
if the Xo loop takes over 1.10 times C's time, add

```xo
fn (dst: MutBytes) copy_rect(src: MutBytes, rows: Int, row_bytes: Int, src_stride: Int, dst_stride: Int)
```

with `copy_from_mut`'s overlap and fault rules.

### (g) Typed loads and stores

```xo
fn (b: MutBytes) load_relaxed_i16(at: Int) -> Int        // sign extended; also _i32
fn (b: MutBytes) load_relaxed_f32(at: Int) -> Float32
fn (b: MutBytes) load_relaxed_f64(at: Int) -> Float
fn (b: MutBytes) store_relaxed_i16(at: Int, v: Int)      // the low bits; also _i32
fn (b: MutBytes) store_relaxed_f32(at: Int, v: Float32)
fn (b: MutBytes) store_relaxed_f64(at: Int, v: Float)
```

Relaxed only: acquire and release stay on the unsigned widths a device
publishes with (0817). Little endian, untorn, with 0817's alignment
fault (`XO-F011`). The float forms move bits without a convert, so a
signaling NaN's bits survive a store and a load (packed `Float32`
memory's convert quiets it, decision 0767; this does not). The same set
is on `SharedMem`.

## Consequences

- visor can move the surface table, the gathers, the zero test and the
  descriptor reads from C into Xo; what stays in C is the
  Hypervisor.framework calls and `resolve_gpa`'s region table.
- `MutBytes` grows from two words to three (address, length, owner).
  The owner's count is touched at `alloc`, `slice`, `share` and drop; a
  C window (owner 0) skips it.
- The checker gains one rule ((c)'s escape) and the compiler one limit
  (no check dropped on a repeated read of a borrowed `Bytes`), both
  scoped to `with_bytes` bodies.
- New intrinsics are lowered on arm64, amd64, riscv64 and LLVM; wasm
  keeps rejecting `MutBytes`, and `SharedMem` with it.
- spec/std.md 2.2a and core 4.5 list the new methods and `SharedMem`;
  std/changes/prelude.md and CHANGELOG get entries when they are built.

## Condition 2: the cost of the third word (owner, xw decision #895)

The owner's second condition asked what the owner word costs code that
uses C windows only. Measured with callgrind on the linux/arm64 host
(2026-12-14): a deliberately MutBytes-bound program (a 1 MiB C window
cut into 65,536 tiles of 16 bytes, each slice passed by value, kept in
a `List[MutBytes]` and mixed with its neighbor, 8 rounds) ran
256,159,871 instructions before step 1 and 280,736,079 after it,
+9.59% (base 6591454a63, new 537c00bea2: local branches with the
program added to main at step 1's base and to step 1 (6dcd69088e, landed as 7729aadc74); neither pushed). A
typical surface loop slices once and then loads and stores; its cost
was not measured separately.

The owner's alternative was to keep MutBytes at 2 words by finding the
block from the window's own pointer. Xo's heap cannot: a class block
(16 B to 256 KiB) and a big block carry their size in a prefix before
the address handed out, with no index from an address back to that
start; page blocks are described only at each 16 KiB page's head; and
decision 0633's region tags name a phase region's range, not every Xo
block. A window's pointer is anywhere in its block, and a C window's is
outside the heap. A 2-word MutBytes would need a new aligned MutBytes
arena and a range test on every drop and slice, C windows included.

Outcome: the 3-word MutBytes stands, as decision #895 said for this
case.

## As built (step 3, task #2224)

- `with_bytes[T, E, fx: Effects](f: fn(Bytes) -> T ! E uses fx)`, effects
  and errors as `List.map`. std/native/prelude.xo mutbytes_with_bytes
  slices the owner block (`o`) at the window: an O(1) counted view, no
  runtime change. A C window (owner empty) faults naming `to_bytes`
  rather than copy behind the caller (owner's guest RAM is
  `MutBytes.alloc` since 5d59c66134, so it is never a C window).
- The rule (`XO0210`, compiler/ssa withbytes.xo) reads the program after
  `run_passes`, since only reference counting knows whether a call keeps
  its argument; the closure's own borrow flags are its type's (0337), so
  the body is walked: from the `Bytes` parameter through views
  (`rt.str_borrow`, `rt.str_view`, a callee's `ret_view`), values built
  of it (struct, tuple, variant, a field or payload that can hold a
  view) and block parameters; a use that consumes one, or returns one,
  keeps it. A function value the compiler cannot see into is refused.
- `xo build` runs it after `insert_rc`. `xo check` runs the passes only
  for a program with a `with_bytes` instance, and a root that names
  `with_bytes` is checked with std's bodies (no lazy std, no module
  skip): a plain check lowers no std body, and a stub borrows by
  inference (BodyWriter.write passed in check, refused in build). Cost
  about 1.3 s for such a check, none for others.

## Condition 1: with_bytes over std hashing and compression (owner, xw decision #891)

Survey: ds-2's notes/ds-2/2228-with-bytes-survey.md (task #2228). Every
std hash and checksum (one-shot and streaming), one-shot and streaming
compression, and file, stdio, socket, buffer, archive and gRPC writes
take a concrete `Bytes` parameter the escape rule sees through, so a
borrowed `Bytes` passes. Two uses the rule rejects: std/http's streamed
body coding (`BodyWriter.write` calls the coder through a function
value) and a stream cipher called through the `KeyStream` interface.
The choice (decision #891 left it to the build, lead #1642): fix the
API, keep the rule. Crypto needs no new API (`Ctr.xor` and
`BlockCtr.xor` are concrete; a borrowed `Bytes` calls the concrete
type); std/http gets a concrete coder path (gzip, deflate, brotli) that
`BodyWriter.write` calls directly, the function form kept for custom
coders, built with step 3 so its tests run against the rule.

Outcome (owner, xw decision #896, 2026-12-14): the std/http concrete
coder piece is dropped. Measured with step 3's rule (a program writing
a `with_bytes` view to an http body, built and checked): `Ctr.xor`
passes, `KeyStream.xor` and `BodyWriter.write` are refused, and
`BodyWriter.write` keeps its `Bytes` with no coder too: its `put` hands
the bytes to `hserve.sink_write`, queued until the connection sends
them (in a wasm component, `list.push` into the response buffer), and
both consume it (put's argument is owned after reference counting). A
concrete coder path would not make `write` borrow, so with_bytes data
into an http body costs one copy either way: write `w.write(b.clone())`
inside the function, the copy a sink that copied would make itself. The
escape rule stays.

## Build order (once the owner approves)

1. (a): the owner word, `alloc`, `into_mut_bytes`, `to_bytes`,
   `is_zero`. Tests: a slice outliving its parent window, the block
   freed after the last window (heap statistics), `is_zero` at each
   alignment and length.
2. (b) and (g): goldens on arm64 (LSE and the loop), amd64, riscv64
   and LLVM; a stress test of `fetch_add_u64` from 8 tasks (an exact
   sum); XO-F011 tests.
   As built (step 2): one intrinsic, `rt.mem_rmw(a, off, op, x, y, w)`
   (op 0 swap, 1 add, 2 compare and swap; w 4 or 8; the old value zero
   extended), lowered inline by compiler/arm64 calls.xo mem_rmw (darwin
   swpal, ldaddal, casal; linux LSE or an ldaxr/stlxr loop by xo_lse,
   else libgcc's `__aarch64_*_acq_rel`; x86-64 xchg, lock xadd, lock
   cmpxchg; riscv64 amoswap/amoadd .aqrl and an lr/sc loop, a 32 bit
   result cleared above bit 31) and compiler/llvm (atomicrmw, cmpxchg
   seq_cst). The typed relaxed accesses reuse 0817's `rt.mem_load_ord`
   and `rt.mem_store_ord`. Goldens mutbytes_rmw (8 tasks, exact sums)
   and mutbytes_rmw_align.
3. (c) `with_bytes` and its escape rule: an error pattern test for each
   escape route and a passing case for each copy.
4. (d) `SharedMem` and (e) `write_mut`/`write_shared`.
5. (f) only after its measurement.

visor's port of the shim groups is xo-ai-1's: surfaces, gathers and the
zero test after step 1 (they need only (a) and 0819), descriptor reads
after step 3, device tasks sharing guest RAM after step 4.

## Alternatives

- **Make `NumBuf[UInt8]` the shared buffer** (atomics and a borrowed
  view on it). Rejected: it ends `NumBuf`'s single writer contract,
  which `freeze` and the optimizer rely on, or gives `NumBuf` two
  meanings by `T`.
- **A new `OwnedMem` type beside `MutBytes`.** Rejected: every 0817 and
  0819 operation twice, and code taking both kinds of memory needs
  both.
- **`with_bytes` without an escape rule, a runtime check instead.**
  Rejected: a `Bytes` is a view with no header to poison, and a check
  on every read of every `Bytes` costs every program.
- **A copyable `MutBytes` instead of `SharedMem`.** Rejected:
  `with_bytes` and `read_ranges` destinations rely on one holder.
- **Keep the gathers and surfaces in C.** The audit's starting point:
  two copies a frame, and C that the Xo tools (memory checks, the race
  detector, coverage) cannot see into.

Amended by 0834 (2026-12-18): MutBytes exists on wasm (wasip1 `use c`, decision 0759); its wasm notes here no longer hold.
