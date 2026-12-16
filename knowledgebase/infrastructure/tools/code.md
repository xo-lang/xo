# Finding and writing code

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## Finding code (decision 0261)

- Use `xo def NAME`, `xo refs NAME`, `xo type FILE:LINE:COL`,
  `xo doc NAME` (a type's methods), `xo symbols [DIR] [--pub]` instead of
  grep, and to check a method exists before calling it (`Map.update`,
  not a guessed `update_or`). symbols lists the directory's own
  declarations (at a root with no .xo files, the directories below that
  have them); `--file=F.xo` or a .xo argument for one file,
  `--module=std/json`, `native/llrt/pool` or an import path for one
  module; `--dir=DIR`.
- Output is a record a line (decision 0386; not one huge line as
  `xo symbols --dir=compiler/ssa` once was): symbols
  `kind name  file:line  signature`, refs `file:line:col context`.
  `xo symbols [--dir=D] NAME` filters (substring, or `check_*`);
  `--limit=N` on symbols and refs; `--doc` adds doc comments; `--json`
  is JSON a record a line. Prefer NAME and --limit over a whole listing.
- A running `xo serve` answers repeated lookups in a module from cache
  until a file under the module root or std changes (decision 0283);
  without it each lookup checks cold (0.2 to 0.7 s on compiler/). A
  server started with `XO_SERVE_INPROC=1` also runs `xo test` for a
  client with `XO_SERVE_TEST=1` in a kept worker (about 0.5 GB).
- `xo api-diff [--json] MODULE REV [REV2]` (decision 0765): which top
  level declarations of a std module (`std/json`) or module directory
  changed since REV (to REV2, default the work tree), by tokens (docs,
  comments, layout, moves are no change). `surface KIND NAME: WHAT` for
  an exported surface change, `body KIND NAME` otherwise; exit 0 none,
  1 body only, 2 surface, 3 error. Std's export rule applies (a module
  std/merged.txt does not list exports every item; std/native is
  implementation). It tells whether a std diff needs a std/changes entry
  or a CHANGELOG Breaking line.
- Names (decision 0289, same in def, refs, doc, `xo query`): as code
  writes them: `check.Checker.check_dirs`, `Str.find`, `j.f` for
  `use std/json as j`, `main.f`, `std/tls.client`. A member is named by
  its type: `xo refs G.label` lists every `g.label(...)`,
  `b.g.label(...)` and `mk().label(...)`; `g.label` (a value) answers
  every member named `label` by name, not by `g`'s type, and says so
  (not the `Type.label` candidates). Only a two part `X.member` is
  answered by name; `mod.var.member` misses.
