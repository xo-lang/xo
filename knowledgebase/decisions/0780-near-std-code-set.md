# 0780: The near-std code set

Status: Accepted (2026-12-02, Xo Lang 2, task #299; owner answer to
ask #596, xw decision #597: default off until its tests pass, then on
by default). The three conditions of #597 passed in the experiment
branch on 2026-12-02 (below) and hold in TestSepcompStdNearCode
(internal/arm64). Landed default off in 6a0a9cca89 (`XO_STD_NEAR_CODE=1`);
on by default since the next commit (`XO_STD_NEAR_CODE=0` turns it
off). Darwin only: the store link's guard is the Mach-O linker's; ELF
and COFF builds keep the full code set until theirs have one.

## Context

After a std edit, the near path (task #299, 9b3f0942f0) uses std's
stored variant and builds the edited modules and all their transitive
importers from source. Most importers did not inline an edited body,
so their compiled code in the stored variant is still right. On the
Mac, a first build of compiler/xo after a body-only std/base64 edit took
about 18.7 s with the 72 importers' code from source, and about 10.1 s
when only base64 was built from source (l2-299-nearset1, a hand set: the
timing ceiling). The importers must still be checked from source (a
narrower check set fails to check), but their code need not be built.

## Decision

- The code set. `XO_STD_NEAR_CODE=1` narrows the code built from source to
  the edited modules plus the importers whose per-file inline record
  (written with std's variant: per source file, the files whose
  functions it may inline or call as generic instances) names an
  edited file. The other importers are checked from source; their code
  comes from std's stored object. std's variant build writes the record
  beside its facts (KEY.inl, `XO_STD_INLINE_DEPS` names the path for
  `xo dev stdobj`; STD_CACHE_VERSION 4); sepenv.xo std_near_env computes
  the set (stdcache.xo std_near_code) and hands it to the build as
  `XO_SEPCOMP_CODE`, which cache_id holds. A missing record, or a record
  line of a file whose module the build does not check from source,
  keeps the full code set.
- The facts check. Importers in std's object were compiled against the
  variant's facts of the edited functions. Each from-source std
  function's facts are compared with the variant's (decision 0388's
  comparison, plus the body facts a caller reads: retle, immortal
  returns, faults). Any difference uses the full code set.
- Every path checks or falls back. A build path that skips the check
  (a program under the rc cache's 256-function floor, the cache off) or
  a changed fact sets `near_redo`: lowering and reference counting run
  again with the near build's full code set. Only those stages are
  repeated.
- Code-set functions stay alive. A narrowed build keeps every function
  of its code-set modules as a root (not instances or clones), so a call
  from std's object never links the object's stale copy. The store link
  has a guard: it fails with "near code:" when a live store atom defines
  a code-set symbol the program does not.
- On by default on darwin since the conditions below passed on main
  (#597); `XO_STD_NEAR_CODE=0` turns it off.

## The conditions (decision #597), experiment branch l2-299y, 2026-12-02

1. Folded constant (probe4: binary.get_u64_be directly and through
   std/cbor, whose code is in std's object). An edit that changes a fact
   (get_u64_be returns 0, so callers fold it) without the check printed
   the old value through cbor (l2-299-nearfacts1). With the check: the
   facts change is found, the build falls back, and its output equals
   the default build's (l2-299-nearfacts12). An edit that keeps the
   facts narrows (27 compared, 0 changed) and also agrees.
   TestSepcompStdNearCode holds both directions on main: get_u64_be
   returning 0 against the stored body narrows (gaining a known result
   is safe: cbor's stored code calls the function, whose code comes
   from source), and the body given back against a variant stored with
   the 0 falls back on the lost known result; both print the whole
   program's output.
2. Inlined helper (probe5: std/png, whose stored code inlines
   binary.get_u32_be). Two facts-preserving edits of the helper narrow
   (164 compared, 0 changed); png's code is rebuilt from the record,
   shows the edit, and equals the default build (l2-299-nearfacts13).
3. `XO_BACKEND_CACHE=verify`: probes 4 and 5, both edits, narrowed and
   default builds give the same output in all four pairs, and the
   narrowed builds have no inline verify warning (l2-299-nearfacts14).
   The default probe4 build's warning is task #1185, a main bug.

## Consequences

- 2026-12-14 (task #2163): a code set holding a runtime module (std/native/llrt) builds the full code set: the runtime's C ABI entries and its functions named by symbol (`rt.sym_addr`, `rt.fn_addr`) are the native module's, and a set holding part of the runtime split them (a heapos edit failed every darwin build; gotchas/std-near-code-runtime-module.md).
- compiler/xo's first build after a body-only base64 edit: 9.2 to 10.1 s
  narrowed against 13.0 to 13.2 s by default in the same runs
  (l2-299-nearrec2, nearrec4); second edits are unchanged (about 5.4 to
  7.8 s, load dependent).
- The std store gains the inline record and keeps per-function facts
  (a store format change: variants are rebuilt once).
- A wrong inline record gives stale inlined code; the facts check does
  not see it. `XO_BACKEND_CACHE=verify` compares against the full set,
  and the inlined-helper test guards the record.
- `XO_DUMP_FN` turns the backend cache off and so turns off the near
  path: a near-path bug cannot be dumped with it.

## Alternatives

- Prime the caches from a whole-std build: measured, no gain (the keys
  differ by module set).
- A narrower check set: modules then fail to check.
- Keep the full code set: correct, but the first edit stays near 18 s.
