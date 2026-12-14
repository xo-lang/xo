# 0771: Concurrent positional reads into existing memory (fs.read_ranges)

Status: Accepted (owner, 2026-11-26, xw ask #423, decision #427: accepted as built; the read-time gap to the C shim is task #982), stages 1 to 3 built (Xo Lang 1, 2026-11-26, task #977). The
owner approved the shape on 2026-11-26 (xw ask #414, decision #415: "go
with your recommendations"); xo-ai, the first user, confirmed it point
by point the same day (its needs are in Context). This file is the plan
the stages follow, and each stage records what it built here.

Moved 2026-11-30: the AI code this decision names lives in the private repository xo-lang/llm (task #1055, xw decision #516); its paths are written xo-lang/llm:PATH. The decision stays in xo.

## Context

xo-lang/llm:engine/metal loads model weights by reading many ranges of many
files straight into GPU buffers. Xo cannot say that today:

- `File.read_at(offset, max)` (spec/std.md section 3.1) returns new
  `Bytes` for one range. The bytes are then copied into their place, and
  ranges are read one at a time.
- So the example does it in C (xo-lang/llm:engine/metal/xometal.m,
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
   compile-time error at the call. (As built, wasm reads each range with
   `File.read_at`'s pieces instead: see "Stages 2 and 3 as built"; the
   wasm goldens use_c_read_ranges and use_c_mutbytes_fault pass since
   task #1063, 2026-11-30.)
6. **The bar.** The shim's `xg_fread_add`, `xg_fread_run`, `start`,
   `poll` and `join` are replaced in xo-lang/llm:engine/metal with no speed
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

## Stages 2 and 3 as built (2026-11-26)

Names: these are prelude names, not a `std/fs` module (`read_ranges`,
`start_ranges`, `open_direct` beside `read_mapped`). `open_direct(fs,
path)` is a function and not a method of `Fs`, which is an interface a
program can implement (decision 0307): a new method would break those.

- **read_ranges, two forms.** In a real run on a native target the
  requests go into one block (std/native/llrt fsops.xo: the descriptor,
  the address, the length, the offset and a direct flag a request) and
  threads take them from it one at a time (`pool.thread_run`, as many
  as processors but one a request at most, the caller's thread working
  too), each range read by a `pread` loop that continues short reads,
  at most 1 GiB a call. Nothing is copied. Elsewhere (a recorded or
  replayed run; wasm) each range is read with `File.read_at`'s pieces
  and copied, one request after another.
- **A test world's MemFs: supported since task #980 (below); at first
  it was an error.** Its files have no
  descriptor, and their reads are std/testing's, which a test binary
  reaches because the compiler routes `Fs` and `File` *methods* there
  (compiler/ssa testmode.xo); a prelude function is not routed, and the
  native prelude cannot call std/testing. So `read_ranges` and
  `start_ranges` answer a `MemFs` file with an error naming the limit,
  and `open_direct` is an error in a test world. Both were wrong before
  cmd/xo's TestReadRangesTestWorld found them: `read_ranges` answered
  "bad file descriptor", and `open_direct` opened the path on the real
  file system from inside a test world. Routing these three functions
  in test mode (and giving std/testing the window's address) is the
  follow-up.
- **Page aligned reads for a direct file.** xo-ai found (2026-11-26,
  xo-lang/llm:engine/metal xometal.m fr_read, gotcha gpu-weights-not-resident)
  that `F_NOCACHE` keeps a read out of the file cache only when the
  offset, the length and the memory are all page aligned; unaligned
  reads left about 40% of their bytes there, and a model run filled the
  cache until the GPU's weights lost their resident memory. So a
  request of a file from `open_direct` that is not aligned to 16384 in
  all three is read as the aligned span around it, 8 MiB at a time,
  into a page aligned bounce buffer and copied; an aligned one goes
  straight. The buffers are one mapping made before the threads start
  (8 MiB a thread, only when the batch has such a request; a thread
  takes one at its first), unmapped at the end.
- **open_direct** sets `F_NOCACHE` on macOS. Linux's `O_DIRECT` came in
  the next change ("Linux" below); every other system is an error.
- **start_ranges and Reads.** The same block, with a count of running
  threads that a joiner sleeps on (a futex word); the threads are
  detached (`pool.thread_start`). `done()` reads the count; `join()`
  waits for it, then gives the result and frees the block. There is no
  drop hook in the language, so Decision 4's "dropping a `Reads` waits
  for its reads" is not what was built: a `Reads` must be joined, and an
  unjoined one leaks its block while its threads may still write.
  xo-ai's use is one `Reads` in flight, which a blocking `read_ranges`
  on the same files may overlap; each call has its own block and
  buffers and the reads are positional, so that holds.
- **An error** names the request by index when the file ends first
  (`read_ranges: request 1: the file ends at offset 100, 5 byte(s)
  short of the range`); a failed system call gives the file's `FsErr`
  as any read does.
- **Tests.** internal/llvm/testdata/golden use_c_read_ranges, on the
  LLVM and arm64 goldens and the split build: ranges of two files into
  windows over a 64 byte and a 4 MiB C buffer (a 3 MiB range, an empty
  one, bytes outside the windows untouched, a range past the end); the
  same through a file from `open_direct` at an unaligned range, an
  aligned one and the file's tail; started reads asked after and
  joined, and an error at the join. Its output is the same on the copy
  form, which ran it before the direct form was written; nothing runs
  the copy form now (it needs a recorded run of a `use c` program).
  cmd/xo TestReadRangesTestWorld (testdata/read_ranges_testworld, an
  `xo test` of a `use c` module): the three errors a test world gives.
- **The cache, checked by hand** (notes p977-cachecheck.md, the Mac,
  one run each, 2.16 GB as 200 ranges of 10.8 MB at odd offsets of a 57
  GB file into odd addresses): through `open_direct` the file-backed
  pages grew by 0 MiB and pageins by 146; through `fs.open` by 2005 MiB
  and 126,190; 4 idle seconds moved them by 0 MiB and 96. The calls
  took 170 and 155 ms. Whether the files were out of the cache before
  is not verified.
- **Not done:** the bar (Decision 6): the example still uses the shim;
  xo-ai swaps it and runs its guard and model rows. Linux, Windows and
  FreeBSD direct opens. `preadv` and io_uring.

## Test worlds (2026-11-26, task #980)

`xo test` gives a program a `MemFs`, and a test binary reaches it
because the builders send `Fs` and `File` methods to std/native
testing.xo (compiler/ssa testmode.xo mem_fs_call). `read_ranges`,
`start_ranges` and `open_direct` are prelude functions, so they were not
sent there, and their native bodies ran against a file with no
descriptor (stages 2 and 3 made that an error naming the limit).

- compiler/ssa testmode.xo `mem_free_call` sends a call of one of the
  three, in a test binary, to testing.xo's `memfs_read_ranges`,
  `memfs_start_ranges` and `memfs_open_direct` (and under `xo test
  --real` through the real one, as for a method).
- `memfs_read_ranges` reads each range with the MemFs file's own
  `read_at` and copies it into the window; `memfs_start_ranges` makes
  the reads at once (a test world has one thread of time) and returns a
  `Reads` that is done, whose `join` gives their result;
  `memfs_open_direct` is the MemFs's `open`.
- testing.xo does not see a window's address or a `Reads`'s fields: the
  native prelude hands them out through `rt.mem_file_ranges_window` and
  `rt.mem_file_reads_of` (the `mem_file` names are the ones the builders
  already send to the prelude's `llrt_` functions).
- Test: cmd/xo TestReadRangesTestWorld (testdata/read_ranges_testworld):
  a MemFs file read into a window over C memory, a started read past
  the end whose error comes at the join, `open_direct` opening the MemFs
  file, and a real file's path not found from the test world.

## Linux (2026-11-26, task #977)

`open_direct` on Linux adds `O_DIRECT` to the descriptor's flags after
the open (`fcntl` F_GETFL, F_SETFL; std/native/llrt linux.xo
set_direct). The flag's value is the architecture's: 0x10000 on arm64,
the generic 0x4000 on x86-64 and riscv64. Linux enforces what macOS
only rewards: a read whose offset, length or memory is not block
aligned fails with EINVAL. `read_ranges`' reads of a direct file are
already aligned to 16384 (a multiple of every block size in use), so
they pass; a `read` or `read_at` of such a file may be refused, and a
file system with no direct reads (tmpfs) refuses the flag itself, which
`open_direct` reports as its error. No cached read is made in either
case. Test: cmd/xo TestOpenDirectReads (testdata/open_direct_read: an
unaligned and an aligned range through a direct file into C memory),
which runs on macOS and Linux and skips, with the system's message,
where the directory's file system has no O_DIRECT. Windows and FreeBSD:
still an error.

## Speed against the shim (2026-11-26, task #982)

xo-ai's first quiet comparison of its runs with the std reads against
its C shim (10 alternating rows): tokens equal and the file cache flat
on both, but 8.0% (Maya-XS) and 7.2% (MLX 4 bit) more time in reads.
The cause was one thing: each call mapped its bounce buffers and
unmapped them, and a new mapping's pages are zero-fill faults, so every
page read through a bounce buffer cost a fault, on every call. On the
same batches as the shim's own read routine (1,000 calls of 26 unaligned
ranges of 1.6 MB from a direct file, 41.6 GB; `/usr/bin/time -l`) the
std path took 2,519,477 page reclaims against 10,520, 42.2e9
instructions against 21.0e9 and 8.22 s of system time against 5.14 to
5.68 s.

A finished batch now leaves its mapping in one of two static words
(fsops.xo bounce_take, bounce_put; two for a start_ranges batch in
flight beside read_ranges calls) and the next batch takes it. A kept
mapping is as large as the widest batch that used it (processors x 8
MiB at most, plus a page); only the pages its threads touched are
resident. With it the same batches take 55,461 page reclaims and level
system time (4.96 to 5.47 s against the shim's 5.28 to 6.15 s), and wall
times that the shared machine cannot tell from the shim's (best of
three: 3,399 ms against 3,385 ms; 3,000 calls of 5 ranges of 1.7 MB:
2,541 ms against 2,556 ms).

Not built: running the batch on macOS's dispatch queue instead of
threads started each call. It removed the threads' instructions (12.3e9
against 12.9e9 for the small batches) but measured no faster there and
about 3% slower on the 26 range batches (best of three 3,491 ms), with
more system time. The shim's own reads dispatched as read_ranges does
(workers on one shared cursor) were level with the shim, so the cursor
is not a cost.

The calling thread reads (same day). xo-ai's paired rows on that commit
(5e36d521e9, a quiet window): the large batches (MLX 4 bit, about 26
ranges a call) were level, std's reads 0.7% under the shim's; the small
ones (Maya-XS, about 4.5 ranges a call, under a millisecond of work)
were not: 3,347 to 3,544 ms in reads against the shim's 2,936 to 3,010,
and the GPU's own time a run up by a quarter (975 to 1,195 us against
745 to 896). read_ranges started width - 1 helper threads and slept in
their join; only then did it read what was left. So a batch of N ranges
had N - 1 readers, no byte was read before a thread had started, and the
thread that would next wake the GPU was asleep behind a join. Now the
calling thread starts its helpers (start_ranges' detached threads,
counted in the batch block), reads with them, and waits on the count
when it is done. xo-ai's rows with that form (three rounds of shim,
main, this, the dispatch queue form): reads 2,999 to 3,041 ms against
the shim's 2,936 to 3,010 (within 1.5%), 16.2 to 16.9 tok/s against 14.7
to 16.5, GPU time a run 699 to 763 us. The dispatch queue form closed
the reads as well (3,023, 3,095 ms) but was slower overall (14.4, 15.0
tok/s), so the note above stands. The bench on the shared machine had
called the two forms level: its batches follow each other with no pause,
so its cores never rest, and the cost of the first start and of the
sleeping caller does not show (gotcha
busy-benchmark-hides-thread-start-cost.md).

Tests: cmd/xo TestReadRangesCallerReads (one range against two in one
call on a sparse file: about 2 times before, about 1 time now, 1.7
allowed) and TestReadRangesKeepsBounce (a child's page faults for 10
and 210 calls of one unaligned 2,000,001 byte range: 123 a call before,
under 8 after). The bar itself, xo-ai's paired rows in a quiet window,
is run on this commit. Gotcha:
fresh-mapping-per-call-faults-every-page.md.

### Writes and clones (task #2225, 2026-12-14)

The owner asked for the write side (task #2225, from xo-ai-1's visor
audit: visor's vhv_disk_write and vhv_apfs_clonefile were C).
`WriteReq{file, offset, src: MutBytes}`, `write_ranges` and
`start_write_ranges` with `Writes` (done, join) are this decision's
reads the other way: the same batch block (a request's flags word gains
a write bit), the same threads and wait, pwrite straight from the
window with a short write continued and no bounce buffer (a direct
file's unaligned write is the system's to take or refuse). The checks
File.write_at makes (open for writing, not open_append, no negative
offset) run over every request before any byte is written. A recorded
or replayed run, a program's own Fs and wasm write each window through
File.write_at a MiB at a time, copied; a test's MemFs has its own forms
(memfs_write_ranges, memfs_start_write_ranges). `clone_file(fs, src,
dst)` is a free function for the reason read_mapped and open_direct are
(an Fs method would break every program's own Fs; the lead confirmed
the name, xw message #1520): clonefile(2) on macOS, ioctl FICLONE on
Linux, dst new, and an error naming the limit anywhere else, never a
copy, so a caller that needs shared extents knows when it has none.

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
