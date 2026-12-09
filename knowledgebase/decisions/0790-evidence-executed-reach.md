# 0790: function coverage (`--cover=func`), and std evidence stale by executed reach

Status: Accepted 2026-12-06 by the owner (xw ask #745: "the first mode of Go-style coverage"; proposed by xo-lang-2, task #874; amends 0789). The compiler part is task #1627 (xo-lang-1); until it lands, evidence keeps 0789's linked reach. Amended by 0807 (Accepted 2026-12-08: own code stales a row only where its runs executed) and 0808 (Accepted 2026-12-09: `xo cover --func` and `--html` show a profile).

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

## Decision

1. **Function coverage, `--cover=func`** (owner 2026-12-06: the first
   mode of Go-style coverage, on `xo build` and `xo test`): each function
   gets a hit byte, set on entry (one store, no lock), and at exit the
   process writes the functions that ran to its coverage profile,
   `--coverprofile=FILE` (`%p` for the process id; `xo test` writes one
   per test process and merges them; default `xo-cover-<pid>.out` in the
   working directory). The profile starts with a `mode: func` line, then
   one `PATH FUNCTION` line per function that ran (the source file as the
   repository names it, the function's qualified name), sorted. All
   functions, std (std/native and llrt included) and the program's own, so
   it serves coverage, dead-code checks and test selection as well. Every
   backend (arm64, amd64, llvm, wasm) and OS. An environment form,
   `XO_COVER=func` and `XO_COVERPROFILE=FILE`, is honored by `xo test` so
   the evidence runners' scripts need no edit; the flag wins. A process
   that dies by a signal it does not handle writes nothing; the record is
   then incomplete, and stdproven treats a missing profile as "unknown"
   (the row keeps linked reach).

   **Next mode, `--cover=block`** (planned, same plumbing): a counter per
   basic block, Go's profile format (`mode: set` or `count`, `file:line.col,line.col
   stmts count`), and the statement percentage per package, as `go test
   -cover` and `-coverprofile` give.
2. **Evidence**: every stdproven evidence run sets `XO_COVER=func` (with
   a private `XO_COVERPROFILE`) and records the runtime functions its runs executed (the union over its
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
- The compiler part (the hit bytes, the exit dump, the flag and its
  environment form, per-backend tests, spec and CHANGELOG) is task #1627
  (xo-lang-1). The stdproven `ran:` recording and the stdcov rule are
  xo-lang-2's (task #874), built against the profile format above.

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
