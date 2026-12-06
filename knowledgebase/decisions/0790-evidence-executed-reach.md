# 0790: function coverage (XO_FNHIT), and std evidence stale by executed reach

Status: Proposed 2026-12-06 (xo-lang-2, task #874; amends 0789). Until it is accepted and the compiler part lands, evidence keeps 0789's linked reach.

## Context

Decision 0789 marks a std evidence row stale when the module's own code
changed, or when a runtime file (`// owner: rt`) whose functions the row's
program links changed. Linked is still wide: every program links the
runtime's crash and trace path. On 2026-12-06 all 59 interop, scaling and
invariants rows still to rerun were stale under 0789, every one of them
through std/native/llrt/unwind.xo (`lookup_frame`, changed by 8af66ebffa,
a 4-way frame cache). Even at function level (the changed functions
against each program's function labels) all 59 stayed stale: every
program contains `unwind.lookup_frame`. A rerun done today goes stale at
the next unwind.xo commit (two in 8 hours on 2026-12-05 and 06).

Linked is not run. `lookup_frame` runs only when a fault unwinds (task
isolation, a recovered fault, a traceback). A row whose runs never fault
never executed it, and its result could not have changed through it. The
lead (2026-12-06) asked for executed reach instead of exempting unwind by
name: a row whose cases do fault and recover does run it.

## Measured (2026-12-06)

A scratch probe put a one-shot breakpoint on every runtime function and
recorded each one's first hit, passing every signal to the program
(lldb on the Mac through `XO_TEST_EXEC`; gdb in a scratch Linux container
for the fault workloads). Notes:
~/xo-lead/notes/xo-lang-2/874-executed-reach-2026-12-06.md.

| run | rt functions linked | executed | changed functions executed | plain | probed |
|---|---|---|---|---|---|
| otp interop (Mac) | 731 | 172 | none | 107 s | 107 s |
| x509 interop (Mac) | 1008 | 219 | bigmod.redc_at, bigmod.mac_row_gen | 9 s | 17 s |
| asn1 interop (Mac) | (not counted) | 175 | none | 10 s | 9 s |
| bench/perf/fault none (Linux) | 755 armed | 156 | lookup_frame: no | 2 ms | 1227 ms |
| bench/perf/fault isolate, 20,000 faults (Linux) | 755 armed | 173 | lookup_frame: yes | 16 ms | 1253 ms |
| bench/perf/fault defer, 20,000 faults (Linux) | 755 armed | 177 | lookup_frame: yes | 37 ms | 1415 ms |

Under executed reach otp and asn1 interop would be fresh and x509 stale
(it runs bigmod's changed functions; correctly a rerun). The fault
control shows the record catches the unwinder exactly when faults run.
Only Linux unwinds through llrt/unwind.xo (macOS uses libunwind with the
Xo personality, decision 0221), so a row's executed set is recorded on the
host it ran on. Not measured: the other 56 rows. Their bound under
executed reach is the 23 rows that link bigmod's changed functions plus
the rows whose runs fault on Linux.

A debugger is the wrong tool for evidence runs: the hosts have no gdb or
perf, host 3's lldb lacks its Python library, a breakpoint probe costs
about 1.2 s per process (a module test run starts one per test), and the
owner decides host installs (no gdb installs, lead 2026-12-06).

## Decision (proposed)

1. **Function coverage, `XO_FNHIT`** (a compiler and runtime feature,
   general purpose): a program built with `XO_FNHIT=1` (and `xo test` with
   it set) gives each function a hit byte, set on entry (one store, no
   lock), and at exit writes the names of the functions that ran to
   `XO_FNHIT_OUT` (a path, `%p` for the process id; the default
   `xo-fnhit-<pid>.txt` in the working directory), one per line, sorted.
   All functions, std and the program's own, so it also serves coverage,
   dead-code checks and test selection. Every native backend and OS. A
   process that dies by a signal it does not handle writes nothing; the
   record is then incomplete, and stdproven treats a missing file as
   "unknown".
2. **Evidence**: every stdproven evidence run sets `XO_FNHIT=1` and
   records the runtime functions its runs executed (the union over its
   processes, `// owner: rt` files only) in a header `ran:`, as
   `FILE: fn, fn, ...` groups. The release check (stdcov -release, reach)
   then marks a row stale through the runtime only when a function in its
   `ran:` list changed in code since the evidence's commit (a changed line
   mapped to its enclosing function; a changed top-level constant to the
   functions that use it; any other top-level change to every function of
   the file). The module's own code still stales on any change (0789 rule
   1).
3. **Until then**: a row without `ran:` keeps 0789's linked reach
   (`reach:`), and a row without either keeps the rt rule.

## Consequences

- One runtime commit stales only the rows whose runs executed what it
  changed: an unwinder change stales the rows that fault, a bigmod change
  the rows that do RSA or big-number work.
- A hit byte per function costs one store on each call; to be measured
  with `xo bench --ab` (decision 0340) before evidence runs use it, with a
  budget of a few percent on the evidence programs.
- The `ran:` header grows by a few hundred names per row; stdproven writes
  it, nobody edits it.
- An evidence run that misses a path (a case that would fault on another
  seed) records what that run did, as its pass already does: the
  evidence claims what ran.
- The compiler part (the hit bytes, the exit dump, `xo test` passing the
  variable through) is Xo Lang 1's area; the lead files it once this is
  accepted. The stdproven and stdcov parts are xo-lang-2's.

## Alternatives

- Exempt the unwinder (or the crash and trace files) by name: unsound, a
  row whose cases fault does run it (lead, 2026-12-06).
- Freeze evidence per release tag: hides the change instead of measuring
  it.
- A debugger probe on the hosts (lldb or gdb breakpoints): works (the
  table above) but needs host installs, costs about a second per process,
  and differs per OS.
- A sampling profile (`XO_PROF=cpu`): misses functions that run briefly,
  so it would call a row fresh that executed a changed function.
- Keep 0789's linked reach: sound, and today every runtime commit to a
  file every program links stales every row.
