# 0796: smaller fault stubs in the native backends

Status: Accepted 2026-12-07 for part 2, as an inline record (owner, xw decision #768; layout B by the lead the same day). Part 1 not built: only if the innermost frame's exact line and decision 0268's variables come from the record. (xo-lang-1, task #1662)

## Context

Every check the native backends keep (overflow, index, shift, divide by
zero, conversions) branches to its own out-of-line stub
(compiler/arm64/emit.xo, the IF_HAS_FAULT exit). A stub is: a frame
record in a leaf function, the caller saved registers that hold
variables at the fault (decision 0268's addendum: a fault report shows
them), the fault's arguments (the operands, the operator, the source
file as an adrp and add, the line and the column), `bl
xo_x_fault_raise_KIND` with the landing pad's call site when one
applies, and `brk #1`. Its return address is the traceback's innermost
frame, so it gets its own line row and its own variable locations
(DvStub).

Measured on darwin/arm64 at 8fadcfbd1a, bench/perf programs built with
`xo build` (objdump, every `bl xo_x_fault_raise_*` with its straight
line code back to the previous branch or stub):

| program | native __text | fault sites | stub bytes | share | LLVM __text | LLVM fault blocks |
|---|---|---|---|---|---|---|
| text | 678,120 | 3,071 | 138,528 | 20.4% | 511,920 | 1,178 sites, 39,980 bytes |
| bufio | 481,840 | 1,948 | 87,244 | 18.1% | 470,824 | 882 sites, 30,356 bytes |
| httpparse | 2,499,836 | 6,055 | 265,456 | 10.6% | 2,706,252 | 2,587 sites, 86,752 bytes |

A native stub averages 11.0 to 11.3 instructions. LLVM's are 8.4 to 8.6
and fewer: its simplifycfg sinks fault calls into blocks shared by
several checks, with the differing arguments as phis set in each
predecessor (task #1653's estimate: text keeps 2082 overflow checks
after O2 but 1453 fault calls).

## Decision

To be decided by the owner; two parts, either or both.

1. Shared tails. Within a function, the stubs of one fault kind and one
   landing pad (or none) branch to one tail that holds the file's adrp
   and add, the `bl` and the `brk`; each site keeps only its own moves
   and a `b`. Estimate from the disassembly (3 instructions saved a
   site beyond each group's first): text 31,356 bytes (4.6% of
   __text), bufio 19,260 (4.0%), httpparse 58,320 (2.3%).
2. A pc table for fault positions, as Go finds a panic's line: a site
   passes only its operands; the fault entry reads the operator, line,
   column and file from a table keyed by the return address (about 8
   bytes a site in read-only data). Estimate (the position moves found
   before each `bl`, less 8 bytes a site): text 35,204 bytes net
   (5.2%), bufio 24,292 (5.0%), httpparse 64,492 (2.6%).

Together roughly the sum less the file adrp and add counted in both
(about 8% of text's __text). Each needs a build and a measured __text
row with the LLVM column beside it before it is accepted (the owner's
code-size rule); the estimates above are not that measure.

## Part 2 as built (2026-12-07)

Two layouts were weighed (notes/xo-lang-1/t1653/pctable-design.md,
outside the repository):

- A, a table in read-only data keyed by the return address, in a new
  section that four linkers and their dead-strip passes would place and
  keep. It moves bytes out of __text more than it removes them: about
  -49 KB of __text on text but about -12 KB of file.
- B, built: the record right after the stub's `brk #1`, at the return
  address plus 4. No key, no section and no linker change; dead stripping
  keeps it with its function. Chosen by the lead under the owner's
  approval: the smaller file, and tracebacks and 0268's locals unchanged.

A stub on arm64 Mach-O and ELF (compiler/arm64 emit.xo pos_record, pass
`fault_rec`, off with `XO_PASSES=-fault_rec`) moves only its operands
and calls `xo_fpos_KIND`, a thunk sched.xo emits once a program: `add xN,
x30, #4` (N the kind's integer arguments) and a branch to the runtime's
`fault_raise_KIND_at` (std/native/llrt/cabi.xo), which reads two words:
the file name's offset from the record and `line << 12 | column`. A line
past 2^20 - 1 or a column past 4095 keeps the argument moves, so a
reported position is always exact. The return address stays the stub's,
so the landing pad's call site, the stub's line row and its variable
locations are as before; lldb's backtrace from fault_raise_overflow_at
names the faulting line and column (inlined frames included).

The file field is a 32 bit difference across sections. Xo's assembler
writes it as an ARM64_RELOC_SUBTRACTOR and UNSIGNED pair (Mach-O) or
R_AARCH64_PREL32 (ELF); clang's Mach-O writer accepts the pair only with
a non-temporary symbol earlier in the file names' section, so on darwin
the position texts moved from __cstring to __TEXT,__const behind a local
`lxo_NSlocs` anchor. windows/arm64 keeps the moves: Xo's PE linker has
no arm64 REL32. The amd64 and riscv64 emitters are unchanged.

Measured at the change (darwin/arm64, `xo build`, XO_BACKEND_CACHE=off;
records off is XO_PASSES=-fault_rec with the same xo):

| program | __text off | __text on | file off | file on | LLVM __text | LLVM file |
|---|---|---|---|---|---|---|
| text | 678,260 | 654,356 (-3.5%) | 3,816,847 | 3,800,334 | 511,920 | 2,405,056 |
| bufio | 481,980 | 467,060 (-3.1%) | 2,635,855 | 2,619,342 | 470,824 | 1,582,032 |
| httpparse | 2,499,976 | 2,452,200 (-1.9%) | 9,527,903 | 9,478,366 | 2,706,252 | 7,021,232 |

linux/arm64 (host 2), the fault test program: .text 508,932 to 492,268
(-3.3%), 2,174 stubs with records and none left with moves. A file
shrinks less than __text where Mach-O pads its segments to 16 KiB pages.
Disassemblers (objdump, lldb) show a record as two undefined words and
decode the next stub correctly (arm64 instructions are fixed width).
Test: internal/arm64 TestFaultPosRecord (each kind with a record, a
column past 4095, records off against on, the assembly of each arm64
target).

## Consequences

- Part 1 changes what a traceback's innermost frame is: a shared tail
  has one return address for several sites, so its line row and its
  variable locations (DvStub, decision 0268) can no longer be per site.
  The fault's own message keeps the exact position (its arguments), but
  a debugger's view of the faulting frame would point at the tail. A
  site's saves differ, so they stay in the site, before its `b`.
- Part 2 changes how a fault finds its position (the runtime's
  fault_raise_* entries, std/native/llrt/cabi.xo, and the wasm and
  LLVM backends' conventions if they follow), and adds a table the
  linker keeps sorted by address; a stub's return address stays its
  own, so tracebacks and decision 0268's locals are unchanged.
- Neither changes which checks run or their cost on the fast path: the
  stubs are cold code. The gain is size (instruction cache and binary
  size), not checks.

## Alternatives

- Keep the stubs as they are: 10% to 20% of __text on these programs.
- Merge only stubs that are identical (same arguments and saves): rare,
  since the line and column differ per site.
- Fewer checks (the native range analysis, task #1662's other half):
  each removed check removes its stub too.
