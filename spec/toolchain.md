# Xo toolchain specification

The `xo` command, its diagnostics, debugging, and targets: sections 10
to 12 of the specification, numbered as before (decision 0830). The
language is `spec/core.md`; the standard library is `spec/std.md`.

## 10. Toolchain and diagnostics [P1]

### 10.1 Commands

| Command | Purpose |
|---|---|
| `xo build [--targets=all\|os/arch,...] [--no-gc] [--tzdata=embedded\|system] [--ci] [--release] [--debug-contracts\|--dbg\|--error-args\|--profile-support\|--trace-support=on\|off] [--debug-info=on\|off\|split] [--opt=O0..O3 (native: O0)] [--stamp NAME=VALUE]...` | Build static binaries; `--stamp` (repeatable, also `xo run`) sets a `const NAME: Str = "..."` of the main module to VALUE for this build, else `XO1501`, and is recorded in the build information so `xo replay` rebuilds the same program (decision 0165); `--no-gc` on a native backend without a garbage collector (below); `--tzdata=system` reads time zones from the host instead of embedding the ones the program uses (std.md 13); `--ci` fails before building on an unformatted file (10.5) or a `dbg` left in code (11.4); `--release` is the release preset (8, decision 0354): `requires(debug)` and `ensures(debug)` compiled out, `dbg` off, no debug information, the native runtime's profiler and execution trace recorder left out, `--opt=O2`; each of those settings has its own flag, in any build, that wins over the preset; `--error-args=off` drops parameter values from error frames (11.1); `-s` leaves debug information and local symbols out of a native binary. Builds are debug builds otherwise, and `xo run` and `xo test` always are; `--cover=func` (or `XO_COVER=func`, decision 0790) gives every function, std's and the runtime's included, a hit byte set on entry, and the program writes the functions that ran at exit (normal end, `process.exit`, fault) to `XO_COVERPROFILE` (`%p` is the process id; default `xo-cover-%p.out`, `xo-cover.out` under WASI): a `mode: func` line, then one sorted `PATH FUNCTION` line per function that ran, PATH as the repository names it (`std/native/llrt/entry.xo entry.main`); `--cover=block` (task #1628) gives each block of the root module's own code (std's and the `_test.xo` files left out, every function counted, called or not) a hit byte instead and writes Go's `mode: set` profile, a `PATH:LINE.COL,LINE.COL STMTS COUNT` line a block, COUNT 0 or 1 |
| `xo run [DIR]` | Build and run for the host the program in exactly DIR (default `.`), never one below it (decision 0345); `--profile=cpu\|heap\|cpu,heap` (XO_PROF, decision 0238) and `--trace=FILE` (XO_TRACE, decision 0240) on a native backend; `--check=free,guard,leak\|all` the memory checks (5.5, decision 0638); `--watch [--grace=D]` rebuilds after a source change and restarts the program only when the built binary changed (its builds record no source digests in the build information, so an edit that changes no code, such as a comment that moves no line, leaves it running; `xo version -m` of such a binary shows `-` for each source; a restart sends SIGTERM, up to `--grace`, default 5s, then SIGKILL; decision 0267). The signals that end `xo run` are sent on to the program, so it does not outlive `xo run`: SIGHUP as SIGHUP, SIGTERM as SIGTERM, and SIGINT as SIGTERM when standard input is not a terminal; on a terminal, Ctrl-C reaches the program through the process group (SIGALRM and SIGKILL still end `xo run` alone) |
| `xo trace FILE [--json OUT] [--text]` | The execution trace a native program wrote under XO_TRACE as Chrome trace event JSON (Perfetto) and a summary (decision 0240) |
| `xo bench --ab [--rounds=N] [--warmup=N] [--env-a=K=V] [--env-b=K=V] [--args-a=WORDS] [--args-b=WORDS] [--targets=wasip1/wasm\|wasip2/wasm] [--runtime=wasmtime\|node] A [B] [-- ARGS...]` | Interleaved A/B measurement of programs A and B in rounds, reporting per metric each side's median and spread, the ratio B/A with a 95% bootstrap interval and a verdict (decision 0340); with `--targets=wasip1/wasm` or `wasip2/wasm`, A and B are wasm modules run under `--runtime=wasmtime` (default; `wasip2/wasm` components need wasmtime) or `node` through `compiler/wasm/run.mjs`, and the module's timing JSON line supplies its numbers beside wall_ms, cpu_ms and max_rss_kb (decision 0835). `--runtime` without a wasm target, a target that is not a wasm target, or `--runtime=node` with `wasip2/wasm` is `XO1534` |
| `xo cover --func=PROFILE \| --html=PROFILE [DIR \| --dir=DIR] [-o FILE]` | A coverage profile from `--cover=block` or `--cover=func` (decision 0790) as go tool cover shows one (decision 0808): `--func` a table of functions with their statement percentage (a func profile: ran or not run) and a total; `--html` one self-contained page with a file picker, each line covered, not covered or not tracked, and each file's and function's percentage. The profile's program files are read under DIR (positional or `--dir=DIR`, default `.`; give one), std's from the std in use; a file not there is `XO1533` |
| `xo check [--support[=false]] [--support-all] [--fix]` | Parse and type check all targets, no codegen, by the rules of the native backends (`use c` is valid); when the check finds no error, the native backends' support check (XO1201) follows by default, lowering every function of the named directories' modules, a library's too (decision 0523); a walk (`DIR/...`) runs it only with `--support` (then on every walked module), `--support=false` skips it, `--support-all` runs it on every module of the workspace; `--fix` first applies the machine fixes (below) |
| `xo test [--seed=N] [--explore=N] [--cases=N] [--fuzz[=PATTERN]] [--fuzztime=D] [--ref] [--timeout=D] [--max-mem=SIZE] [--real] [--watch]` | Tests, contract fuzzing, property tests (`--cases` per property test and fuzzed function, default 100; `--timeout` the real time each test may take, default 60s, 0 for none, 9.2; `--max-mem` each test process's memory budget, default 4G (4 GiB) or XO_MAX_MEM, `off` for none, decision 0782); deterministic scheduling. `--fuzz` runs only the property tests whose name matches PATTERN (all without one), each for `--fuzztime` (default 1m) or `--cases` cases, and saves each one's first failure, shrunk, to `testdata/fuzz/NAME/` beside the module, which plain `xo test` replays (decision 0764); `--ref` also checks the tests' `testing.Gen.expect` answers with their Go reference programs and stores Go's answers in the saved file (`want KIND HEX ANSWER` lines; a `want@ARCH` line, such as `want@amd64`, is the answer on that architecture in place of the plain ones, for an answer that depends on it) (std 8.5); a `--fuzz` run is never cached, and the test result cache keys on the corpus files. `--watch` reruns, after each change, only the tests the change reaches (decision 0267). `--cover=func` (or `XO_COVER=func`, decision 0790) records the functions the test processes ran, merged into `--coverprofile` (or `XO_COVERPROFILE`, default `xo-cover.out`; a path with `%p` keeps one profile a process): a `mode: func` line, then one sorted `PATH FUNCTION` line per function that ran, std's and the runtime's included; `--cover=block` merges Go's `mode: set` block profile instead and prints each directory's `DIR: coverage: N% of statements`. Doc comment examples are [P2] (1.2) |
| `xo dump <pid>` | Task tree of a running program (11.4) |
| `xo mcp` | Model Context Protocol server over stdio: `check` (with an optional `fix`), `query`, `edit`, `explain`, `fmt`, `test`, `build` tools returning compact JSON, and the lookups `refs`, `symbols`, `hover` and `vet`, answered from a resident session as `xo lsp` answers references, workspace and document symbols, hover and its vet warnings (1 based lines, byte columns; a file changed on disk is read again before the next call). A `check` or `query` answer is reused while the files its check read are unchanged on disk; `check` with `fix` and a walk (`DIR/...`) always run |
| `xo lsp` | Language Server Protocol server over stdio for editors: diagnostics with quick fixes (each publish names the version of the open document's text its check read), hover, definition, references, rename, document symbols, semantic tokens, formatting |
| `xo serve` | Resident checker on a unix socket; `xo check`, `xo query`, and inside a module `xo def`, `refs`, `type`, `symbols` and `doc` use it automatically when it answers, reusing an answer until a file under the module root or std changes |
| `xo fmt` | Canonical format, no options |
| `xo repl [--eval=TEXT] [--session=FILE] [--json] [--effects=...] [--keep]` | An interactive session (decision 0572): each entry is checked, built and run as part of a session program; definitions persist, a plain binding carries to later entries as a pinned literal (its effect does not run again), a `var` keeps its latest value; `:type`, `:doc`, `:undo`, `:reset`, `:quit`; `--eval` runs entries and exits, `--json` speaks a line protocol for agents. Experimental while the decision's later stages are open |
| `xo fix [--dry-run] [--from=draft-0.N] [--edition=preview]` | Apply all machine fixes until none apply, xo.mod and xo.work lines included (`edition 2026` becomes `edition preview`, `xo 2026` becomes `xo preview`, `XO1315`); `--from` migrates code written for an older draft (interpolation, prelude variants, `let _ =` discards, scope timeouts, Map index reads) |
| `xo vet` | Advisory checks, never errors (a directory, a `.xo` file's findings, a std directory checked as std, or `--std-module=M`; decision 0289): checker warnings plus `XO0207` (`??` precedence trap), `XO0208` (each `ignore_err` with its reason), `XO0530` (a field's large payload bound and shared, decision 0263), `XO0531` (a large parameter only stored while each caller passes its last use, decision 0263), `XO0532` (a Map value changed through a copy and stored back, `Map.update` instead; decision 0266), `XO0534` (a task capturing a value of 32 or more heap fields, core 5.1; decision 0294), `XO0703` (declared effect never performed), `XO0901` (`dbg` left in code), `XO0902` (`tls.Verify.None`, decision 0281), `XO0903` (an Fs, Net, or Proc error defaulted away by `.ok() ?? d` or `Err(_) => <empty>`; `// xo:allow XO0903 <reason>` silences one), `XO0904` (an embedded file git ignores or does not track; decision 0304), `XO0535` (`${x.debug()}` written as `${x:?}`, with the fix; decision 0296), `XO0536` (a list element copied out, changed, and stored back; decision 0294), `XO0906` (a four line `match` that `x ?? return v` or `r ?? e => return v` writes shorter; decision 0321), `XO0538` (a closure's capture written after its creation), `XO0923` (Int arithmetic on a value decoded from input with no bound in the function; decision 0761). `--cost` (decision 0327) builds the program up to its reference counting and adds notes on costs its source does not show (with `--std-module=M`, every function of M, so the notes in M's own files; `--cost-std`, the std functions the program uses): `XO0907` (a loop that copies a map's entries first), `XO0908` (an element counted up and down each iteration, or by a prelude callback walk such as `xs.any(fn ...)` over elements holding heap memory), `XO0909` (a list updated in a loop while a holder made in the same iteration keeps it shared, so each update copies it), `XO0910` (a value over 8 words copied into a closure, or out of a collection into an Option in a loop), `XO0911` (a view of a parameter's text or bytes made in a loop, or an element of its split or lines, stored in a field or a returned collection: it keeps the whole input alive; `clone()` it, decision 0330).; and `XO0927` (a `while` loop whose condition its body never changes and that cannot leave) and `XO0928` (a function that calls itself on every path), task #1189. |
| `xo def`, `xo refs`, `xo type`, `xo doc NAME`, `xo symbols` | Agents' lookups on `xo lsp`'s engine (decision 0261): `def NAME`, `refs NAME`, `type FILE:LINE:COL`, `doc NAME` (a name, or a module path and name: `std/tls.client`), `symbols [DIR] [--pub]` (the directory's own declarations, private ones too); a name in any form `xo query def` takes, std and runtime modules included (decision 0289); `--dir` (a workspace root checks the modules under it); text at a terminal, `--json` or `--text` to choose; exit 0 with an answer, 1 for no match, 2 for usage |
| `xo query <kind> ...` | Semantic queries (10.3): `type`, `def`, `callers`, `effects`, `holes`, `api`, `imports`, `deps` |
| `xo edit <op> ...` | Semantic edits (10.4) |
| `xo replay`, `xo dump` | Debugging (section 11); `xo why` and `xo debug` are [P2] and not implemented yet (11.3, 11.5) |
| `xo doc` | Docs from doc comments; `xo doc std` lists the std modules this xo ships, a line each |
| `xo clean -cache [-n]` | Remove every cache under `<user cache>/xo` (build directories, the native back end's cache, GOCACHE, test binaries, watch builds, xo dev outputs, the test infrastructure's caches) and print the bytes freed per cache; `-n` prints what it would remove and removes nothing. Never touches anything outside `<user cache>/xo`; the module cache and the prebuilt seeds stay; an entry whose build lock a running process holds is left. `xo clean` without `-cache` is a usage error |
| `xo debug [--batch] [--json] [--timeout=DUR] [-c CMD]... PROG [ARGS]`, `xo debug --dap` | Run a native program with its debug information (PROG a directory or `.xo` file: built with `--opt=O0` first, ADR 0777) under xo's own debugger (11.5; macOS arm64, Linux, FreeBSD and Windows amd64): break, run, continue, step, next, finish, print, locals, backtrace, frame, threads, quit; `--json` gives the protocol of 11.5, `--dap` the Debug Adapter Protocol for editors |
| `xo get [--accept-effects] <path>[@version]`, `xo mod tidy`, `xo mod accept-effects [<path>...]`, `xo vendor`, `xo mod clean`, `xo mod proxy serve`, `xo mod sumdb keygen`, `xo mod sumdb serve` | Dependencies (4.2, 4.3): require a module version, tidy xo.mod and xo.lock, record wider effects of dependencies in xo.lock (decision 0156); `xo get` checks each newly required version in full once (`xo check`, recorded per version in the module cache) and warns about its errors, since a build checks a dependency's bodies only as it reaches them (decision 0517; XO_GET_CHECK=0 skips it), copy dependencies into vendor/, empty the module cache, serve a module cache as a module proxy (decision 0126), make a checksum log key and run a checksum log (decision 0124). Every command takes `--offline` and `--workspace=off` |
| `xo audit [--json] [--no-gc] [<dir>]` | Supply chain report (decision 0156): per dependency its effects, its xo.lock effects line (ok, widened, narrowed, unlocked), its ceiling, and its escape hatches (`use c`, impure `use go`) with the vouches covering them; this module's attenuations (`only`, `sub`, `read_only`, `write_only`, `cwd`) with constant arguments, the capabilities it passes into dependencies and whether each is attenuated, vouches that match nothing, and the check's diagnostics. JSON with `--json` or when stdout is not a terminal (an agent piping it gets JSON), text otherwise. Exit 1 when the check has errors |
| `xo init <path>`, `xo publish [--check]` | Start a module (xo.mod, xo.work gitignored); check a release against the previous tag (4.2) |
| `xo explain <code>` | Long form explanation of a diagnostic |
| `xo version [--json \| -v]`, `xo version -m [--json] BINARY...` | The toolchain's version and host target; `--json` and `-v` add what xo was built from (decision 0264); `-m` prints the build information a program built by xo carries on every backend (decision 0354): the xo, backend and target, its ID and directory, every effective setting of 8 (and `--opt`), the stamps, and its sources' hashes, as `go version -m` does for Go |
| `xo bind --c [--link x]... [--uses none\|e,...] <header>...` | Generate the bindings of C headers (`use c`, 4.5) into the project's binding cache (Go packages' went with `use go` in 0.56, 4.4) |

The commands that report diagnostics or results accept `--json`: `parse`,
`check`, `build`, `test`, `fmt`, `fix`, `vet`, `query`, `edit` (always
JSON), `doc`, `explain`, `bind`, and `audit`. `run`, `replay`, `dump`, `serve`, and
`version` print the program's or the tool's own output. When stdout is not a
terminal, JSON is the default for `query`.

**What a build checks** (decision 0517). `xo build` and `xo run` check
every declaration of every module, and every function body of the
modules they are given (the root modules); a dependency's function body
is parsed and checked when the build reaches it, its effects included
(a reached body's XO0701 fails the build). A dependency function
the program never calls is not checked by the build, so a type error in
it does not fail the build. Its declared effects and capabilities are
checked at every call, and a dependency's non-`pub` method that another
module may call (a prelude interface's `display` or `debug`, 2.4) is
always checked. `xo check`, `xo test`, and `xo vet` of a module check all
of its bodies; a dependency's `_test.xo` files are its own, checked only
when it is itself the module given. `xo get` checks each newly required version in full
once (above). `XO_DEP_LAZY=0` makes a build check every body.

**Help and usage errors.** `xo help` lists every command with a one line
purpose; `xo help <command>`, and `-h` or `--help` anywhere before `--`
(for `xo run`, before its directory), print that command's usage on
stdout with exit status 0. `xo` alone prints the command list on stderr
and exits 2. An unknown flag, a missing argument, or an unknown command
is a usage error: the error and the usage on stderr, exit status 2.

**Directories and `DIR/...`.** A directory argument means that
directory alone (decision 0345, superseding 0210's implicit walk):
`check`, `vet`, `doc`, `test`, `build`, and `audit` take the module in
it (plus the modules it imports; `check` of the `xo.work` workspace's
own directory takes every module of the workspace, decision 0511), and `fmt`, `fix`, and `parse` its own `.xo`
files. A directory with no `.xo` file is an error that names `DIR/...`.
Only the package pattern `DIR/...` (`./...`, `cmd/...`, accepted by
`check`, `test`, `build`, `vet`, `doc`, `fmt`, `fix`, `parse`, `audit`)
covers the directories below DIR: every directory with `.xo` files at or
below it (one module each, or one program for `build` and `test`),
or for `fmt`, `fix`, and `parse` every `.xo` file below it. Every such
walk skips directories named `testdata` or `vendor` (with or without
`modules.txt`) and names starting with `.` or `_`, as the go command
does, so a deliberately broken directory is kept out of `./...` by its
name; vendored code is checked only when its directory is named. A `DIR/...` walk stops past 6,000 `.xo` files or 60,000 directory
entries with an error naming the limit, so `xo build /...` or
`xo check $HOME/...` refuses. A `DIR/...` with no `.xo` file at or below
DIR (with the skips above) is an error, `xo CMD: DIR/... matched no
directory with .xo files`, exit status 1. Other forms (`...` alone,
`a/.../b`) are usage errors (decision 0210).

`xo run` takes one directory (`.` when none is given) and runs the
program in exactly that directory: it never looks below it, since
running code found by walking would run whatever a directory tree
holds. A directory with no `.xo` file or no `main` is an error, whose
note lists the subdirectories directly below that declare `main`, as a
hint. A `.xo` file names its directory: `xo run DIR/main.xo` runs the
program of DIR, every file of it (a module is a directory, 1.1).
`xo run DIR/...` and any other pattern are errors.

**Check and fix.** `xo check` is read only. `xo check --fix` first
applies every unambiguous machine fix, the same set `xo fix` applies
(without `--from`), round after round until none applies, reformats the
files it changed, and then reports the diagnostics that remain, with the
exit status of `xo check` on them. Its JSON adds `applied`, the list of
fixes made (`{file, line, rule, title}`, `rule` being the diagnostic
code); plain `xo check --json` has no `applied` field. This is the agent
loop's check: an agent runs `xo check --fix` and then `xo test`, so a
diagnostic with an exact fix never costs a run (decision 0096). The MCP
`check` tool takes `fix: true` for the same.

**Long reports.** `xo check` prints at most the first 200 diagnostics.
Past that, the text report ends with `... N more not shown (xo check
--all prints every one)`, and the JSON adds `"truncated": {"shown":
200, "total": N}`. The JSON's `errors` and `warnings`, the summary line,
and the exit status count every diagnostic. `--all` prints them all, and
the MCP `check` tool takes `all: true` for the same. A check gone wrong,
such as a module path mistake, can report tens of thousands of errors;
the first 200 say what went wrong, and the whole list would not fit in
an agent's context.

**Backends.** `xo build`, `run`, and `test` compile natively by default
(decision 0248): the arm64 backend on arm64 hosts, the LLVM backend (which
needs clang) otherwise. The Go backend (`--backend=go`, decision 0167) was
removed in Xo 0.56 (decision 0746 stage 4): `--backend=go` is a usage
error naming the removal. `xo run --seed`, `xo test --seed` and `xo test --explore` build
natively for the deterministic scheduler (7.4, decision 0350). `--race` keeps the
native backend where a ThreadSanitizer runtime ships for the target
(darwin/arm64, darwin/amd64, linux/arm64, linux/amd64, windows/amd64)
and otherwise
takes the LLVM backend's (decision 0273 addendum), as it does for a program
that compiles `use c` sources (the native link takes objects only). Its `use c` sources are
instrumented too, except the vendored third-party C that std ships (SQLite's
amalgamation, under std/sqlite), which is compiled without ThreadSanitizer as Go's race
detector leaves cgo's C: a race inside it is not reported (decision 0715). Contract fuzzing (9.2) runs on every backend
(decision 0250): the same targets, cases, and seeds, the same tests named
`contract fuzz: MODULE.F` (which `--run` matches like any test name), and
the same regression tests; a target whose generated native test does not
check is skipped and counted per module (`MODULE: contract fuzzing
skipped: N contracts not fuzzed (their generated tests do not check)`,
the reason under `-v`). `xo dump`
(11.4) works on every backend (decision 0251).
`xo test --backend=wasm` builds the tests as a WASI preview 1 module and
runs each in its own process under the runner `XO_TEST_EXEC` names (a
usage error without one), with the same test world as the native
backends; a test WASI preview 1 cannot run (sockets, `use c`, a test of
the native runtimes' own layout) is skipped with its reason in the
summary line, never counted as a pass (decision 0610).

**Builds without a garbage collector.** Native is the default backend
(decision 0248, 2026-10-16; 0270 on x86-64 hosts), so `xo build`, `run`,
`test`, and `check` build this way with no flag; `--no-gc` is kept, and
says the same explicitly. `xo build --no-gc` (also `xo run`,
`xo test`, and `xo check`) builds on a native backend whose memory is
reference counted instead of collected: arm64 on darwin/arm64 and
linux/arm64 hosts, LLVM otherwise; `--backend=llvm`, `--backend=arm64`, or
`--backend=amd64` (Xo's own x86_64 backend for linux/amd64, decision 0254)
picks one. After type
checking and before any code generation, a check reports every construct,
std API, or effect the native backends do not support as error `XO1201` at
its site, naming the feature and saying whether support is *planned* or *impossible*. A program the check accepts builds; the check is
derived from the native code generator itself, so the two cannot disagree.
`xo check` runs the same check without building, by default (decision
0523; every function and test block of the named modules, a library's too). Native builds have their own
deterministic scheduler for `--seed` and `--explore` (7.4, decision 0350);
recording (`--record`) is native on linux and darwin (decision 0350 stage 5; 11.3 lists the effects). `xo test --no-gc` builds a
native test binary and runs each test in a process of its own against the
fakes of 9.2 (virtual clock, seeded `Rand`, fake environment, streams, and
network, MemFs, FakeProc, `os.tasks`) with the same report as the Go
backend; a fault fails only its test.
Property tests run there with the Go backend's cases and shrunk inputs
(one process per case, decision 0120), `--real` gives real capabilities
for the declared effects (a test declaring `clock`, `net`, or `proc` runs
on the real clock there), contract fuzzing (9.1) is reported as skipped
(decision 0085), and error
traces are recorded natively but printed only in main's error report
(decision 0104), and fault frames are not recorded natively.

**Hybrid builds (removed).** `xo build --hybrid` is a usage error
(decision 0746 stage 1). As decision 0084 described it, the flag compiled
the hot leaf functions of the main module to native assembly linked
into a Go backend program; since 2026-10-22 it had been a plain Go
backend build with a deprecation warning, compiler/arm64 having no Go
assembler mode. The native backends, the default, compile every
function natively.

### 10.2 Diagnostic format

```json
{
  "code": "XO0201",
  "severity": "error",
  "message": "result of `fetch_user` is not handled",
  "span": {"file": "api/users.xo", "line": 18, "col": 3, "end_line": 18, "end_col": 24},
  "notes": [{"message": "`fetch_user` can fail with LoadErr", "span": {"file": "users/fetch.xo", "line": 4, "col": 1}}],
  "fixes": [
    {"title": "propagate with ?", "edits": [{"span": {"file": "api/users.xo", "line": 18, "col": 24, "end_line": 18, "end_col": 24}, "replace": "?"}]}
  ]
}
```

- Codes are stable forever within an edition.
- Codes are grouped: `01xx` lexical and naming, `02xx` errors and results,
  `03xx` match, `04xx` types and generics, `05xx` mutation and moves,
  `06xx` resolution, `07xx` effects, `08xx` concurrency, `09xx` holes and
  contracts, `10xx` platform, `11xx` Go interop, `12xx` native builds
  without a garbage collector (`XO1201`: not available with `--no-gc`,
  planned or impossible; 10.1). Every code is listed in 10.6.
- The compiler reports all errors it can, not just the first, and never
  cascades: a bad expression has type `<error>` and suppresses dependent
  diagnostics.
- **Habits from other languages** (decision 0087). Code written with the
  syntax or library names of Go, Rust, TypeScript, Python, Swift, or
  Kotlin gets one diagnostic per habit that names the habit and the Xo
  form, with a machine fix when the rewrite is unambiguous, and checking
  continues as if the Xo form had been written:
  - Syntax that the grammar would otherwise reject with a generic code
    (`XO0160`, `XO0168`, `XO0172`, `XO0175`) is error `XO0177` (syntax
    from another language): for example `func`, `x := v`, `let mut`,
    `T: Hash + Eq`, `Vec<T>`, `[]T`, `var x` or `&x` at a call site,
    `c ? a : b`, `switch`/`case`, `when`, `elif`, `and`/`or`/`not`,
    `for i := 0; i < n; i++`, Go `for k, v := range m` (reported by the
    checker, which picks the Xo form for the type of `m`), `x++`, `throw`,
    `try f()`, `|x| e`, `(x) => e`, `lambda`, `x as T`, `A::B`, `impl`,
    `trait`, `): T` and Go's bare result types, `(T, error)` results,
    backtick templates, f-strings, and `/* */` comments. `xo explain
    XO0177` lists them.
  - When a specific code already describes the error, it keeps that code
    and gains the habit in a note and the fix: `XO0601` for names from
    other languages (`nil`, `null`, `this`, `len(x)`, `append`, `print`,
    `String`, `Vec`, `int`, `.unwrap()`, `.length`, camelCase methods,
    Python's `t = 0` declaring by assignment, Go's `os.Args` as
    `os.args`, and a Result's `.unwrap()` and `.unwrap_or(x)`, which
    name `?`, `.or_fault`, and `r ?? _ => x`; decision 0438), `XO0406`
    (a Result operand of an operator: add `?` or `.or_fault`),
    `XO0165` and `XO0160` (a keyword such as `test` used as a name: a
    rename to suggest; `T ! E` as the type of a parameter, a struct field or a `let` or `var` binding: `Result[T, E]`),
    `XO0209` (a method of a `var` binding: `xs = xs.sort()`), `XO0169` (commas between
    match arms), `XO0173` (`use` after declarations), `XO0701` (an effect
    argument left out of a parameter type, which stays an abstract effect
    variable; a declaration's corrected `uses` clause, in its declared
    callers too), `XO0408` (TypeScript's `const x = f()`), `XO0110` (Kotlin's
    `"$name"`, literal text in Xo), `XO0205` (`x?.f` optional chaining in
    a function that does not return an optional), `XO0403` (a missing
    `reason`), `XO0404` (JSON for tuples), `XO0101`, `XO0502`, and the lexical
    codes `XO0150` (`#` comments, `#[derive]`), `XO0152` (`'text'`), and
    `XO0153` (Swift's `\(x)`).
  - A habit gets a fix only when one rewrite keeps the meaning; where the
    Xo form needs a decision (`x!!` needs a reason, `try`/`catch` needs a
    Result handling choice, `print` needs a capability in scope) the
    diagnostic names the form and has no fix.
- A suggestion from edit distance (`did you mean`) is a note; it is also a
  fix only when it is clear: a unique closest candidate at most half the
  name's length away, for names of three or more characters.
- An unknown method or field suggests the receiver's own fields and
  methods: the closest by edit distance, also counting a candidate
  without its `to_`, `is_`, `as_`, or `get_` prefix one further away
  (`s.uppr()` suggests `to_upper`). A name another language uses for a
  method Xo has with the same meaning (Go's `TrimSpace` and `HasPrefix`,
  Rust's `chars` and a Map's `insert`, TypeScript's `some` and `every`)
  names that language and the Xo method, with the rename as the fix.
- A diagnostic's first fix is the one `xo fix` and `xo check --fix` apply
  (10.1); fixes whose edits overlap in one round wait for the next round.
  `xo check --fix --json` adds `"applied": [{"file", "line", "rule",
  "title"}]` next to `modules` and `diagnostics`.
- `xo build`, `xo run` and `xo test` print every error, but only the
  warnings of files in the directories the command names (and the
  directories below them); the others are counted on one line, and
  `XO_WARNINGS=all` prints them. A build of `compiler/xo` does not show
  `compiler/ssa`'s warnings although both are one module; `xo check` and
  `xo vet` on a directory print all of its warnings, and `--json` output
  holds every diagnostic.

### 10.3 Queries

```
xo query type api/users.xo:18:7
xo query def http.server
xo query callers users.fetch_user
xo query effects api.get_user          // with the call chain per effect
xo query holes
xo query api github.com/acme/billing   // exported surface of a module
xo query imports example.com/notes/domain   // its `use` lines
xo query deps example.com/notes/server      // the same, transitively
xo query hash users.fetch_user              // content hash of a definition (4.3)
```

`type` takes FILE:LINE:COL; with `--dir=DIR`, a relative FILE that is
not under the working directory but is under DIR names that file (`xo
mcp`'s query tool passes its `dir` this way).

What a query checks (decision 0515): a directory with `.xo` files of its
own (`--dir`, `type`'s file's directory, an `api`, `imports` or `deps`
directory argument) is checked with the modules it imports, not the
rest of its workspace; `callers` adds every workspace package that
imports it, directly or through others. A name is resolved in what was
checked, so a short name ambiguous only across the whole workspace
answers for the module `--dir` names. `def` of a name (and `xo def`,
`xo doc`) at a workspace or repository root checks the packages whose
declarations name one of its segments, and everything when none does (a
std or prelude name). Several declarations (`def`, `xo def`, `xo doc`)
are listed in file and position order.

`hash` (decision 0125) answers `{list}`, one entry per definition the
name resolves to (a name, `Type.method`, `pkg.name`, or `<package
path>.name` of the module holding `--dir`): `{id, package, name, kind,
pub, hash, own, refs, file, line}`. It needs no check run.

`imports` and `deps` (decision 0095) answer
`{package, transitive, imports, packages}`: each entry of `imports` is a
`use` line `{from, path, pos, std, go, test, missing, denied}`, where
`denied` is the `XO1312` message when a `deny` rule forbids the line, and
`packages` lists the distinct paths reached. `deps` follows every
imported package of the program (not std or Go packages).

### 10.4 Semantic edits [P1: rename, add-field, change-sig]

```
xo edit rename users.fetch_user users.load_user
xo edit add-field User created: Time = Time.UNIX_EPOCH
xo edit change-sig users.load_user "(db: Db, id: UserId) -> User ! LoadErr"
```

Edits update every reference atomically and are rejected if the result does
not type check.

- References are found through the checker's resolved symbols, never by
  text search. An edit of a program that does not check clean is rejected
  before anything is computed.
- `rename` renames a function, method, or constant and every call and use
  as a value, or a type and every place it is written (type expressions,
  struct literals, patterns, variants, receivers; decision 0289). The new
  name may repeat the target's qualifier. With `--dry-run` the summary
  carries a diff of the changes.
- `add-field` adds `name: Type` to the struct declaration and
  `name: default` to every struct literal of the type. The default is a
  migration value; it is not kept as a declared field default. Without
  `= default` the edit is rejected when struct literals exist.
- `change-sig` replaces the parameter list, result, and error type (not
  the clauses). Call arguments are matched to the new parameters by name;
  a parameter renamed in place keeps its position, and its uses in the body
  are renamed. New parameters with a default need no argument. A call that
  passes an argument for a removed parameter, or lacks one for a new
  parameter without a default, rejects the edit, listing those call sites.
  Arguments keep their order (and so their evaluation order); arguments
  that no longer match their position become named.
- The result is a JSON summary: `{op, target, ok, written, reason, files,
  edits, diagnostics, sites}`. `diagnostics` holds the errors that rejected
  the edit; `sites` the call sites or literals that blocked it. `--dry-run`
  checks the edit without writing.

### 10.5 Formatting

`xo fmt` produces one canonical layout from the AST. There are no options.
`xo build` fails on unformatted files in CI mode (`--ci`).

### 10.6 Diagnostic codes

Every code the toolchain reports, its default severity, and what reports
it: the lexer and parser (`xo parse` and every later command), the checker
(`xo check`), `xo vet` (advisory, never an error except `XO0901` under
`xo build --ci`), the no GC check (`--no-gc`, 10.1), and module
resolution (`modules`: every command that loads a program reports these
on the xo.mod, xo.lock, or xo.work line, and so do `xo get`, `xo mod
tidy`, and `xo vendor`; 4.2, 4.3), and `xo publish` (`publish`).
`xo explain <code>` prints the long form of each. The registry is
`compiler/cli/core/explain_data.xo` (internal/diag/codes.go until
decision 0215); a test (internal/repotest) keeps this table equal to it.

| Code | Severity | Reported by | Meaning |
|---|---|---|---|
| `XO0101` | error | checker | name breaks the enforced naming rules (core 1.5) |
| `XO0110` | error | checker | unused local binding or import (core 3.1) |
| `XO0150` | error | lexer | character that cannot start any token |
| `XO0151` | error | lexer | string, raw string, bytes, or triple quoted string not closed |
| `XO0152` | error | lexer | rune literal that is empty, unterminated, or holds more than one character |
| `XO0153` | error | lexer | unknown or malformed escape sequence |
| `XO0154` | error | lexer | bad digit, misplaced `_`, missing digits, or out of range integer |
| `XO0155` | error | lexer | unknown duration unit, fractional or non decimal duration |
| `XO0156` | error | lexer | `${` without a matching `}` in the same string |
| `XO0157` | error | lexer | `${}` with no expression |
| `XO0158` | error | lexer | `use` not followed by a valid import path |
| `XO0160` | error | parser, checker | a token that does not fit the grammar here; the checker reports a struct literal's field written `name` alone or its `..`, or a list literal's `..`, which only a destructuring assignment's target takes (decision 0538) |
| `XO0161` | error | parser | list element followed by a newline instead of a comma (core 1.3) |
| `XO0162` | error | parser | `else` must be on the line of the closing brace (core 1.3) |
| `XO0163` | error | parser | unparenthesized struct literal in a condition (core 1.4) |
| `XO0164` | error | parser | `(`, `[`, or `{` not closed before end of file |
| `XO0165` | error | parser | syntax that is not a pattern (core 3.5) |
| `XO0166` | error | parser | `while cond` used as an expression; only `while { }` is one |
| `XO0167` | error | parser | top level declaration (fn, struct, const, ...) inside a block |
| `XO0168` | error | parser | statement (let, expression, ...) at top level |
| `XO0169` | error | parser | match or select arms separated by `,` instead of newlines |
| `XO0170` | error | parser, checker | several effects in a function type must be parenthesized (core 15); the checker reports it inside type arguments, where only the arity tells a second effect from a type argument (decision 0438) |
| `XO0171` | error | parser | `..` used more than once or not last in pattern fields |
| `XO0172` | error | parser | function declaration without a body |
| `XO0173` | error | parser | `use` after the first declaration (core 1.1: File) |
| `XO0174` | error | parser | bare `self` parameter outside an interface method signature |
| `XO0175` | error | parser | two statements or arms on one line |
| `XO0176` | error | parser | `pub` before something that cannot be exported |
| `XO0177` | error | parser | syntax from another language (Go, Rust, TypeScript, Python, Swift, Kotlin); names the habit and the Xo form (decision 0087) |
| `XO0178` | error | parser | a line starts with a binary operator (`\|\|`, `&&`, `+`, `==`, ...); end the previous line with it (core 1.3, decision 0136) |
| `XO0180` | error | parser, checker | a format spec in an interpolation (`${x:SPEC}`, core 1.6, decision 0617 A) that does not parse, or that the value's type does not take (a precision on an integer, `x` on a Float, `+` on text, `0` with an alignment); the note lists the spec forms |
| `XO0179` | error | parser | retired, never reported; was: `var` with a tuple or list pattern; decision 0384 allows `var PATTERN = e` (the code stays reserved) |
| `XO0201` | error | checker | Result value is never used (core 2.6) |
| `XO0202` | error | checker | error type does not convert to the enclosing error type (core 2.6) |
| `XO0203` | error | checker | success of a Result typed T must be written Ok(x) (core 2.6) |
| `XO0204` | error | checker | `?` on an Option in a function returning a Result (core 2.5) |
| `XO0205` | error | checker | `?` where the enclosing function cannot return the failure (core 2.5, 2.6) |
| `XO0206` | error | checker | `let _ =` discards a Result; use `.ignore_err("reason")` (core 2.6) |
| `XO0207` | warning | vet | method chain on the right of `??` starts at a literal, so it applies only to the default (core 3 precedence) |
| `XO0208` | note | vet | `.ignore_err("reason")` discards an error; listed with its reason for review (core 2.6) |
| `XO0209` | error | checker | an expression statement discards the result of a call that only computes it, such as `xs.reverse()` (core 2.6) |
| `XO0210` | error | SSA (after reference counting; `xo check` and builds) | a `MutBytes.with_bytes` function may keep its `Bytes` past the call: returns, stores, captures or sends it, a slice or `to_str` of it, or passes it to a function that takes it owned, an interface method or a function value (decision 0821 (c)); copy with `b.clone()` |
| `XO0301` | error | checker | match does not cover every case (core 2.3) |
| `XO0302` | error | checker | pattern does not fit the type of the matched value (core 3.5) |
| `XO0303` | error | checker | refutable pattern where an irrefutable one is required (core 3.5), and an assignment's list target other than `[..]` (core 5.2, decision 0538) |
| `XO0304` | error | checker | alternatives of an or pattern bind different names or types (core 3.5) |
| `XO0305` | warning | checker | `_` arm hides variants of an enum declared in this module (core 3.5) |
| `XO0306` | error | checker | match on an open enum of another package has no `_` arm for the variants its owner may add (core 2.3; a warning from 0.52 to 0.55, decision 0649) |
| `XO0307` | error | checker | `open` on an enum that is not `pub` (core 2.3, decision 0649) |
| `XO0308` | warning | vet | with `xo vet --open-enums`: a `_` arm on an open enum of another package hides variants the match does not name (Swift's `@unknown default`; decision 0649) |
| `XO0401` | error | checker | value of the wrong type; only three implicit conversions exist (core 2.10) |
| `XO0402` | error | checker | type arguments cannot be inferred (core 2.7) |
| `XO0403` | error | checker | wrong arguments or fields: count, names, missing, or duplicates |
| `XO0404` | error | checker | type does not implement a required interface or constraint (core 2.4) |
| `XO0405` | error | checker | type cannot be inferred here; annotate it |
| `XO0406` | error | checker | operator, index, slice, or iteration not defined for the type |
| `XO0407` | error | checker | name used as the wrong kind of thing (a type as a value, a value that is not callable) |
| `XO0408` | error | checker | a block const initializer is not a compile time value (core 3.1) |
| `XO0409` | error | checker | invalid explicit conversion (core 2.1) |
| `XO0410` | error | checker | reading a Map by index; use `get` or `get_or_fault` (core 3.6) |
| `XO0411` | error | checker | two fields have one wire key under a derive the struct has (core 2.2, decision 0277) |
| `XO0412` | error | checker | empty wire name, `as ""` (core 2.2) |
| `XO0413` | error | checker | unknown derive argument or `case:`, `match:` or `tag_rule:` value, a `tag:` that is not an unsigned integer, a `tag_rule:` without `tag:`, or an argument on a derive that takes none (core 2.2) |
| `XO0414` | warning | checker | a wire name on a struct with no derive that maps fields to keys (core 2.2) |
| `XO0415` | error | checker | a top-level constant's initializer performs an effect (core 3.1, decision 0332) |
| `XO0416` | error | checker | a constant's value holds a handle (`Mutex`, `Chan`, `Atomic`, `Task`, a file) (core 3.1, decision 0332) |
| `XO0420` | error | checker | constant std/time layout is invalid: unknown field, bad field form, or stray brace (std.md 13.3) |
| `XO0443` | error | checker | a constant byte argument has the wrong length for a std function that needs exactly N bytes (`random.seeded`'s 32 byte seed); the run time check stays |
| `XO0421` | error | checker | integer literal does not fit the integer type it takes in context (1.6) |
| `XO0422` | error | checker | unknown or repeated wire name option; the options are `omitempty` and `string` (core 2.2, decisions 0309, 0555); for `derive Proto`, a bad field number, a repeated number or an unknown option (decision 0530); for `derive Cbor(tag:)`, a tag number CBOR fixes (0 to 3, 55799; decision 0665) |
| `XO0423` | error | checker | a field has two wire strings for one format (`json "a" json "b"`) (core 2.2, decision 0315) |
| `XO0424` | error | checker | a format's wire string (`json`, `sql`, `xml`) on a struct that does not derive that format (core 2.2, decision 0315) |
| `XO0425` | error | checker | a field type, a type parameter list, or a nested struct that `derive Xml` cannot map (core 2.9, decision 0315) |
| `XO0426` | error | checker | a bad `xml` wire string: an unknown or unsupported option, `attr` with a path, `chardata` or `attr` on a type that cannot hold it (core 2.9, decision 0315) |
| `XO0427` | error | checker | `xml.encode_value` or `xml.decode` of a type parameter instead of a concrete struct (core 2.9, decision 0315) |
| `XO0428` | error | checker | two variants of a valued enum have the same value (core 2.3, decision 0269) |
| `XO0429` | error | checker | an invalid valued enum: a value type other than `Int` or `Str`, a value on an enum with no value type, a variant with fields, type parameters, or a value that is not a constant of the value type (core 2.3, decision 0269) |
| `XO0430` | error | checker | a pattern name spelled like a constant (upper case) that is neither a `const` in scope nor a variant: a misspelled constant pattern (core 3.5, decision 0269) |
| `XO0431` | error | checker | a variant of an internally tagged enum (`derive Json(tag: "type")` without `content:`) whose payload is not an object: one field that is not a struct (core 2.3, decision 0478) |
| `XO0432` | error | checker | `derive Json(via: P, to: f, from: g)` whose `to:` or `from:` names no non generic, non method function of the type's module (core 2.3, decision 0478) |
| `XO0433` | error | checker | a mistyped `to:` or `from:` of `derive Json(via: ...)`: `to` must be `fn(T) -> P` with no error, `from` `fn(P) -> T ! E` with E implementing Display (core 2.3, decision 0478) |
| `XO0434` | error | checker | a variant with fields in a valued enum that is not its catch-all: the catch-all is the last variant, with one field of the value type and no value (core 2.3, decision 0493) |
| `XO0435` | error | checker | a valued enum's catch-all built from a constant that a named variant has (`StorageClass.Unknown("STANDARD")`): a second spelling of that variant, unequal to it (core 2.3, decision 0493) |
| `XO0436` | error | checker | `for` over a type with `next()` whose `?` does not match it: `for x in v` where `next()` can fail (write `for x? in v`), `for x? in v` where it cannot or over a builtin iteration, or a `next()` that does not return `T?` (core 3.5, decision 0494) |
| `XO0437` | error | checker | the `string` wire option on a field that is not a Bool, integer, float or Str, or an Option of one (core 2.2, decision 0555) |
| `XO0438` | warning | checker | an argument of a `log.debug`, `log.info`, `log.warn` or `log.error` call (or a Logger's) performs an effect other than `log`; it runs only when the record is at or above the configured level (decision 0558, std.md 6) |
| `XO0440` | error | checker | a field left out of a derive with `-` (decision 0622) has no default and its type no zero value (a struct, an enum, a function); add a default, or write `-,` for the key `-` (core 2.2) |
| `XO0441` | error | checker | a `server` field (decision 0719) has no default: a client's copy of the value holds the default in its place |
| `XO0442` | error | checker | a value converts to an interface with a generic method (one with type parameters of its own), or such a method is called through a value of it: the interface is a generic bound only (decision 0768) |
| `XO0439` | error | checker | a type's `var` method where an interface's method of its name takes a plain `self`: the type does not implement the interface, since a call through it would lose the update; declare the interface method `var self` or make the method plain (core 2.4, decision 0613) |
| `XO0501` | error | checker | var method called on a non var binding (core 3.4) |
| `XO0502` | error | checker | assignment to an immutable binding, to a captured variable, or to an element of `Bytes` (core 5.2, 3.3) |
| `XO0503` | error | checker | one variable or overlapping places passed to two `var` parameters of one call (core 5.2, decision 0111) |
| `XO0510` | error | checker | use of a moved Buf, StrBuilder, BytesBuilder, or std move only handle (core 5.3) |
| `XO0520` | error | checker | mutation of a copied or stored collection element is never written back (core 5.2) |
| `XO0530` | warning | vet | binding the payload of a field shares every heap field of a large value (decision 0263) |
| `XO0531` | warning | vet | a large parameter is only stored while each caller passes its last use, so its heap fields are shared and dropped again (decision 0263) |
| `XO0532` | note | vet | a Map value read into a `var`, changed, and stored back; `Map.update` does it in one lookup (decision 0266) |
| `XO0534` | note | vet | a task captures a value with many heap fields (32 or more), sharing each at the spawn (core 5.1, decision 0294) |
| `XO0535` | note | vet | `${x.debug()}` in a string, which `${x:?}` writes shorter; its fix rewrites it (core 1.6, decision 0296) |
| `XO0536` | note | vet | a collection copied out of a list element, changed, and stored back, so its first change copies all of it; change the element in place (core 5.1, decision 0294) |
| `XO0537` | warning | vet | retired, never reported; was: a by value receiver read before an argument that changes it; decision 0326 defines that order, so the check is gone (the code stays reserved) |
| `XO0538` | warning | vet | a `var` local written after a closure that reads it was created and before the closure is used: the closure keeps the value from its creation (core 5.1) |
| `XO0539` | error | checker | a destructuring assignment names the same place twice (core 5.2, decision 0536) |
| `XO0540` | warning | checker | a `Mutex.with` closure writes its `var` value, then a path returns `Err`, which undoes the write (core 5.4) |
| `XO0541` | warning | vet | a slice of a `raw.bytes_buf` buffer that a loop reads into again is kept past the iteration (pushed, stored outside the loop, returned) without `.clone()`: the next read changes it (decision 0330 views) |
| `XO0542` | warning | vet | `x ?? lit <op> z`: an operator binding tighter than `??` after a literal default applies only to the default (`x ?? (lit <op> z)`); `(x ?? lit) <op> z` is likely meant (core 3 precedence) |
| `XO0543` | error | checker | an argument of a `var` parameter needs an implicit conversion (a value to an interface, Some wrapping): the place must have the parameter's type (core 5.2) |
| `XO0601` | error | checker | name does not resolve (core 4.3) |
| `XO0602` | error | checker | import path does not yield a valid local name (core 4.1) |
| `XO0603` | error | checker | name declared twice in one scope, or a predeclared name redefined (core 3.1, 1.4) |
| `XO0604` | error | checker | cyclic package imports (core 4.1) |
| `XO0605` | error | checker | name is not `pub` in its module, a field of a std struct documented `@internal` outside std (decision 0440), or the std type is an opaque handle (core 1.5) |
| `XO0606` | error | checker | method declared outside the module of its type (core 3.4) |
| `XO0607` | error | checker | `break` or `continue` outside a loop, or an unknown label (core 3.5) |
| `XO0608` | error | checker | two C ABI export modules of the native std (std/native/llrt/cabi*.xo) define the same function name, one symbol `xo_x_<name>` (decision 0207) |
| `XO0609` | error | checker | a merged std module calls an intrinsic of native/rt that is not portable (decision 0597: only `rt.cast`) |
| `XO0610` | error | checker | a program's `main` takes parameters other than one `Os`, returns something other than `()` or `ExitCode`, or has type parameters (core 2.6, 6.3) |
| `XO0611` | error | checker | `ExitCode(n)` of a constant outside 0 to 255 (core 2.6, decision 0826) |
| `XO0612` | error | checker | a use of a std file that is not a public std module |
| `XO0701` | error | checker | effect performed outside the declared set, including `sync` for a closure that captures shared state (core 6.1, 6.2) |
| `XO0702` | error | checker | unknown effect label (core 6.1) |
| `XO0703` | warning | vet | effect declared in `uses` is never performed (core 6.2) |
| `XO0704` | error | checker | the function given to `crypto.with_data_independent_timing` can park or yield (decision 0656) |
| `XO0801` | error | checker | child or group task error does not convert to the enclosing error type (core 7.1) |
| `XO0802` | error | checker | scope handle, or a value containing a task group, escapes its scope (core 7.1) |
| `XO0803` | error | checker | task started without a scope handle (core 7.1) |
| `XO0804` | warning | checker | value read in one `Mutex.with` is written back in a later one (core 5.4); `// xo:allow XO0804 <reason>` on the line or above it allows one |
| `XO0900` | warning | checker | typed hole report (core 3.7) |
| `XO0901` | warning | vet | `dbg(...)` left in code (11.4) |
| `XO0902` | warning | vet | `tls.Verify.None`: a TLS client that checks no certificate (std.md 27, decision 0281) |
| `XO0903` | warning | vet | the error of a filesystem, network, or process call turned into a default (`.ok() ?? d`, or `Err(_) => <empty>` with no NotFound arm), so a transient error gives a smaller answer instead of an error; `// xo:allow XO0903 <reason>` on the line or above it allows one |
| `XO0906` | note | vet | a `match` that only unwraps an Option or a Result or leaves, which `x ?? return v` (`r ?? e => return v`) writes in one line (core 2.5, 2.6, decision 0321) |
| `XO0907` | note | vet --cost | a loop that copies every entry of a map before it starts (a log-mode map through a forked view, or a body the in-place walk does not take; decision 0327) |
| `XO0908` | note | vet --cost | in a loop, an element of a collection made outside it is counted up and down each iteration (passed to a function value whose result has its type, which takes it), or a prelude method hands each element holding heap memory to such a function value (`map`, `filter`, `find`, `any`, `all`, `fold` of a List, Map, or Set; decisions 0327, 0337) |
| `XO0909` | note | vet --cost | a list update in a loop that copies the whole list every iteration: the list is also kept in the same iteration (stored, captured, or a name used after the update), so it is shared when the update runs (decision 0327) |
| `XO0910` | note | vet --cost | a value over 8 words copied where the source shows no copy: captured by a closure, or, in a loop or in a function called from one, an element of a collection wrapped whole in an Option or enum value (decision 0327) |
| `XO0911` | note | vet --cost | a view of a parameter's text or bytes (a slice, trim or cut made in a loop, or an element of its split or lines) stored in a field or a returned collection keeps the whole input alive; `clone()` it (decision 0330) |
| `XO0912` | warning | vet | retired in 0.34.0 (no longer reported): `u.0`, the pattern `uuid.Uuid(p)`, or `uuid.Uuid(s)` on a `uuid.Uuid` was deprecated in 0.33.0; a `uuid.Uuid` is now two Ints and those uses are type errors (std.md 24, decision 0387) |
| `XO0913` | note | vet --cost | in a loop, a slice of a Str or Bytes read only by index, length or equality: each iteration makes a view (a range check, a count and a drop); read the whole by offsets (knowledgebase/std-performance-guide.md) |
| `XO0914` | note | vet --cost | in a loop, a List of at most 8 elements made and only filled and read in the iteration: an allocation and a free every iteration; keep the values in locals or reuse one list made before the loop (knowledgebase/std-performance-guide.md) |
| `XO0915` | warning | vet --cost | a raw address (`raw.data`, `raw.bytes_addr`, `rt.obj_addr`, std internals) used after its value was released in the same block: a value is released at its last use, even inside the arguments of the call that takes its address, so the call reads freed memory; keep it alive with `raw.alive` or `raw.alive_str` after the last access (gotchas/raw-address-outlives-bytes.md) |
| `XO0916` | warning | vet | `time.format` or `time.parse` called with a layout that is a compile time string (a literal, a constant, or a `+` of them): each call parses the layout text again (5.4 and 4.7 of Go's wall), where a `const Layout` made with `time.layout` is parsed once (2.0 and 1.9); a layout built at run time is not reported, and `// xo:allow XO0916 REASON` silences a cold call (decision 0464) |
| `XO0917` | warning | vet | a valued enum's catch-all built directly from a run time value (`StorageClass.Unknown(s)`): a value a named variant has would become a second spelling of it; `E.from(s)` picks the named variant (decision 0493) |
| `XO0904` | warning | vet | a file an embed constant embeds is ignored or untracked by git, so a build of a clean checkout embeds something else or fails (decision 0304) |
| `XO0918` | note | vet | a tuple let whose names are only stored, in order, into other places: one destructuring assignment `(a, b) = e` says it (decision 0536, 0653) |
| `XO0919` | note | vet --cost | a struct element copied out of a List in a loop, or in a function called from one, only to read its fields, counting two or more of its heap fields up and down each time; read the fields in place (`xs[i].field`) or pass the index (knowledgebase/std-performance-guide.md) |
| `XO0920` | note | vet --cost | in a loop over a parameter's text or bytes, a builder push of one byte or rune from its elements in a function that appends no run: a runtime call per element; append runs of the source that stay as they are (knowledgebase/std-performance-guide.md) |
| `XO0921` | note | vet --cost | a List of constants, only read, made in a loop or in a function called from one: an allocation, a push per element and a free each time; make it a top level `const`, made once (knowledgebase/std-performance-guide.md) |
| `XO0922` | note | vet | std/json's `encode` output (`encode`, `encode_str`, `encode_indent`, `encode_indent_str`) in a function that writes a `<script` literal, not passed through `json.html_escape`: a value holding `</script>` closes the element (std 5) |
| `XO0923` | warning | vet | Int `+`, `-`, `*` or `<<` (or the assignment forms) on a value decoded from input (a byte of a Bytes or region.Region, a `get_`/`read_` u16 to u64 reader, a varint) that can reach 64 bits, in a function with no `if` comparing that value: a hostile input faults the program (section 8) instead of returning an error; `checked_*` or a bound first, or `// xo:allow XO0923 REASON` (decision 0761) |
| `XO0924` | warning | vet | retired before any release (0.57 development, task #1106): the png and jpeg image type deprecation it reported is `XO0925` from the types' `// xo:deprecated` markers (decision 0775) |
| `XO0925` | warning | checker | a name marked `// xo:deprecated` by the module that declares it (a function, type, constant, field, variant, or the module) used from another module, outside a deprecated declaration; xo build prints at most three per name and a count; the JSON carries `deprecated_since` and `use`; `xo fix` rewrites a `use =` or `use inline` mark (decision 0775) |
| `XO0926` | error | checker | an `// xo:deprecated` or `// xo:removed` marker that does not read, marks no declaration, names a `use` target the file cannot reach, asks `use inline` of what is not a one expression function, or (std) gives a SINCE later than the minor after std/VERSION (decision 0775) |
| `XO0927` | warning | vet | a `while` loop whose condition reads locals and calls nothing, with no `bound`, whose body never changes any of those locals (an assignment, a `var` method, a `var` argument) and cannot leave the loop (no break, return, `?`, or call that never returns): once the condition holds the loop never ends; `// xo:allow XO0927 REASON` keeps one (task #1189) |
| `XO0928` | warning | vet | a function that calls itself on every path through its body before it can return (an `if` with the call in both branches, a `match` with it in every arm; not in a loop body, a closure, or the right side of `&&`, `\|\|` or `??`): no call returns and the stack overflows; `// xo:allow XO0928 REASON` keeps one (task #1189) |
| `XO0929` | warning | vet | `Db.exec`, `Db.query` or `Db.query_row` of std/sql given a compile time string whose first statement (after spaces and `--` or `/* */` comments, any case) is `BEGIN`, `START TRANSACTION` or `SET autocommit = 0`: the pool closes a connection given back inside a transaction (task #1806), so the transaction ends with the call; use `Db.begin` or `Db.conn` (`Tx` and `Conn` are not reported; owner decision xw #815 C, task #1848) |
| `XO0930` | note | vet --cost | a `Mutex.with` closure that can return `Err` or be canceled at a wait (5.4) while its value holds a Bytes, List or Map: it keeps the value it was given, so its first write to that collection copies it on every call; do the waits and the fallible work outside `with` |
| `XO0931` | note | vet | a `while true`, `while { }` or `for _ in RANGE` loop whose body is only a match with an arm that only breaks (`None`, `Err`, `_`) and a `Some` or `Ok` arm with the work: write `while let PATTERN = EXPR { work }` (3.5); on a range the note says the range also caps the drain |
| `XO1001` | error | reserved | `std/sys/<os>` used outside the matching target arm (12.2) |
| `XO1101` | error | checker | Go package cannot be bound (not found, does not build, main package, or binding error) (retired in 0.56 with `use go`, decision 0746) |
| `XO1102` | error | checker | Go name exists but its signature does not map to Xo, so the binding skipped it (retired in 0.56 with `use go`, decision 0746) |
| `XO1103` | note | vet | per module report of `use go` packages and the functions that perform `go` (decision 0041) (retired in 0.56 with `use go`, decision 0746) |
| `XO1104` | error | checker | C header cannot be bound (not found, clang cannot read it, a `link` file is missing, or an unknown effect in its `uses`) |
| `XO1105` | error | checker | C function exists in the header but its signature does not map to Xo, so the binding skipped it |
| `XO1106` | error | checker | a value with no Go value passed to Go as `any`: `go.any(x)`'s argument or an element of a list literal for a `...any` parameter (decision 0412) (retired in 0.56 with `use go`, decision 0746) |
| `XO1107` | warning | checker | a List, Map or Set given to a Go function as `any` (`go.any(xs)` for an `any` parameter, or an element of a `...any` list): Go receives a copy, so a change it makes is not seen; not for a function compiler/check/goreads.xo lists as only reading, nor with `// xo:allow XO1107 <reason>` (core 4.4, decision 0491) (retired in 0.56 with `use go`, decision 0746) |
| `XO1108` | error | checker | `use go`, removed in 0.56 (decision 0746 stage 2): port the package to Xo, run it as a separate program or a service, or use a C library with `use c` (4.4) |
| `XO1109` | error | checker | a `fails` clause of `use c` names a function the header does not declare, or one whose result it cannot test (void, floating point, or unsigned or a pointer for `on negative`) (decision 0748 part 4) |
| `XO1112` | error | checker | a `nullable` clause of `use c` names a function the header does not declare, a position past its parameters, or a parameter that is not a pointer to a flat struct (xw decision #575 on ADR 0748) |
| `XO1113` | error | checker | an `extern "<os>" "<lib>"` function is missing `! CErr`, uses an unknown OS or `fails` condition, or uses an unsupported boundary type (decision 0840) |
| `XO1110` | error | checker | an `in` clause of `use c` names a function the header does not declare, a position past its parameters, or a parameter that is not a pointer (decision 0748 part 7) |
| `XO1201` | error | no GC check | construct, std API, or effect not available on the native backends (arm64, amd64, LLVM); planned or impossible |
| `XO1202` | error | native build | internal compiler error: an expression the checker recorded no type for reached the native build (a compiler bug; the build stops at its position instead of faulting) |
| `XO1301` | error | modules | malformed xo.mod require or deny line, xo.lock, or xo.work line, or a deny rule naming a package that does not exist (core 4.2, 4.3) |
| `XO1302` | error | modules | module version cannot be fetched from git or a module proxy (XO_PROXY): repository, tag, or version missing, or its xo.mod declares another path |
| `XO1303` | error | modules | module version is not in the module cache and the build is offline (XO_OFFLINE, --offline) |
| `XO1304` | error | modules | module tree does not match its xo.lock content hash (core 4.3) |
| `XO1305` | error | modules | xo.lock has no hash for a module version the build uses; run `xo mod tidy` |
| `XO1306` | error | checker | import of a package from a module that xo.mod does not require |
| `XO1307` | error | modules | vendor/ does not match xo.mod; run `xo vendor` |
| `XO1308` | error | build | release build (`xo build --release`, or `--ci`) while an xo.work workspace overrides required modules |
| `XO1309` | error | checker | call into a dependency performs an effect above its ceiling (`require ... uses ...` in xo.mod, `use ... uses ...` in xo.work) |
| `XO1310` | error | publish | `xo publish`: a minor or patch release removes or changes an export, or adds an effect to one |
| `XO1311` | error | publish | `xo publish`: the release cannot be made (not in a git repository, a subdirectory module path not ending in its directory, uncommitted changes, tag exists, version not above the last, wrong /vN path) |
| `XO1312` | error | checker | `use` of a package that a `deny` rule of xo.mod forbids (decision 0095) |
| `XO1313` | error | modules | a fetched module version disagrees with the checksum log (XO_SUMDB), or the log's signature or proofs do not verify (4.3, decision 0124) |
| `XO1314` | error | modules | the checksum log cannot be consulted, or XO_PROXY, XO_SUMDB, XO_NOPROXY, or XO_NOSUMDB is malformed (4.2, decisions 0124, 0126) |
| `XO1315` | note | checker | `edition 2026` in xo.mod (or `xo 2026` in xo.work) is the old name of `edition preview`; the fix rewrites it (13, decision 0155) |
| `XO1316` | error | checker, xo get | `use c` (and, until 0.56, `use go` of an impure Go package) in a required module without the consumer's `vouch` for that version (4.2, decision 0156) |
| `XO1317` | error | modules | a dependency's effects are wider than its `effects` line in xo.lock (4.3, decision 0156) |
| `XO1318` | error | modules | a module's tree cannot be read (an I/O error) for its content hash, the effect or escape hatch audit, or `xo mod tidy`'s import scan, so none of them answers from a partial tree (4.3, decision 0156) |
| `XO1319` | error | modules | a `use go` of a package outside Go's standard library whose Go module has no `require go` line in xo.mod (builds would follow its latest version); the fix adds the line with the version the binding resolved, and `xo mod tidy` adds it too (decision 0356) (retired in 0.56 with `use go`, decision 0746) |
| `XO1320` | error | modules | `xo mod tidy` with a `require go` pin whose go.sum hashes no binding has fetched yet (a fresh clone: .xo/gobind is not committed) and xo.lock does not hold: nothing is written; run `xo check` once, then tidy again (decision 0356) (retired in 0.56 with `use go`, decision 0746: tidy drops a `require go` line instead) |
| `XO1321` | error | modules | `xo vuln`: an entry of the vulnerability database affects this toolchain's version and the program imports a std module it names (or the toolchain itself); the fix is the first release that has the fix (decision 0647) |
| `XO1322` | error | modules | `xo vuln`: an entry of the vulnerability database affects a module version the program requires (xo.mod, xo.lock); the fix is the first version that has the fix (decision 0647) |
| `XO1323` | error | modules | `xo vuln`: the vulnerability database (`--db`, `$XO_VULNDB`, else https://vuln.xolang.org) cannot be read or is not OSV; exit 1, nothing is reported as safe (decision 0647) |
| `XO1401` | error | checker | allocation in a real-time function (literal, interpolation, `+` on Str or List, closure, growth method) |
| `XO1402` | error | checker | loop without a provable bound in a real-time function, or a `bound N` that is not a constant or is exceeded by a constant range |
| `XO1403` | error | checker | call in a real-time function of a function that is not real-time, a function value, or an interface method |
| `XO1404` | error | checker | recursion among real-time functions |
| `XO1405` | error | checker | blocking operation (channel, Mutex, scope, select, task) or capability effect in a real-time function |
| `XO1406` | error | checker | `CallSite.caller()` outside a function marked `uses caller` (in an unmarked function, at the top level, or in a closure; core 6.6, decision 0800) |
| `XO1407` | error | checker | a function marked `uses caller` named as a value (a function or method value): it is only called directly (core 6.6, decision 0800) |
| `XO1501` | error | build | `--stamp NAME=VALUE` names no `const NAME: Str = "..."` (a plain string literal) of the main module (decision 0165) |
| `XO1502` | error | build | the go command the Go backend runs (`$XO_GO`, else `go` on PATH) is older than Go 1.24, the oldest Go that builds generated programs and the runtime (decision 0176) Retired with the Go backend (decision 0746 stage 4): no build reports it. |
| `XO1503` | error | build | the Go backend finds no go command: `$XO_GO` is not an executable file, or there is no `go` on PATH; the native backends need none (decision 0176) Retired with the Go backend (decision 0746 stage 4): no build reports it. |
| `XO1504` | error | build | the program uses a std API the native runtime does not support on the build's target yet: reported by no build since stage 2 of decision 0197 (2026-10-12; stage 1 left out processes on Windows), and Windows builds default to the amd64 backend (decisions 0254, 0270); the message would name them, and the Go backend builds the program |
| `XO1505` | error | build | the LLVM backend's clang (`$XO_CLANG`, else `clang`, or `--cc`) is an LLVM clang older than 16, whose LLVM lacks llvm.threadlocal.address; Apple's clang (numbered apart) is not checked (gotchas/llvm-thread-local-constant.md) |
| `XO1506` | error | checker | `embed("...")` names no file, more than one for a `Str` or `Bytes` constant, a file that cannot be read, or more than an embed may hold (64 MiB each, 256 MiB a program; decision 0304) |
| `XO1507` | error | checker | an `embed` path leaves the module: absolute, `..`, `.`, an empty segment, or a symbolic link (decision 0304) |
| `XO1508` | error | checker | a `Str` embed constant's file is not valid UTF-8; declare it `Bytes` (decision 0304) |
| `XO1509` | error | checker | `embed` used other than as the initializer of a constant typed `Str`, `Bytes`, or `embed.Dir`, with one plain string literal (decision 0304) |
| `XO1510` | error | build | a function the native backends are about to generate disagrees with this build's definitions: a call's argument or result types, a closure, or a field or payload access do not match the callee or type (decision 0342: a stale cached piece, such as a front end body naming a helper this build defines otherwise, or, when it repeats with the cache off, a code generator bug such as a call resolved to the wrong method); rebuild with `XO_BACKEND_CACHE=off` and report it |
| `XO1511` | warning | checker | `read`, `read_text`, or `contains` on an `embed.Dir` constant, or a literal `.sub` of one, with a literal path it holds no file at; a key ending in the path is offered as a fix (decision 0304) |
| `XO1512` | error | build | under `XO_BACKEND_CACHE=verify`, a build, run, or test the run cache would have served differs from its rebuild, in the binary or in what the build printed: an input the entry does not list, or a build that is not reproducible (decision 0360) |
| `XO1513` | error | build | a command the WASI build of xo (`xo` built for wasip1/wasm) does not offer: it needs a process, a socket or a system tool that WASI preview1 does not have (`run`, `test`, `serve`, `get`, `build --backend=llvm`, ...); printed as `xo: COMMAND is not available in the WASI build`, exit status 2 (decision 0405) |
| `XO1514` | error | build | a program that calls `http.serve_component` built for wasip1/wasm, which `--backend=wasm` alone is; it builds with `--targets=wasip2/wasm` (decision 0447) |
| `XO1515` | error | build | a program built for wasip2/wasm reaches what its world does not have: processes, or files or sockets in a `wasi:http` component (a command has `wasi:filesystem` since 2026-11-02 and `wasi:sockets` since 2026-11-03); the message names the call and how it is reached (decision 0447); on wasip3/wasm also a program that is not a `wasi:http` component (stage 5) |
| `XO1516` | error | build | a program built for wasip2/wasm whose main never calls `http.serve_component` (decision 0447); no longer reported since stage 3 (2026-11-02), when such a program became a `wasi:cli/command` component |
| `XO1517` | error | build | a windows program's resource input that cannot be used: the `--versioninfo` JSON cannot be read or parsed, an `--icon` file cannot be read or is not an icon, a `--manifest` file cannot be read; the message carries goversioninfo's text (decision 0560) |
| `XO1518` | error | checker | a function's `as c "name"` clause breaks a C export rule: a method, not `pub fn`, generic, a `var` parameter, a Bool or function type parameter, more than 8 integer parameter words, a Bytes, Str, Bool or function type result, a name that is not a C identifier or starts with `xo_` (decision 0574) |
| `XO1519` | error | checker | `embed.build` breaks a rule: a target other than `wasip1/wasm`, a package outside the declaring module (or the declaring package itself), arguments that are not two plain string literals, a constant not typed `Bytes`, or an `embed.build` in a package that `embed.build` builds (decision 0663) |
| `XO1522` | error | checker | a kernel made by name (a `@kernel_new` call in a struct literal of a `@kernel_source` struct) that none of the struct's embedded kernel sources declares (decision 0770) |
| `XO1523` | error | checker | a `@kernel_call` call passes a number of buffers that is not the kernel's highest buffer slot plus one (more than it, when part of the list has an unknown length) (decision 0770) |
| `XO1524` | error | checker | a `@kernel_call` call passes fewer parameter words than the kernel reads (decision 0770) |
| `XO1525` | error | checker | a `@kernel_call` call whose kernel argument the checker cannot follow to the name it was made with, outside a `@kernel_unchecked` function (decision 0770) |
| `XO1529` | error | checker | a parameter word made by a `@kernel_word: uint` (or `float`) function is passed where the kernel's source reads the word as a float's bits (or an integer) (decision 0770) |
| `XO1528` | error | checker | a buffer whose field is tagged `@kernel_buf: const ...` is passed to a kernel slot the source declares without `const` (decision 0770) |
| `XO1527` | error | checker | a kernel name that two of a struct's `@kernel_source` files declare with different buffers or parameter words (decision 0770) |
| `XO1526` | error | checker | a buffer whose field is tagged `@kernel_buf: TYPE` is passed to a kernel slot of another element type (decision 0770 stage 2) |
| `XO1530` | error | checker | a tensor expression's static or symbolic dimension disagrees with the expected shape contract (`@shape`, `matmul`, `rmsnorm`, broadcast; decision 0794) |
| `XO1531` | error | checker | a tensor expression's rank differs from what a `@shape` contract or fixed-rank `std/ndarray` operation requires (decision 0794) |
| `XO1533` | error | build | `xo cover`: the coverage profile names a source file that is not under the directory (positional or `--dir=DIR`, default the working directory) or the std in use (decision 0808) |
| `XO1532` | error | checker | invalid static `reshape`, `permute`, axis index, or element count on a `std/ndarray` operation (decision 0794) |
| `XO1534` | error | bench | `xo bench --ab`: `--runtime` without a wasm `--targets`, a target other than `wasip1/wasm` or `wasip2/wasm`, or `--runtime=node` with `wasip2/wasm` (decision 0835) |
| `XO1535` | error | checker | a struct literal initializes `@kernel_new` fields without resolving at least one embedded kernel source via `@kernel_source:` or a direct embed argument (decision 0770) |
| `XO1536` | error | checker | an MSL kernel's static `threadgroup` memory exceeds 32768 bytes, or a `@kernel_call` passes a constant `group_width` that violates `// xo:tg_size N` or `[[max_total_threads_per_threadgroup(N)]]` (decision 0770) |
| `XO1521` | error | build | a Linux program linked with no C library (no `use c`, decision 0206), built with the LLVM backend and `$XO_CLANG`, whose link adds an object (a clang wrapper's) that calls a symbol such a link does not define; found before the compile by a probe link through that clang, and names the object and the symbol (`XO_NOLIBC=0` links the C library) |

`XO1001` is reserved: no `std/sys/<os>` module exists yet (14), so it is
never reported.

Faults (8) that have a stable code print it in their message:

| Code | Fault |
|---|---|
| `XO-F001` | deadlock: every task is blocked on another task (11.4) |
| `XO-F004` | `Mutex.with` or `with_read` called re entrantly on a mutex the task holds (5.4) |
| `XO-F005` | a shielded `defer` ran longer than 5 seconds (3.5) |
| `XO-F006` | a loop started more iterations than its `bound N` (3.5) |
| `XO-F007` | a real-time section allocated (6.5, native builds) |
| `XO-F008` | shielded code under a resource budget ran past twice a ceiling (std.md 7, decision 0173) |
| `XO-F009` | a constant read during its own initialization, through a function its initializer calls (core 3.1, decision 0332) |
| `XO-F010` | `Mutex.with` or `with_read` on a mutex poisoned by a fault inside an earlier `with`, until `reset` (5.4, decision 0482) |
| `XO-F011` | a `MutBytes` atomic load or store whose address is not a multiple of its width (std.md, decision 0817) |

### 10.7 Deprecation markers

A module marks a public name it will remove with a comment directive
among the comment lines directly above the declaration, field or variant
(decision 0775):

```xo
// xo:deprecated 0.57 use = twice: renamed
pub fn double(x: Int) -> Int { x * 2 }

// xo:deprecated 0.57 use inline
pub fn add_one(x: Int) -> Int { twice(x) + 1 }
```

- `// xo:deprecated SINCE [use NAME | use = NAME | use inline] [: MESSAGE]`.
  SINCE is the release that first reports it (`0.57`, `0.57.1`); in std
  it may not be later than the minor after std/VERSION (the minor in
  development). `use NAME` names the replacement
  as the declaring file writes it: a member of the module (`twice`,
  `Model.Rgb`) or `IMPORT.NAME` through one of the file's imports.
  `use = NAME` says the replacement has the same shape, so `xo fix`
  renames each use. `use inline` (a function or method whose body is one
  expression) lets `xo fix` write the body at each call, the parameters
  replaced by the arguments. MESSAGE is free text.
- `// xo:deprecated module SINCE [use PATH] [: MESSAGE]` in any file of a
  module marks the whole module: each import of it is reported.
- `// xo:removed SINCE NAME [use NAME2] [: MESSAGE]` is a tombstone for a
  name already removed (NAME is `Type.member` for a method, field or
  variant): a use of it fails with the usual unknown name error (`XO0601`)
  and a note naming the removal and what to write. Tombstones are dropped
  at 1.0's first frozen edition.

Each use of a marked name from another module is `XO0925`, a checker
warning, so `xo check`, `xo build`, `xo vet` and the language server
report it; it never fails a build. Uses inside the declaring module and
inside a declaration that is itself deprecated are not reported, and
`// xo:allow XO0925 REASON` on the line or the one above keeps a use.
`xo build` prints at most three per name and a count line for the rest.
The JSON diagnostic (10.2) adds `deprecated_since` (SINCE) and `use`
(NAME, `inline`, or empty). A marker that does not read, marks no
declaration, names a `use` target the file cannot reach, or asks `use
inline` of what is not a one expression function is `XO0926`, an error
in the declaring module. The marker changes nothing at run time.

---

## 11. Debugging [P1 basics, P2 replay]

### 11.1 Error traces

Each `?` that propagates an error appends a frame:

```
LoadErr.Db(msg: "timeout")
  at users.fetch_user(id=42)          users/fetch.xo:18
  at api.get_profile(req=GET /u/42)   api/profile.xo:7
```

- Frames record function, location, and parameters that implement `Debug`,
  truncated to 64 bytes each. `Secret[T]` prints `<redacted>`. Capability
  parameters are left out. Frames are built only when an error
  propagates; the success path records nothing.
- Frames are recorded in every build, debug and release (decision 0092).
  A frame keeps a copy of each parameter value and produces its `Debug`
  text only when the trace is printed (the error report of `main`, a
  crash bundle, a test failure, a handler's error log), formatting no
  more of a value than the 64 bytes it shows. The text is what it would
  have been at the `?`: values are immutable or copied on write, and the
  few whose `Debug` text can change in place (`Buf`, `Atomic`) are
  formatted when captured. A parameter of 256 bytes or more is formatted
  when captured too, on the native backends (decision 0632): the frame
  keeps its text, made only as far as the 64 bytes it shows, instead of
  a copy of the value; the printed text is the same.
- `--error-args=off` (any build, decision 0354; `--error-args=false`
  too) records the function and location only and prints `(...)` for
  the parameters: `at users.fetch_user(...)   users/fetch.xo:18`.
- **[later]** A last line naming the task and its scope
  (`in task "handler#913" (scope api.serve)`) is planned.
- Native backends (`--no-gc`, LLVM, arm64) record the same frames
  (decision 0104) and print them in main's error report; test reports,
  handler logs, and crash bundles do not show them there yet (10.1).

### 11.2 Crash bundles

On a fault reaching `main`, an unhandled error from `main`, or an isolated
fault in a server, the runtime writes `<name>-<time>.xocrash` containing: the
error or fault with frames, the task tree, build id, source hashes, target, and
**[P2]** the effect trace for the failing request, and prints its path on
standard error (`crash bundle: PATH`). Bundles go to `$XO_CRASH_DIR`, else
`<user cache>/xo/crash`, which keeps the newest 100 (owner, 2026-10-22)
and which `xo clean -cache` does not empty; `XO_CRASH_DIR=off` writes no
bundle and prints no line. A trace over 1 MiB is left out of the bundle
with a `trace_omitted` note (replay the recording's own file). Native builds on Linux and
macOS **[in progress, task #738]** write the bundle for a fault reaching
`main` and an error from `main`: the same file name, place and stderr
line, and the keys `args`, `kind`, `error` and `frames` or `fault`,
`code`, `location`, `detail` and `stack`, `target` and `time`, and for
a recorded run (11.3, `XO_RECORD`) `trace`: the trace's lines up to the
crash, redacted, and its end, so `xo replay FILE.xocrash` (or
`XO_REPLAY=FILE.xocrash`) replays to the same crash and ends with `xo
replay: reproduced the crash: fault: CODE: TEXT at FILE:LINE:COL, exit
status 70 (K effects)` (`error: TEXT, exit status 1` for an error), or
diverges with status 3; a bundle with no trace is refused with status 3.
A `--ring` binary's bundle carries its effect rings (11.3). The task
tree, an isolated server fault's bundle and any bundle on Windows or WASI
are not written there yet.

### 11.3 Record and replay [P2]

All effect calls go through capability values, so the runtime can log each
call and its result, plus scheduler decisions.

- `xo run --record=trace.xotrace` (or `XO_RECORD=trace.xotrace` for any built
  binary) records a full run. Values of type `Secret[T]` are recorded redacted;
  `xo replay` then requires them from the environment and exits with status 3
  naming the missing one.
- Native recording **[in progress, decision 0350 stage 4]**: `xo run
  --backend=native --record=trace.xotrace` builds a deterministic run
  (7.4) and the native runtime writes the trace, in the same layout, each
  effect as it happens (so a killed run leaves the effects up to that
  point); `xo replay` reads the backend from the trace's header and
  replays natively, answering each effect from the trace without doing
  it, and ends with `xo replay: identical run: exit status N (K effects)`
  (`identical run: error: TEXT, exit status 1 (K effects)` when `main`
  returned an error, which the trace's end keeps and a replay checks)
  or, with status 3, `xo replay: diverged from FILE after K effects:` and
  the call that differs (the program's and the trace's, each with its
  source line) or the one the trace has no answer for. Every effect
  carries the place in the program that made it (`"at":"main.xo:12"`)
  and its task's number (`"t"`: tasks are numbered in spawn order). A
  replay runs on the recording's seed; the trace keeps each scheduling
  decision where it happened among the effects, the task picked and,
  when the running task yielded at a scheduling point, how many points
  it had passed since the last effect or pick (`{"s":"2","p":3}`). A
  replay makes the same decisions at the same points: it yields where
  the recording did and runs the task the recording ran, waiting for it
  when it is not ready yet (a sleeper whose timer has not fired), so an
  interleaving that the clock decided is replayed, not only one the
  seed decided. A recorded task that never becomes ready is a
  divergence after 30 s (`the recording picked task N, which is not
  ready`), as is a switch at another effect than the recording's.
  Recorded so far: `Clock.now`; `Rand` (int, float, bool, bytes, and
  shuffle through them); `Env` (args, get, vars, program, hostname, and
  home through get); `Stdio` reads (read_line, read_bytes, read_all);
  `Fs` by path (read, write, stat, exists, read_dir, walk, rename,
  remove, remove_all, create_dir_all, create_temp, copy, mode, set_mode,
  set_modified, symlink, read_link, disk_usage, append, and `lock` and
  `try_lock`: a replay locks no file; `read_mapped`, `hard_link`,
  `same_file`, `create_temp_dir`, `write_atomic`); open files
  (`Fs.open`, `create`, `open_append`, `open_rw`, `create_new`, and a
  `File`'s read, read_at, read_line, write, write_at, seek, truncate,
  stat, sync, close: a replay holds the null device in the file's place
  and reads and writes nothing). std/http's server and client are
  recorded by their connections' reads and writes, over HTTP/1.1 and
  HTTP/2, and the signal that stops a program (SIGINT, SIGTERM) by its
  place, so a server recorded until it is stopped and a client's
  exchanges replay offline. TLS (std/tls's connections and std/http's)
  is recorded below its engine (owner 2026-11-23): the connection's raw
  bytes and the entropy the engine drew, so a replay runs the real
  handshake and record layer and holds the recorded session
  (`tls_state`, the peer's certificates, exporters, a verify hook's
  calls and a resumed session are the recording's). Such a trace holds
  the session's randomness: with it the recorded bytes decrypt, so
  treat it as the plaintext it carries. std/dns's lookups are recorded.
  Timers (a sleep, a deadline, a `select` timeout, `task.with_timeout`)
  run on recorded time: the trace says where each one fired, and a
  replay fires it there and nowhere else, however long the replay's own
  steps take, so a wait that a deadline ended in the recording ends the
  same way and a replay does not wait out a sleep.
  The recorder's own variables (`XO_RECORD`, `XO_REPLAY`) are not in
  the program's environment nor a child's. std/pty and what the
  terminal says of the standard streams (`is_tty`, the width, raw
  input) are recorded: a replay changes no terminal setting. What a
  command run on the program's own streams (`Cmd.run`) writes to them
  is recorded, and a replay writes it again, when neither standard
  output nor standard error is a terminal: the recording collects the
  child's output and passes it on when the child has ended, standard
  output before standard error. On a terminal the child keeps the
  terminal and its output is in no trace; nor is that of a spawned
  `Child` that inherits the streams. A command is recorded with the
  variables the program set, changed or added, not the ones it
  inherits unchanged: those are not in the trace and may differ in the
  run that replays.
  A `Secret[T]` of text or bytes is redacted (decision 0350; owner
  2026-11-22): from the moment the program makes it no line written
  holds its value, and the end of the run redacts the lines written
  before (the `env.get` that read it), puts a line naming the variable
  it came from after the header, and changes the header's
  `"redacted": false` to `true`. `xo replay` takes the value from that
  variable or `XO_REPLAY_SECRET_N`, as for the Go backend's traces. Two
  gaps: a run that is killed leaves `"redacted": false` and whatever was
  written before each value became a Secret in clear (`xo replay` warns
  on such a trace: treat it as secret); and a value inside recorded
  bytes (a file's or a command's output, written as base64) is not
  found.
  A command run to its end is recorded (`Proc.run`, a `Cmd`'s `output`
  and `run`, a pipeline: its exit status, output and usage), and a
  replay starts no process. A spawned `Child` is recorded too (`spawn`,
  `pid`, `write`, `read`, `read_err`, `read_line`, `wait`,
  `kill_group`): a replay holds a handle with no process behind it, and
  `close_stdin`, `kill` and a read deadline do nothing there, their
  effect being in the answers that follow. The process's own `pid`,
  `ppid`, `usage` and `children_usage` are recorded (a replay is
  another process and gives the recorded ones), and `Proc.kill`, which
  a replay does not send. A signal that reaches `notify`'s channels is recorded with its place between two tasks; a replay gets none of its own and hands over the recorded ones there.
  `Clock.sleep` waits again in a replay (for the recorded task, not for
  the time). `Net` over TCP is recorded: `listen` (with the address it
  got), `Listener.accept`, `dial`, and a connection's `read` (its bytes)
  and `write`; a replay opens no socket (the listener and the
  connections are in memory stand-ins), and a call that waited in the
  recording (an accept, a read with nothing to read yet) waits for its
  turn in the trace. `lookup_host`, a connection's `local_addr` and
  `remote_addr` and `close_write` are recorded too; a deadline is not
  armed in a replay (a recorded timeout is an answer like any other).
  `interfaces` gives the recorded machine's. Datagrams (std/udp) are
  recorded too: a replay opens no socket and gives each recorded
  datagram with its sender. The header carries a hash of each of the program's source
  files and of xo.mod; `xo replay` names the files changed, added or
  removed since. A trace holds what the program saw of the machine it ran
  on (its interfaces and addresses, host name, paths, a command's
  output): treat it as that machine's data. A recording is native on linux and
  darwin (decision 0350 stage 5); a native recording's crash bundle holds
  its effect trace (11.2). A trace a Go backend build recorded no longer
  replays (decision 0746 stage 4).
- Calls into C (`use c`, 4.5) are recorded at the boundary in a native
  recording (decision 0093): a call whose arguments and results are boundary values
  (integers, Bools, floats, text, bytes, a struct of those as the
  result) is answered from the trace as `ffi.call(<name>, <argument
  hash>)`, and one that passes or returns a C handle runs again (it is
  not written to the trace). Each binding's doc comment already says which applies
  (`/// Replay: by value` or `/// Replay: a C handle crosses`).
- In production, effect rings: a binary built with `xo build --ring`
  (native backends, linux and darwin; not with `--seed`) and run with
  `XO_RING=N` keeps the trace lines of the last N effects of main and its
  tasks, and of each accepted connection with its tasks (one ring each),
  in memory, and a crash bundle carries main's ring and the failing
  task's, header `"mode":"ring"`, Secret values redacted. A binary built
  without `--ring` keeps none: with `XO_RING` set it prints `xo: XO_RING
  is set but this program was not built with xo build --ring; no effects
  are kept` and runs on; a value that is not a positive number is named
  and the program runs without a ring. Such a bundle replays (`xo replay
  FILE.xocrash`, a `--seed` build with `XO_REPLAY`) only when it holds
  every effect of the run: one whose ring dropped its first effects
  (`"dropped"` in the header) or whose effect numbers skip those another
  connection's ring kept is refused with status 3 and the reason. To
  replay any run, record it whole (`xo run --record`).
- `xo replay trace.xotrace` (or a `.xocrash`) re executes the program offline
  with identical effect results and interleavings.
- **[later]** `xo debug --replay trace.xotrace` steps backward (11.5's `xo debug` runs forward only).
- `xo why <expr> --at file:line` traces where a value came from (the
  assignments, calls, and effect results that produced it) using the replay.

### 11.4 Live inspection

- `xo dump <pid>` (or SIGQUIT) prints the task tree: each scope, its children,
  and what each task is blocked on, with locations. The program keeps running
  (unlike a Go program's default SIGQUIT, which exits); the dump goes to the
  program's standard error and to `$XO_DUMP_DIR` (or the temp dir) as
  `xo-dump-<pid>.txt`, a new file of mode 0600 that replaces an earlier one
  and is never written through a symbolic link. `xo dump` creates the empty
  request file `xo-dump-<pid>.txt.quiet` beside it before SIGQUIT and removes
  it afterwards: the program then writes the dump file alone (the command
  prints its text on standard output), so a capture of both streams holds one
  copy, while a direct SIGQUIT writes standard error as well. On the native backends
  (decision 0251) a task's wait is named as on the Go backend (`blocked in
  receive at main.xo:5`); the scopes' own sites and the holders of a mutex
  are not shown yet. A native test binary has one too (written to the
  process's real standard error, not the test's): when a test runs
  past `xo test --timeout`, the harness sends SIGQUIT before it kills the
  process and the failure shows the task tree under the timeout's line.
- **[P2]** Deadlocks are detected by the runtime and reported as a wait cycle
  with locations (fault `XO-F001`, exit status 70, crash bundle). A task
  counts as blocked when it waits on another task (channel, mutex, semaphore,
  `await`, scope end, `Once`); waits on timers, `after`, `task.stopping()`,
  signals, and I/O do not. In test worlds the report is immediate; real runs
  report after 200 ms with no progress. Native builds (decision 0068), which
  have no timers, I/O, or signals, report at once when every task is blocked
  and none is queued, with a report of who waits: the wait cycle through
  `await`, scope ends and mutex holders (`held by task 3 since main.xo:8`),
  else every blocked task, at the first one's location; channels and
  mutexes are not named by the place that made them (task #842). The
  locations where tasks wait (`at`, `since`) come from the line table, so
  a build without debug information (on the LLVM backend `-s`, and
  `--release` without `--debug-info`) prints the report without them;
  `spawned at` stays.
- `dbg(expr)` prints the expression source and its `Debug` value, returns the
  value, and is rejected by `xo build --ci` (decision 0265). It prints one
  line on standard error, `[file.xo:LINE:COL] expr = value`, on every
  backend, `--no-gc` included. It needs no capability: it is the one output
  a function may produce without `Stdio`, and it is not part of a
  function's effects, so adding one changes no signature. `xo build
  --release` and `--dbg=off` (any build, decision 0354) compile
  `dbg(expr)` to `expr` (the value is computed, nothing prints); other
  builds keep it, and `--release --dbg=on` keeps it in a release build. `xo vet` warns (XO0901), and
  real-time functions reject it (XO1405) because its write blocks.

### 11.5 Debugger protocol

What is built (decision 0253 stage 2, 2026-11-05): `xo debug [--batch]
[--json] [-c CMD]... PROG [ARGS]` runs PROG, a native executable with its
debug information (or a program's directory or `.xo` file, which it
builds first with `--opt=O0` into a temporary directory, ADR 0777), under the debugger on macOS arm64: started stopped
with ASLR off (its addresses are its file's DWARF addresses), `break`
plants a trap (`brk #0`) at each of the location's addresses, `run`
starts it and `continue` resumes it (over the trap it stopped at by one
single stepped instruction) until a breakpoint, a Xo fault no
`task.isolate` catches (`stopped at a fault: MESSAGE at FILE:LINE:COL`,
at its raise with the faulting frame selected, decision 0776), a
hardware fault (`stopped by exception N`, the Mach exception), or its
exit (`the program exited with status N`); at a stop every thread of the
program is suspended, and `backtrace`, `frame`, `locals`, `print` and
`threads` read the stopped thread and the program's memory. A Str or
Bytes shows as its quoted text, a List as its items (`[1, 2, 3]`, the
first 64, then `... (N items)`). `step` (stage 3) runs the stopped
thread alone, an instruction at a time, to the start of a statement of
another line (the line table's `is_stmt` rows), into a call (inlined or
not; a call into code without line information is run over); `next`
runs calls over (with every thread, to a temporary trap at the return
address in the same frame) and calls inlined from the same line, so it
stops at the frame's next line (a call inlined from another line stops
it at that call's first statement with the frame selected); `finish`
runs the selected frame out: an inlined call until its code is left
(its caller's frame selected), a function to its caller's return
address in the caller's frame. A frame is told by its canonical frame
address (the unwinder's) and then its inlined depth, so recursion and a
tail call are handled. A breakpoint or fault on the way stops them. The commands come from `-c` (`--batch`
echoes each as `(xo) CMD`), else from standard input; the program is
ended after the last one or `quit`. The process needs the
`com.apple.security.cs.debugger` entitlement on xo, or `get-task-allow`
on the program, and Developer Mode: a darwin build with debug
information that is not `--release` or `-s` carries `get-task-allow` in
its ad hoc signature, `xo build --entitlement=KEY` adds others, and the
checkout's and a release's xo carry the debugger's (decision 0253
point 5).

On Linux (stage 6, 2026-11-05: arm64, then x86_64) the same commands
run the program under ptrace: started with fork, seized (PTRACE_SEIZE,
with every thread it makes traced and the program ended with xo), and
stopped at its exec; Xo's executables are fixed address (ET_EXEC), so
nothing turns ASLR off. A trap is `brk #0` (arm64) or `int3` (x86_64,
the pc moved back on it at the stop), written with PTRACE_POKEDATA; a
stop interrupts every other thread (PTRACE_INTERRUPT); memory is read
with process_vm_readv; a fault is reported as `stopped by exception N`
with the Mach numbering (1 bad access, 2 bad instruction, 3 arithmetic)
and its signal delivered when the program runs on; signals the program
handles itself (SIGURG's preemption, SIGCHLD, SIGPIPE) pass without a
stop. `attach` and `-p` read the process's threads from /proc/PID/task,
seize each (no kill on the debugger's exit) and stop it, until no new
thread appears, and find the executable's load address from its ELF
header in memory; `quit` detaches and the program runs on. A security
module may forbid ptrace: Yama's ptrace_scope 1 (the default of many
distributions, and of WSL) lets a process attach only to its own
descendants, so `-p` of an unrelated process fails there (the error
says so) unless the debugger runs as root or the scope is 0.

On Windows (amd64) the debugger uses the system's debugging functions: the
program is started with CreateProcessW and DEBUG_ONLY_THIS_PROCESS (through
std's process launch, so its standard handles are set up as `xo run`'s), its
debug events come from WaitForDebugEventEx, memory through
Read/WriteProcessMemory with FlushInstructionCache after a trap's write,
registers and the trap flag (a step) through Get/SetThreadContext, and the
other threads are suspended at a stop (SuspendThread). The image is loaded
where ASLR puts it, so the debug information is moved by its load address
at each run. `attach` and `-p` use DebugActiveProcess, and `quit` detaches
(DebugActiveProcessStop), leaving the program running. Frames are unwound by
the image's .pdata and its unwind codes (a PE has no .eh_frame), with an
epilog's own instructions at the first frame. Breakpoint files match with
either separator and a drive's path in any case.

`tasks` and `task N [bt]` (stage 4, 2026-11-05) read the stopped
program's tasks from the runtime's own records in its memory, as `xo
dump` walks them from inside (decision 0251): the static words from the
`xo_static` DWARF variable (else its symbol), the root contexts'
registry, and each root's cancellation nodes. `tasks` lists the tree as
`xo dump` does, one line each (main is task 1, numbered depth first; a
scope's line has no number): `task N (spawned at FILE:LINE)` and its
state: `running`, `ready`, `blocked in OP at FILE:LINE` (OP one of
receive, send, select, Mutex.with, await, sleep, network I/O, serve,
advance; the location the first frame of the program's own code, not
std's), `in scope`, `running (in a scope)` (a task in a scope whose
body runs: its own code runs; JSON `"body_running":true`, task #2127),
or `waiting for its tasks` (a scope's body),
`(canceled)` after a canceled one. `task N` selects a blocked task's
frames, read from its fiber's saved stack (or a root's wait from the
park's frame pointers), with the frame of the program's code where it
waits selected, so `locals`, `print` and `frame` read the task there
until the next stop; `task N bt` also prints its backtrace. A running
task's frames are its thread's: the worker whose running fiber is the
task's, and the thread whose stack pointer is in that fiber's stack,
with its live registers. A task `in scope` waits where the deepest
scope of its context waits, so `task N` reads that scope's body: its
frames (task #1095), or, when that body runs, the frames of the thread
running the task's fiber (main's too). A ready task has no frames to read, and
neither does a task run inline on another's fiber. `poller` (task #1095)
lists the poller's pending timers, the earliest first, each with the task
its park wakes (or `a runtime timer (a function)`), and then each task
blocked in network I/O or serve with its deadline's timer or `no
deadline: only readiness, a kick or a cancel wakes it`. Deadlines are
shown in milliseconds from the earliest pending one, since the debugger
does not read the program's monotonic clock. The record layouts the debugger reads are copies of
std/native/llrt's, each marked with its source and checked by
TestRuntimeLayoutCopies.

`xo debug -p PID PROG` (stage 4) attaches to a running process instead
of starting one (the command `attach PID`, run first): every thread is
suspended and the first one selected; the executable's ASLR slide is
found from the threads (a return address into it, then the page aligned
slide whose memory holds the executable's Mach-O header and load
commands byte for byte), and the debug information and unwind tables are
moved by it. PROG must be the process's executable (else the attach is
refused). `quit` detaches: the traps are taken out, the exception ports
reset to none, and every thread resumed, so the program runs on; `run` is
refused in an attached session; the program's end is `the program ended`
(its exit status is its parent's).

Before it (decision 0253 stages 1 and 5's protocol, 2026-10-17):
`xo dev debug` (hidden) runs the debugger's commands on a recorded,
stopped thread (`--snap FILE`, as lldb or gdb recorded it): `break`
resolves a FILE:LINE or a function to its addresses, and `backtrace`
(inlined calls as frames), `frame`, `locals`, `print` (a field path),
`threads` and `quit` read the snapshot through the program's DWARF and
unwind tables. With `--json` each command gives one JSON line, the
protocol's version 1 below; with no `-c` it reads commands from standard
input. There `run` and `continue` answer that the session is a recorded
thread.

**[later]** Not built: conditional
breakpoints, a break on a contract failure, evaluating expressions
(beyond `print`'s field path), stepping back over a replay (11.3), and
DAP's `pause`.

`xo debug --dap` (decision 0504, 0253's stage 7, 2026-11-05) serves the
Debug Adapter Protocol on standard input and output (Content-Length
framing) for editors, each request mapped onto the session's commands
through this protocol: `initialize`; `launch` (`program`, `args`, `cwd`)
answered and followed by the `initialized` event; `setBreakpoints` (a
source's lines, by its path, else its base name; `verified` when the line
has code); `configurationDone` runs the program; `continue`, `next`,
`stepIn`, `stepOut` are continue, next, step, finish; `threads`,
`stackTrace` (inlined calls as frames, from the frame the stop selected;
a source's `path` absolute: relative to `cwd`, std's files in xo's std),
`scopes` (one, Locals), `variables` (a struct value's fields as children),
`evaluate` (print's field path); `disconnect`. Stops are `stopped` events
(`breakpoint`, `step`, `exception`; a fault is `exception` with
`description` `fault`; every thread stopped), the end is
`exited` then `terminated`, and the program's standard output and error
(written to a file, since standard output is the protocol) are `output`
events at each stop. While the program runs, the adapter reads no request
(no `pause`). An `attach` request (`processId`, else `pid`, and
`program`, its executable) takes a running process instead (stage 4's
`attach PID`): `configurationDone` attaches and reports a `stopped`
event (`pause`, every thread stopped), and `disconnect` detaches,
leaving it running; its output is not captured.

The protocol's version 1 (decision 0253; compiler/debug session.xo;
`xo debug --json`, and `xo dev debug --json` on a recorded thread): each command (decision 0253 point 4) gives one line, an
object with `v` (1), `cmd` (the command's long name: `break`, `delete`,
`run`, `continue`, `step`, `next`, `finish`, `print`, `locals`,
`backtrace`, `frame`, `tasks`, `task`, `poller`, `threads`, `attach`, `quit`; `""` for a line
that is not a command), and `ok`. With `ok` false the object has `error`
(the text), nothing else. With `ok` true, by command:

- `break`: `id`, `locations` (each `{pc, file, line}`; `pc` is a `"0x..."`
  string, `file` a base name).
- `delete`: `id`.
- `run`, `continue`, `step`, `next`, `finish`: `stop`: `"step"` (a
  step or next that reached its line) or `"finish"` with `thread` and
  `frame`; `"breakpoint"` with `id`, `thread` and
  `frame` (the innermost, as in `backtrace`); `"exception"` with
  `exception`, `code`, `subcode` (the Mach exception's; on Windows the
  faulting instruction's address), `slide` (the executable's load address
  less its linked one, so `subcode - slide` is the address in its
  disassembly), `thread` and `frame`; `"fault"` (task #245: a fault no
  `task.isolate` on the stack catches, stopped at its raise before the
  unwind runs any cleanup, so the faulting function's variables still
  hold their values) with `message`, `location` (`file:line:col`),
  `thread` and `frame` (the innermost outside the runtime, which the stop
  selects; continue unwinds it, prints its traceback and exits with
  status 70); `"exited"` with `status`; `"signaled"` with `signal`;
  `"timeout"` with `ms` (`--timeout`: no stop within it, the program
  ended or, attached, detached and left running);
  `"ended"` (an attached program's end); `"gone"` (Linux and FreeBSD:
  the program is no longer there to wait for and its end was not seen,
  so no status).
- `attach`: `stop` `"attached"` with `pid`, `slide` (`"0x..."`),
  `threads` (their count), `thread` and `frame`.
- `backtrace`: `frames`, each `{index, pc, function, inlined, file, path,
  line, selected}` (`path` the file as the line table names it); an inlined call is a frame of its own (`inlined` true) with
  its physical frame's `pc`, innermost first.
- `frame`: `frame`, one frame as in `backtrace`.
- `locals`: `frame` (the selected frame's index), `vars`, each `{name,
  type, param, text}` and `value`, or `error` instead of `value` when the
  variable cannot be read there (`text` then says why, as
  `<optimized out>`, or `<optimized out: last used at LINE>` for a
  variable past its last use in a build without `--opt=O0`, ADR 0777).
- `print`: `frame`, `path` (`p.a.x`), `text`, `value`.
- `tasks`: `tasks`, each `{id, depth, kind, spawned, state, op, at,
  canceled}` (`kind` main, runtime, task or scope; `id` 0 for a scope;
  `state` running, ready, blocked, in scope or waiting).
- `task`: `task` (one as in `tasks`) and `frames`, the task's frames as in
  `backtrace` (the selected one marked).
- `poller`: `poller`, the text of the view.
- `threads`: `threads`, each `{id, selected}` (and `recorded` for a
  recorded thread).
- `quit`: no more fields.

A `value` is `{"text": T}` for a scalar (`T` its text: an integer keeps
its 64 bits, a float has Xo's float text, `true` or `false`, a pointer
`0x...`), `{"type": NAME, "fields": [{"name", "value"}, ...]}` for a
structure, and `{"type": "[N]", "elements": [value, ...]}` for an array.
Fields are added to a version without changing `v`; removing or changing
one takes the next `v`, as an `XOnnnn` code keeps its meaning.

**[P1]** The generated Go code carries `//line file.xo:N` directives, so Delve,
Go stack traces, and pprof report Xo source locations.

### 11.6 Observability [P1, export later]

What exists (decision 0325): `std/metrics` (std.md 37) has counters,
gauges and histograms with label values in a registry that main makes and
passes on, their Prometheus text exposition (`Registry.text`, the
`GET /metrics` handler `Registry.handler`), and an HTTP middleware that
counts and times every request. `std/trace` (std.md 38) gives each request
an id and keeps a bounded ring of spans (a request's span and a program's
own), which a handler reads; it has no exporter.

Not implemented yet [later]: spans are a program's own (a `scope` or an
effect call is not a span by itself), log records do not carry the
current span or request id automatically, and there is no OpenTelemetry
(OTLP) export: `XO_OTEL_ENDPOINT` is not read. A `traceparent`-style
exporter is a program's own code over `Ring.spans`.

---

## 12. Targets and platform code [P1]

### 12.1 Targets

`xo build --targets=all` builds every supported target from any host:
`linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64 wasi/wasm32`.
With no `--backend`, each target builds with its own native backend
(arm64 for darwin/arm64, linux/arm64 and windows/arm64, amd64, or wasm
for wasi; windows/arm64 since decision 0569, owner 2026-11-09). Several targets write
`NAME-OS-ARCH` binaries (`.exe` for windows, `.wasm` for wasi) into `-o`'s
directory; `-o NAME` for a windows target with no extension writes
`NAME.exe`.

`--targets=linux/riscv64`, not part of `all`, builds for 64-bit RISC-V
Linux (RV64GC, the lp64d ABI) with the native riscv64 backend by default
(decision 0645, owner 2026-12-14; decision 0571 had it `--backend=llvm`
only), which links with Xo's ELF linker as linux/arm64 does;
`--backend=llvm` builds it too and cross links against a riscv64 glibc
sysroot (`XO_LINUXSYSROOT`). Fault
traces, `XO_PROF` and asynchronous preemption work as on linux/arm64
(decision 0571 stage 2).
`XO_RISCV64` picks the level, Go's GORISCV64 names (decision 0779):
`rva20u64`, the default, is RV64GC; with `--backend=llvm`, `rva22u64`
builds for the RVA22U64 profile (Zba, Zbb and the rest), and such a program checks the CPU
before anything else runs: when the kernel's riscv_hwprobe reports no
Zba or Zbb it prints `this program was built for XO_RISCV64=rva22u64;
this CPU lacks Zba or Zbb` and exits with status 2 (a kernel before
Linux 6.4 has no riscv_hwprobe, and the program runs). Any other value
is a usage error (exit status 2).

`--targets=freebsd/amd64` and `--targets=freebsd/arm64`, not part of
`all`, build static FreeBSD 14 executables with the native backends and
Xo's ELF linker, from any host (decision 0573). A `use c` binding's C is
compiled freestanding by clang against FreeBSD's headers (`XO_FREEBSDSYSROOT`)
and linked with no C library: it may call the part of the C library Xo's
runtime defines (malloc, calloc, realloc, free, the mem and str functions,
strtol, atoi and the like) and C the compiler adds beside the binding:
printf's family (printf, fprintf to stdout and stderr, snprintf, sprintf,
vsnprintf, puts, putchar, fputs; the d, i, u, x, X, o, c, s, p and f
conversions with their flags, width, precision and length modifiers) and
`<ctype.h>` for the C locale; and what std/sqlite's unix VFS calls
(pthread's mutexes, fstat, fsync, ftruncate, lseek and the like), so
std/sqlite works on FreeBSD (its `localtime` is UTC). Other C library
functions do not link (the link names each missing function), and a
binding's `link` libraries are an error. Programs run on FreeBSD 14 (decision 0573 stages 2 and
3; every LLVM golden that builds passes in FreeBSD 14.5 VMs on both
architectures): threads, the poller (kqueue), signals, time, the file
system, processes, networking, fault traces with frames, `XO_PROF` and
std/debug profiles, and asynchronous preemption (SIGURG through
thr_kill, as on Linux) work as on Linux. Runtime calls that exist only
on Linux (statx, sched_getaffinity, sysinfo) fail with ENOSYS there.

`--targets=wasip2/wasm`, not part of `all`, builds a WASI 0.2 component and
is named alone (decision 0447). A program that calls `http.serve_component`
is a `wasi:http` 0.2 component (the `wasi:http/proxy` world); any other
program is a `wasi:cli/command` component, whose `wasi:cli/run` export runs
main (stage 3, 2026-11-02): its arguments and environment are
`wasi:cli/environment`'s, its input `wasi:cli/stdin`'s (as standard input
is fd_read's on wasip1/wasm; a `wasi:http` component's is empty), its output
`wasi:cli/stdout` and `stderr`'s, its files `wasi:filesystem`'s (the
host's preopened directories named `.` and `/`, which a relative and an
absolute path resolve against, as on wasip1/wasm; `wasmtime run --dir
.::. --dir /::/`; file modes, locks and times before 1970 are refused as on
wasip1/wasm), and
an exit status other than 0 (a fault, `proc.exit(n)`) is `wasi:cli/exit`'s
err, which a host reports as status 1. `http.serve_component` on
wasip1/wasm is XO1514; on wasip2/wasm a program that reaches processes,
or a `wasi:http` component that reaches files or sockets, is XO1515 (XO1516, a program with no router, is no
longer reported: such a program is a command). Each component's imports
are `@0.2.0`. `http.Client` works through the host's
`wasi:http/outgoing-handler`, imported only by a program that reaches it (see
`spec/std.md`). A command's TCP network is `wasi:sockets`' (2026-11-03):
`Net.listen`, `Net.dial`, `Net.dial_timeout`, `Net.lookup_host`, `Net.only`,
`Listener` and `Conn` with their deadlines, addresses and `close_write`, with the native targets' NetErr
values and texts; no Unix domain sockets (`unix:` is `Io`) and no service
names for ports. A component that imports `wasi:sockets/tcp` needs its
host's network (`wasmtime run -S inherit-network=y`), one that imports
`wasi:sockets/ip-name-lookup` name lookup (`-S allow-ip-name-lookup=y`);
a component that imports neither needs neither. HTTP servers and clients
over the native sockets, TLS, UDP and DNS records are not yet available in
a command. A `handle_stream` route
reads the request body from the host's input-stream as it arrives, with its
trailers (`incoming-body.finish`); an `http.stream` response's body goes to
the host's output-stream as it is written, and its trailers through
`outgoing-body.finish`.

`--targets=wasip3/wasm`, not part of `all` and named alone, builds a
program that calls `http.serve_component` as a WASI 0.3 `wasi:http`
component (decision 0447 stage 5, steps 1 and 2, 2026-11-03): it
exports `wasi:http/handler@0.3.0`'s `handle`, an async function lifted
with a callback, and imports `wasi:http/types@0.3.0`, and
`wasi:http/client@0.3.0` when it makes outgoing requests; its output and
clocks are the `@0.2.0` interfaces a wasip2/wasm component imports. Main
runs inside `handle`. A `handle_stream` route reads the request body as
it arrives (`stream<u8>`), with its trailers (a future); a response's
body goes to the host as main writes it, then its trailers. `http.Client`
sends through `client.send`, lowered async, writing the request body
while the call runs. Several requests run at once in an instance
(step 3, 2026-11-04): each runs main in a task of its own, and a task
that waits for the host lets the others run; no state outlives main, so
the requests share nothing but the instance's memory.
On wasip3/wasm, a program that does not call `http.serve_component` is
XO1515.

Binaries are static and builds are reproducible: the same source in the
same directory, lockfile, and toolchain version produce byte identical
output (the binary records the absolute source directory, which crash
bundles and `xo replay` use, so a copy elsewhere differs in those bytes).
Each build writes an SBOM (`<bin>.sbom.json`). **[later]** No SBOM is
written yet.

### 12.2 Platform specific code

There are no build tags and no filename based platform selection.
`target` is a predeclared compile time constant with fields
`os: TargetOs` (`Linux Darwin Windows Wasi FreeBSD`) and `arch: TargetArch`
(`Amd64 Arm64 Wasm32 Riscv64`):

```
pub fn config_dir(env: Env) -> Str ! Error uses env {
  match target.os {
    Linux => env.get("XDG_CONFIG_HOME") ?? "${env.home()?}/.config"
    Darwin => "${env.home()?}/Library/Application Support"
    Windows => env.get("APPDATA").or_err("APPDATA not set")?
    Wasi => "/config"
    FreeBSD => env.get("XDG_CONFIG_HOME") ?? "${env.home()?}/.config"
  }
}
```

- `TargetOs` and `TargetArch` are closed enums, not open ones (2.3; owner,
  2026-11-15, decision 0649): a match on them lists every target, so a new
  target is a breaking change that shows every branch to port.
- A `match` on `target.os` or `target.arch` is resolved at compile time; only
  the chosen arm is code generated.
- So is an `if` whose condition tests them: `==` and `!=` against a variant,
  an `is` pattern of variants (`target.os is TargetOs.Linux | TargetOs.Darwin`),
  and `!`, `&&` and `||` of such tests where the target decides the result.
- **Every arm is type checked for every target on every `xo check` and
  `xo build`**, so a broken Windows branch fails on a macOS machine. A missing
  OS is a non exhaustive match error.
- Platform specific APIs live in `std/sys/<os>` and can only be referenced from
  inside the matching arm (error `XO1001` otherwise). **[later]** No
  `std/sys/<os>` module exists yet, so `XO1001` is reserved (10.6).
- The native backends build `target` as a constant of the build's target,
  so only the chosen arm is code generated (decision 0107).
