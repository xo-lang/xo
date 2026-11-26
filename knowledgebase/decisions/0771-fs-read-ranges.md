# 0771: Concurrent positional reads into existing memory (fs.read_ranges)

Status: Proposed, stage 1 built (Xo Lang 1, 2026-11-26, task #977). The
owner approved the shape on 2026-11-26 (xw ask #414, decision #415: "go
with your recommendations"); xo-ai, the first user, confirmed it point
by point the same day (its needs are in Context). This file is the plan
the stages follow, and each stage records what it built here.

## Context

examples/llm/metal loads model weights by reading many ranges of many
files straight into GPU buffers. Xo cannot say that today:

- `File.read_at(offset, max)` (spec/std.md section 3.1) returns new
  `Bytes` for one range. The bytes are then copied into their place, and
  ranges are read one at a time.
- So the example does it in C (examples/llm/metal/xometal.m,
  `xg_fread_add`, `xg_fread_run`): each path is opened once with
  `F_NOCACHE`, a read is queued as (destination pointer, descriptor,
  offset, length), and the queue is run with `pread` loops on the
  system's threads (`dispatch_apply`, up to the cores). A second form,
  `xg_fread_start`, `xg_fread_poll` and `xg_fread_join`, runs the queue
  behind the caller: one `step()` starts the reads and returns, later
  steps poll, and the step that needs them joins.
- `use c` skips what would hand Xo the destination: a `void *` result
  and a mutable buffer are not bound (spec/core.md 4.5). `View[T]`
  (decision 0754) is read only, `NumBuf[T]` owns its memory, and
  `std/region`'s `Region` is a mapped file.

What the first user needs (xo-ai, 2026-11-26, notes
p976-977-xo-ai-answers.md):

- a destination that is "buffer B from `at` for n bytes" of a Metal
  shared buffer (up to 4 GB, alive for the model's life);
- single ranges over 1 GB (1.27 GB today), so a short read continues;
- 62 files opened once, or 2 to 4 shards;
- the file cache bypassed (the pool is the copy kept), per file;
- no order among ranges, all done at return;
- a handle that can sit in a struct across many calls, with a poll that
  never blocks and a blocking join that returns the error;
- sizes: a model load is about 1,300 ranges and 13.7 GB in one call; a
  pre-fill batch about 1,100 ranges and 2 GB; with every expert held,
  tens of GB in on the order of 10^5 ranges (its estimate);
- speed on the owner's Mac with `F_NOCACHE`: a 35 GB pre-fill in 3.9 s
  (about 9 GB/s), and a miss batch of 1 to 60 ranges of 1.6 to 3.2 MB at
  about 1 ms a range.

## Decision

1. **A writable window over existing memory: `MutBytes`.** A length and
   an address the program does not own. It is move only, cannot be
   copied or frozen into `Bytes`, and its surface is small: `len()`,
   `slice(at, n)` (a fault outside it), and being a read's destination.
   It is made only by a `use c` binding: a C function returning by value
   a struct of exactly a non-const pointer then an integer (`struct {
   void *p; int64_t n; }`) binds as a `MutBytes`, the mutable twin of
   the const struct that already binds as `Bytes` (which copies the
   bytes; this one does not). Its lifetime
   is the C side's promise, which is what `use c` (the `ffi` effect, a
   vouch for a dependency) already stands for. No Xo code can make one
   from an integer.
2. **`fs.read_ranges`.** In std/fs:

   ```
   struct ReadReq { file: File, offset: Int, dst: MutBytes }
   fn read_ranges(reqs: List[ReadReq]) -> () ! FsErr uses fs.read
   ```

   Every request reads `dst.len()` bytes at `offset` into `dst`, short
   reads continued; the file ending first is an error. The ranges are
   read concurrently on the runtime's blocking pool, with no order among
   them, and the call returns when all are done. On a failure the error
   names the request (its index, the file, the offset) and the other
   requests may or may not have been read. Two requests whose
   destinations overlap are the caller's mistake and are not checked
   (the result is some interleaving of the two).
3. **The cache bypass is a property of the open file.**
   `fs.open_direct(path) -> File ! FsErr uses fs.read`: reads through
   this handle do not go through the OS file cache (`F_NOCACHE` on
   macOS; `O_DIRECT` on Linux, where an offset, a length or a
   destination that is not aligned as the file system asks is an error,
   never a silent cached read; Windows `FILE_FLAG_NO_BUFFERING` with the
   same rule). A platform without one is an error at open.
4. **Reads behind the caller: `fs.start_ranges`.**

   ```
   struct Reads {}                                  // move only
   fn start_ranges(reqs: List[ReadReq]) -> Reads uses fs.read
   fn (r: Reads) done() -> Bool                     // never blocks
   fn (r: Reads) join() -> () ! FsErr               // waits; the error read_ranges gives
   ```

   A `Reads` can be a struct field and outlives the function that
   started it. `done()` is true once every request has finished or one
   has failed; `join()` after that returns at once. Dropping a `Reads`
   without joining waits for its reads (the destinations must not be
   freed under a read). `read_ranges(reqs)` is `start_ranges(reqs)
   .join()`. This is a std type on the blocking pool, not a task in a
   scope, because the engines keep it across calls with no scope open
   that long.
5. **Targets.** Native first: `pread` on the blocking pool's threads
   (`ReadFile` with an offset on Windows). `preadv` and io_uring are
   later steps, taken only with a measurement. A wasm build is a
   compile-time error at the call.
6. **The bar.** The shim's `xg_fread_add`, `xg_fread_run`, `start`,
   `poll` and `join` are replaced in examples/llm/metal with no speed
   loss, shown by `xo bench --ab` or the guarded model rows (xo-ai's
   numbers above are the ones to match).

## Stages

1. `MutBytes` in the prelude and the `use c` binding of the non-const
   struct result (compiler: the binder, the checker's move-only rule,
   each backend's result lowering). Tests: a C file handing out a
   window, a fault outside it, a copy refused at compile time.
2. `fs.open_direct`, `ReadReq`, `read_ranges` on the blocking pool.
   Tests: many ranges of several files against `read_at`'s bytes; a
   range over the file's end; a failed request named; a range over 2 GB
   on a sparse file; a short read continued (a pipe-backed fake is not
   possible for pread, so a fault-injection hook in the runtime's read
   loop).
3. `start_ranges`, `Reads.done`, `join`, and the drop rule. Tests on
   the deterministic scheduler and on real threads.
4. The example moves from the shim to std, with the `--ab` rows; the
   shim's entries are deleted.

Each stage updates spec/std.md, spec/core.md (the binding), std/changes
and the CHANGELOG in its own change.

## Stage 1 as built (2026-11-26)

- `MutBytes` is two words, the address and the length (std/native
  prelude.xo; `struct MutBytes {}` with `len` and `slice` in
  std/prelude.xo, documented `@move_only`). It is not built from
  `Bytes` chunks as `std/region`'s `Region` is: a `Bytes` over memory
  the heap did not make needs a header in front of the bytes (a mapped
  file's view lives inside its own mapping, sysio.xo map_file), and a
  GPU buffer has no room for one. So a window has no 4 GiB bound and
  needs no chunking.
- The binder (compiler/cli/bind gen.xo `mut_struct`, result kind
  "mutbytes") emits the adapter of a struct result: the C value stays in
  a thread local slot and two readers return its pointer and its length
  (0 for a NULL pointer or a negative length), which the existing
  lowering of a C call's struct result builds the value from. No
  backend changed.
- Tests: internal/llvm/testdata/golden use_c_mutbytes (a window, a
  narrower one, an empty one for NULL and for a negative length; LLVM
  and arm64 goldens) and use_c_mutbytes_fault (a slice outside the
  window is a fault). Passing a window to two calls is `XO0510`, the
  move-only rule (seen by hand; no test of its own yet).
- Not built yet: nothing writes through a window (stage 2's
  `read_ranges`), and a wasm build of a program using one is untested.

## Consequences

- The first std call that writes into memory Xo does not own. The
  unsafety is where it already was: in the `use c` line that hands out
  the window.
- `MutBytes` is also what decision 0748's mutable buffers need (`use c`
  out buffers, task #736); that work should bind them as this type
  rather than add another.
- Model loading in the example stops depending on Objective-C for file
  reads, and other programs get the same primitive (databases, tools
  that fill a mapped or shared buffer).
- The blocking pool gets large batches: 10^5 requests in one call must
  not make 10^5 threads or 10^5 queue allocations a request; the batch
  is one job that workers take requests from.

## Alternatives

- **A raw pointer and length in the call** (`read_ranges` taking
  integers behind a capability). Smaller, but any integer becomes a
  write target and the signature says nothing; the owner chose the safe
  view (decision #415).
- **A builder with add and run, as the shim has.** Hidden global state,
  one queue a process; a list of requests is the same thing as a value.
- **Paths with an internal descriptor cache.** Hides open failures and
  descriptor lifetime; the caller opens 2 to 62 files once.
- **A spawned task calling `read_ranges`.** Fits the join, but the
  engines hold the reads across many `step()` calls with no scope open
  and need a poll that never blocks (xo-ai, 2026-11-26); a scope as long
  as the model would work but puts scheduler structure where a handle
  is meant.
- **The bypass as an argument of each read.** xo-ai needs it per file
  only, and on Linux it is a property of the descriptor.
- **Mapping the files instead (std/region).** The destination is GPU
  memory that must hold the bytes; a mapping would still be copied, and
  through the file cache.
