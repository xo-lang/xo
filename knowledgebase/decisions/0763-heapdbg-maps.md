# 0763: XO_HEAPSTATS=maps, every live mapping by owner

Status: Accepted (owner, 2026-11-24, xw decision #386, ask #382: as a
mode of the existing report, `XO_HEAPSTATS=maps`, not a new variable;
task #817 builds it). Proposed by Xo Lang 1 on 2026-11-23 as
`XO_HEAPDBG=maps`; asked for by the owner on 2026-11-23 from the agent
survey.

## Context

When a native program's resident size is larger than its heap explains,
nothing says where the rest is. `XO_HEAPSTATS` (toolchain.md) reports
the heap by size class, its waste and its free pages, all inside the
heap's own chunks. The runtime also maps memory in more than twenty
other places (std/native/llrt: the heap's arenas in heapos.xo, the
pool's lists and big blocks in pool.xo, task stacks, thread areas and
signal stacks in libcthr.xo and cabi_nolibc.xo, the profiler's, the
tracer's, the crash handler's and the unwinder's buffers, rand's page,
sysio's file maps), and a `use c` library or the C allocator maps more
that Xo never sees. Agents chasing a footprint (notes/xo-4c/t763, the
0756 census) have read `/proc/self/maps` by hand and guessed the owner
of each range.

## Decision

`XO_HEAPSTATS=maps` (native backends; linux and darwin first, then
freebsd) prints every live mapping of the process with its size and
owner, and the totals per owner, on stderr:

- at exit: where `XO_HEAPSTATS`' report runs (process.xo exit, and
  entry.xo after main returns);
- on SIGQUIT: in `xo dump`'s output (decision 0251, dump.xo), so a
  running server can be asked without stopping it.

### Owners

Each runtime mapping site records its range in a fixed table when the
variable is set, and removes it at its unmap:

| owner | sites |
|---|---|
| `heap` | heapos.xo arenas and chunks |
| `region` | heapos.xo region (XO_HEAP_REGION) blocks |
| `list` | pool.xo list storage and big blocks |
| `stack` | task stacks, thread stacks, signal stacks (libcthr.xo, cabi_nolibc.xo) |
| `tls` | thread areas (cabi_nolibc.xo) |
| `file` | std's file maps (sysio.xo) |
| `rt` | the profiler, tracer, crash handler, unwinder, rand |

The table is a static array (4,096 entries, no allocation, appended
under the runtime's existing spin lock; a full table is counted and
said in the report). With the variable unset no site records anything:
one load and branch per mapping, which is a system call anyway.

Ranges the table does not name come from the system's own list
(linux: `/proc/self/maps`; darwin: `mach_vm_region_recurse` through
libSystem) and are named from it: `binary` (the program's image),
`lib` (a shared library's image, its path), `c` (anonymous memory no
Xo site mapped: the C allocator and `use c` code), `other`.

### Report

```
xo heapstats maps: 41 mappings, 312.4 MiB mapped, 188.0 MiB resident
  owner    mappings  mapped     resident
  heap           12  256.0 MiB  160.2 MiB
  list            9   32.0 MiB   18.1 MiB
  stack          10    2.5 MiB    0.3 MiB
  c               4   16.0 MiB    8.9 MiB
  ...
  0x7f0a3c000000 +16.0 MiB rw- heap   resident 12.1 MiB
  ...
```

Resident sizes come from `/proc/self/smaps` (linux) and the region
info's resident pages (darwin); `--json` style output is
`XO_HEAPSTATS=maps,json` (one object per mapping, then the totals), for
agents.

### Tests

- A golden program (internal/arm64 and internal/llvm goldens, linux
  and darwin) that allocates a large List, spawns tasks and maps a
  file, run with `XO_HEAPSTATS=maps,json`: every owner it used appears,
  and the totals equal the sum of the rows.
- A `use c` golden whose C code mallocs 64 MiB: the `c` row holds it.
- A unit test of the table (record, remove, full) in std/native/llrt.

### As built (task #817, 2026-11-24)

- The table is std/native/llrt/maptab.xo (static word 136, 4,096
  entries, mapped at start when the variable's value starts with `m`);
  the report is mapsreport.xo, run from entry.xo's heapstats (in place
  of the size class report) and after dump.xo's dump.
- Rows: each table entry that still lies in a range of the system's
  list, with its resident bytes from mincore; then the part of each
  system range no entry covers, named `binary` (the range holding the
  program's code), `lib` (another file on Linux, another executable
  range on macOS), `stack` (Linux's `[stack]`), `c` (anonymous or
  writable memory) or `other`. The kernel merges adjacent anonymous
  mappings, which is why a system range is split by the table and not
  named whole. An entry whose range is gone is left out, so a site that
  unmaps without telling the table costs nothing; heapos.xo's unmap and
  the pool's stack and guard unmaps do tell it.
- Sites recorded: heapos.xo map_os and map_aligned (`heap`), its region
  reserve (`region`), pool.xo's fiber stacks (`stack`) and guard blocks
  (`heap`), libcthr.xo's thread stacks on a static Linux binary
  (`stack`), sysio.xo's file maps (`file`), and the profiler's, the
  tracer's, the crash handler's, the heap profile's and the unwinder's
  buffers (`rt`).
- Not as proposed: no `list` owner (list storage is the heap's blocks,
  there is no mapping site of its own; the name stays reserved) and no
  `tls` rows yet: a static Linux binary's main thread area and 1 GiB
  main stack (cabi_nolibc.xo) are mapped before the table exists and
  show as `c`. macOS has no path for a range, so every image but the
  program's own is `lib` and the shared cache's reserved ranges are
  `other`. The `use c` golden (a 64 MiB malloc in the `c` row) is not
  written; cmd/xo TestHeapstatsMaps checks the runtime's owners, the 64
  MiB the program holds in `heap`, and that the totals are the sums.

## Consequences

- One variable answers "where is my memory" for a native program,
  including memory Xo did not map.
- Each mapping site gains a record and a remove call behind the
  variable; a new site that forgets it shows up as `c` or `other`
  (the golden's owner check catches the runtime's own).
- wasm has one linear memory and no mappings: the variable is ignored
  there, said in toolchain.md.

## Alternatives

- `XO_HEAPDBG=maps`, a variable of its own (the task's first name, and
  this record's until 2026-11-24): rejected by the owner for a mode of
  `XO_HEAPSTATS`, whose report already runs at exit, so there is one
  variable for the heap's reports.
- Only `/proc/self/maps` with no runtime table: no owners for Xo's own
  anonymous mappings, which are the ones in question.
- Wrapping mmap itself (one choke point): the sites call the system
  layer directly per OS (linux.mmap, freebsd.mmap, libcsys.mmap), and
  the owner is known only at the site.