- Std and runtime modules load when named (`tls.client`,
  `pool.park_wait`), so `xo refs pool.park_wait` finds tasks.xo's call.
  A runtime name is qualified by its file (std/native/llrt/pool.xo);
  refs lists calls inside std and the runtime from a program's
  directory, `--dir=std/native` or `--dir=std/native/llrt` (each runtime
  file its own module, so bare `park_wait` lists pool's, poll's and
  tasks'). A miss suggests std functions of that name
  (`nosuchmod.park_wait` -> `pool.park_wait`).
- `--dir` may be a workspace or repository root: a module whose `use go`
  or `use c` binding is missing (examples/realtime-control) or whose
  requirement is not in the module cache is skipped and named
  (`"skipped"` in JSON, `note: skipped` in text). Two modules with one
  module path (`example.com/notes`) are checked once, the others named
  (`"same_path"`, `note: not checked`); look one up with `--dir`.
  `xo check`, vet and query check each on its own.
- Prelude names: an unqualified name is the program's own declaration
  first (`File` in the repository is compiler/parser's); write
  `prelude.File` (`prelude.Map.get`) for the prelude's. def and doc
  flag the shadowing: `note: the prelude also declares File, hidden here by the program's own: xo doc prelude.File`
  in text, a `"prelude"` key in JSON (cmd/xo TestDocPreludeHidden).
- A root's check skips every `testdata` directory (decision 0210), so
  goldens under internal/*/testdata are not searched; refs names them
  (`"testdata_skipped"`, `note: not checked`) and `xo refs --testdata`
  checks them. With XO_STD unset, lookups read the std of the tree
  --dir is in (a `std` holding prelude.xo, or a checkout's std/), not
  bin/../std.
- Speed: at a root, refs checks only modules that spell the name's last
  segment as an identifier, and only bodies that spell it
  (Checker.body_words); XO_REFS_SPELL=off checks all. With --testdata at
  the xo root `trim_prefix` (350 refs) takes 1.35 s and 1.0 GB,
  `json.decode` 0.8 s, `Str.contains_where` 0.46 GB. def, doc, symbols
  by name and query def, api, imports, deps check no body
  (Checker.decls_only; def 0.38 s at the xo root); query callers only
  bodies that spell the name; type FILE:L:C, query type and query
  effects check every body. XO_LOOKUP_EAGER=1 checks everything
  (TestAgentLookupsEager compares). Refs of a std name checks only std
  files that spell it (about 1 s for `find` or `push`). `xo refs A B C`
  answers several names in one check (JSON `{"results": [...]}`; exit 1
  when one has no answer): use it for sweeps. Last verified: 2026-10-26.
- `xo dev edges [--out=FILE] DIR`: every reference the checker resolves,
  one tab separated line each (enclosing function; declaration path,
  line, name; reference path, line, column, name), so
  `s.find_where(f)` resolves to `Str.find_where`.
  `scripts/stdcoverage -edges=DIR` scores the name scan against a
  directory of its .tsv files. A `use go` or `use c` program needs its
  binding first (else exit 1). The std graph is cached under
  `<backend cache>/edges/` (decision 0381; the first program after a
  std or xo change pays the full check); `XO_EDGES_CACHE=off` rechecks
  std every program, `XO_BACKEND_CACHE=verify` does both and compares,
  `XO_CACHE_STATS=1` says hit or miss. Last verified: 2026-10-30.
- `xo dev deprecations [--check REV]` (decision 0775): std's
  `// xo:deprecated` markers (`due` ones may go this minor);
  `--check v0.N.0` fails on a pub std declaration removed without a
  marker (TestStdChecks runs it). Last verified: 2026-12-01.

## Gate steps for code checks

- `evidence` (gatelib.sh gate_required_steps, for changes under
  std/evidence/MODULE/{stress,scaling,interop}/): each directory's
  main.xo builds, scripts pass `bash -n`, a Go twin (go.mod) passes
  `go vet` and `go build`. Evidence-row .md changes need no gate. Last
  verified: 2026-12-11.
- `pubtree` (gate-needs.txt, internal/repotest and top-level scripts/):
  internal/repotest and the target branch sweep in a clone of HEAD
  without the public mirror's left-out paths
  (scripts/publish-removed.txt, in step with the owner's publish.sh), so
  a test reading scripts/lead/ fails in the private gate. Last verified:
  2026-12-08.
- `darwin` (gate-needs.txt for std/native/llrt, std/native/rt*.xo,
  sys_darwin, compiler/macho, compiler/xo/stdcache.xo or sepenv.xo;
  about 1 minute): on the Mac run
  `HEAVY_CLASS=gate heavy.sh NAME bash WT/scripts/gatelib/darwin-step.sh WT`
  (darwin xobuild, near build smoke against the merge base's std,
  scripts/lead/darwin-cmd-tests.txt), then `PUSHQ_RAN_HAND="darwin: NAME"`.
  A linux gate prints a note and skips it even when named. A new proving
  step goes in gatelib.sh's GATE_PROVE_ORDER and gate.sh's named-step
  case arm, or public gates stop at "unknown step"
  (scripts/lead/gatesteps_test.sh). Last verified: 2026-12-14.
- `targetbr` (gate-needs.txt for std/native and std/llrt; about 15 s):
  `TestTargetBranchesExercised` (internal/repotest): a reached
  std/native branch only some targets take (folded
  `target.os`/`target.arch`, a `layer()`/`os()` number, a runtime layer
  variable) must run on a lane building one of them (laneDirs: all
  goldens on linux and darwin arm64 and linux/amd64,
  scripts/docker-amd64-sample.txt on Windows, riscv64's goldens, wasm
  goldens minus wasm_unsupported). `TestWasmNativeOnlyGuarded`: no rt.*
  call wasm lacks (and arm64 and llvm lower) built for wasm unguarded.
  Allow lists: internal/repotest/testdata/target_branches_allow.txt
  (`FILE FUNC TARGETS # REASON (#TASK)`, or `* * TARGETS` for an
  unscheduled lane) and wasm_native_only_allow.txt. Run:
  `XO_TARGETBR_SWEEP=1 XO_CLI=bin/xo XO_STDCOV_JOBS=8 go test -run 'TestTargetBranchesExercised|TestWasmNativeOnlyGuarded' ./internal/repotest`;
  `XO_TARGETBR_WHY=FILE:FUNC[,...]` logs the call chain per lane. A
  miss: add a golden reaching the branch to the lane's list (Windows:
  try it with `OFFLOAD_ENV=offload-win.env amd64-run.sh REV NAME GOLDEN...`,
  about 10 s).

## Editing and checking

- `xo edit [--dry-run] rename OLD NEW` renames functions, methods,
  constants, types, fields, enum variants (`Type.member`) and interface
  methods (`Iface.m`, with every implementation) everywhere; a Json or
  SqlRow field keeps its wire key (`new as "old"`); `--dry-run` prints
  a diff. Last verified: 2026-10-21.
- `xo check --wip DIR` mid-edit: unused bindings and imports (XO0110)
  and unused values (XO0209) are warnings; check without it before
  reporting done (decision 0293).
- `xo check --support DIR` for code a native build compiles: plain
  `xo check` accepts what native backends reject (XO1201, e.g. a test
  struct converted to `Fs`; gotchas/test-fs-wrapper-not-native.md). It
  lowers every function and test block of DIR's modules (decision
  0523); in a workspace, other modules only for `DIR/...` or
  `--support-all`.
- `xo vet` takes a `.xo` file, a std directory (`xo vet std/native/llrt`),
  or `--std-module=M`.

## Writing low-level arithmetic

- Int word methods (decision 0260): `wrapping_add|sub|mul`,
  `wrapping_shl`, `shr_logical`, `rotate_right[32]`, `swap_bytes`,
  `mul_hi_unsigned`, `lt_unsigned`/`le_unsigned`, lowered like the
  rt.int_wrap intrinsics (spec/std.md). internal/repotest
  TestStdUsesWordMethods rejects `rt.int_wrap` and `rt.u64_mul_hi` in
  std outside the methods' bodies.
