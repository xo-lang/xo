# Xo language specification: changes by draft

What each draft of `spec/core.md` changed, newest first (decision 0830:
core.md states the current language only). A release opens the next
draft's section here (decision 0089; scripts/specdraft).

## Changes in 0.71

None yet.

## Changes in 0.70

None yet.

## Changes in 0.69

None yet.

## Changes in 0.68

- 4.5: typed, target-scoped `extern "<os>" "<lib>" { ... }` foreign symbol
  blocks (`! CErr` required, implicit `uses ffi`, `xo.mod` `vouch ... extern`
  support, `CErr` and opaque `Handle` in prelude, `ENOSYS` on non-matching
  OS targets, and `xo bind --emit` / `--check` for header-verified code
  generation).

## Changes in 0.67

- 3.5: a `defer`'s cancellation shield blocks only cancellation from outside
  the `defer`; scopes and timeouts opened inside deferred code now cancel
  normally instead of running to completion or deadlocking when a child
  faults. The 5-second limit (`XO-F005`) is unchanged.

## Changes in 0.66

- 2.7: a constrained type parameter that nothing determines at a
  constructor (`let c = Ei.L(x: a)` for `enum Ei[X: Cell, Y: Cell]`) is
  `XO0402` at the constructor. Before, it was accepted unless a method of
  the constraint was called on it, which was a misplaced `XO1201`.

## Changes in 0.65

- 4.1: a program's `use std/...` resolves only std's public modules, the
  ones `xo doc std` lists; a use of another file of std (`std/native/http`,
  `std/native/llrt/raw`, a nested file without its parent module) is the
  new error `XO0612`, which names the public module.
- 2.6: `XO0209` covers a call that is the last expression of a block whose
  value is discarded (an `if`, `else` or loop body, a bare block) and a
  discarded `match` arm; before, only a call followed by another statement
  was reported. A deferred block's last expression stays unreported.

## Changes in 0.64

None yet.

## Changes in 0.63

None yet.

## Changes in 0.62

- 12.2: `--targets=linux/riscv64` with no `--backend` builds with the native riscv64 backend (decision 0645); it was an error naming `--backend=llvm`, which still builds the target.

## Changes in 0.61

- 10.6: `xo vet` notes `XO0931` on a loop that is a `while let` written out: `while true`, `while { }` or `for _ in RANGE` whose body is only a match of an arm that breaks and a `Some` or `Ok` arm (task #2115).
- 10.6: `xo vet --cost` notes `XO0930` on a `Mutex.with` closure that copies the Bytes, List or Map in its value on every call, because it can return `Err` or be canceled at a wait (5.4) and so keeps the value it was given (task #2102).
- 10.1, 10.6: `xo cover --func=PROFILE` and `--html=PROFILE` show a coverage profile as a function table or one offline page (decision 0808); `XO1533` when the profile names a file that is not there.
- 10.6: `xo vet` warns `XO0929` on `Db.exec`, `Db.query` or `Db.query_row` of std/sql given SQL whose first statement starts a transaction (`BEGIN`, `START TRANSACTION`, `SET autocommit = 0`), which the pool closes at release (task #1848).

## Changes in 0.60

- 2.1: `Float16` and `BFloat16` gain exact single-rounding arithmetic (`+`, `-`, `*`, `/`, `%`, compound assignment, unary `-`) and typed float literals (decision 0795, amending 0755).
- 4.6: ADR 0770 GPU kernel signature checking extends to GLSL (`.comp`) and compiled SPIR-V (`.spv`) compute shaders, alongside Metal `.metal`.
- 6.6, 10.6: caller location at compile time: `uses caller` marks a function that receives its call site, `CallSite.caller()` reads it, and marked wrappers pass the outer site on (`XO1406`, `XO1407`; decision 0800).
- 4.6, 10.6: `@shape` static and symbolic shape checking for `std/ndarray` (`XO1530` to `XO1532`, decision 0794).

## Changes in 0.59

- 10.6: the 0.58 image bridges are removed (decision 0775, task #1234): `png.image` (write `image.blank`), `jpeg.Subsample` (write `image.Subsample`), `image.from_png`, `Image.to_png`, `image.from_jpeg` and `Image.to_jpeg` (drop the call: png and jpeg decode to and encode `image.Image`). Each name keeps a `// xo:removed 0.59` tombstone, so a use fails with `XO0601` and a note naming what to write.

## Changes in 0.58

- 10.6: `xo vet` warns `XO0927` on a `while` loop whose condition reads locals that its body never changes, with no way out of the body, and `XO0928` on a function that calls itself on every path (task #1189).

## Changes in 0.57

- 10.7: deprecation markers (decision 0775, task #1106): `// xo:deprecated SINCE [use NAME | use = NAME | use inline] [: MESSAGE]` above a public declaration, field or variant, `// xo:deprecated module`, and `// xo:removed` tombstones; each use from another module is the checker warning `XO0925` (JSON fields `deprecated_since` and `use`; `xo fix` rewrites `use =` and `use inline` marks), a malformed marker `XO0926` (10.6).
- 4.5: `use c` struct accessors (decision 0748 part 2, task #736): each struct a header defines gets `TAG_size()` and, for each number, Bool or char array field it reaches through nested structs, unions and fixed arrays, a getter and a setter over a `Bytes` buffer, for structures C fills in a buffer (sysctl's `kinfo_proc`, Win32's variable sized infos).
- 4.5: `nullable "F"... N...` clauses on a `use c` line (xw decision #575 on ADR 0748) make pointers to flat structs at those positions `S?` (lone `in` number pointers `N?`, const wide strings `Str?`), None passing NULL; a name or position the clause cannot apply to is `XO1112` (10.6).
- 4.5: `in "F"... N...` clauses on a `use c` line (decision 0748 part 7, xw decision #570) name the 1-based positions of pointer parameters that C only reads; such a pointer binds as if it were const. A name or position the clause cannot apply to is `XO1110` (10.6).
- 8, 11.5: `--opt=O0` on the native backends (ADR 0777): each named variable's last binding stays live to its function's returns, so a debugger shows it after its last use; `xo debug DIR` (or FILE.xo) builds the program with it. Elsewhere a variable past its last use reads `<optimized out: last used at LINE>`.

## Changes in 0.56

- `Float16` and `BFloat16` (decision 0755, 38da433e29): 16 bit float storage types, section 2.1. No arithmetic; explicit conversions to and from `Float32` and `Float`.
- `View[T]`, `NumBuf[T]` and the `Packed` bound (decision 0754, 38da433e29): typed windows and buffers of numbers, section 2.1 and spec/std.md 2.2a. A `(const T *, n)` pair in `use c` binds as a `View[T]` (section 4.5).
- Every target is little endian, and a `View` reads elements in that order (decision 0754, 38da433e29).
- Packed `Float32` memory (`List`, `View`, `NumBuf`) keeps every value exactly except a signaling NaN, which comes back quiet with its sign and payload (decision 0767, 4734c579a2, 9d1a6216c0), section 2.1.
- `XO0306` is an error (decision 0649, ba21851634; a warning from 0.52 to 0.55): outside its package a `match` on an open enum needs a `_` or binding arm, section 2.3.
- 2.4: an interface with a generic method (a method with type parameters of its own) is a generic bound only; converting a value to it, or calling the method through such a value, is `XO0442` (decision 0768, 2a0a589dec).
- 2.9: `derive Proto` takes `name=NAME`, and `xo proto gen` renames a field named with an Xo keyword (f3c55c4be5); a map field keeps its key's and value's encodings (`keyzigzag`, `keyfixed`) and a proto3 singular message field is `T?` (ba21851634); an enum field keeps its varint's low 32 bits (a34854353c).
- 4.4 and 4.6: `use go "PATH"` is removed (decision 0746 stage 2): a file with one fails with `XO1108` (1ab43ec480), and `xo bind` binds only C (0409e45836).
- 4.5: `MutBytes` (decision 0771 stage 1, 8b1f4cc1c7): a C function returning a struct of a non-const byte pointer and an integer binds as a move only, writable window that Xo does not read.
- 4.6: GPU kernel calls are checked (decisions 0766 and 0770): the doc comment markers `@kernel_source`, `@kernel_new`, `@kernel_call`, `@kernel_unchecked` and `@kernel_buf` let the checker match each call's buffers and parameter words against the embedded kernel source (35e7cfb0f5, 356781a654, 0bafb23bb0, a49431f493, 10dcea7985, 19bd48addf, 5de6f518d9, 31576b7da4, 50a1e02b9e), with `XO1522` to `XO1529` in 10.6.
- 5.5, 7.4, 8 and 10.1: the Go backend is removed (decision 0746 stage 4, 192ebf01a2): `--backend=go` is a usage error, and `xo build --hybrid` is gone (decision 0746 stage 1, 62a33dafda).
- 9.2 and 10.1: property tests replay their corpus in `testdata/fuzz/NAME/` (decision 0764 stage B, 3152106a2c), `xo test --fuzz[=PATTERN]` fuzzes them (stage C, 562d3d351c) and `--ref` checks them against a Go reference program (decision 0764 items 7 and 8, e9cdb72e9f); std modules' fuzz harnesses are property tests (stage D, 1e5cfa4985).
- 10.1 and 10.6: `xo vet` warns `XO0923` on Int arithmetic over decoded input that can overflow (decision 0761, 8b9918d4fc); a no-libc link that would miss a symbol fails before the compile with `XO1521` (aad582f412).
- 10.6: `png.Image`, `png.Model`, `jpeg.Image` and `jpeg.Model` are removed: std/png and std/jpeg decode to and encode std/image's `Image` (decision 0578 step 6, task #1101). The bridges (`png.image`, `jpeg.Subsample`, `image.from_png`, `to_png`, `from_jpeg`, `to_jpeg`) carry `// xo:deprecated 0.58` markers that report `XO0925` (decision 0775); `XO0924`, the vet check first written for the types, is retired unreleased.
- 11.2: native programs on Linux and macOS write a crash bundle on a fault or an uncaught error (38e69ee63c), carrying a recorded run's effect trace so `xo replay` reproduces the crash (2a827c1021); `XO_CRASH_DIR=off` turns bundles off (8fed901cac) and a bundle's trace is capped at 1 MiB (4debded9e3).
- 11.3: record and replay is native (decision 0350 stages 4 and 5, fec8f48e64 through 9526c2a7eb): files, the network, commands, timers, TLS and the scheduler's picks; `xo run --record` records natively by default on linux and darwin (49ff4003b4). `xo build --ring` with `XO_RING=N` keeps effect rings on the native backends (ac4c7f70a5).
- 11.4: a native deadlock fault (`XO-F001`) names its location and the wait cycle or the blocked tasks (9f51f06364).

## Changes in 0.55

None yet.

## Changes in 0.54

None yet.

## Changes in 0.53

- 2.9: `derive Cbor(tag: N, tag_rule: optional | required | ignored)` (decision 0665): a struct or enum written as
  CBOR tag N around its value wherever it appears and checked on decode as fxamacker's registered tags are; a derive
  argument may be an unsigned integer literal.

## Changes in 0.52

- 2.3, 3.5 and 15: `pub open enum E` (decision 0649): outside the declaring package (std as a whole, else an xo.mod root) a `match` on `E` needs an arm for the variants its owner may add, a `_` or binding arm, warning `XO0306` in 0.52 and an error from the release after; `open` on an enum that is not `pub` is `XO0307`. A new variant of an open enum is not a breaking change (13, decision 0567).
- 5.5 and 10.1: `--check=free,guard,leak|all` on `xo run`, `xo test` and `xo build` turns on the native runtime's memory checks (decision 0638); the variables under it (XO_FREE_CHECK, XO_HEAP_GUARD, XO_LEAKCHECK) are documented, and `XO_LEAKCHECK=fail` ends a program that leaves blocks live with status 1.
- 7.4: the native worker pool follows a Linux cgroup CPU quota (`cpu.max`; v1's CFS quota) as Go 1.25's GOMAXPROCS does, max(2, ceil(quota / period)) workers when that is fewer than the CPUs; `XO_THREADS` is documented and still wins (decision 0638); the count includes the thread that runs `main` and helps while it waits, as Go's Ps, so N is at most N threads running tasks (decision 0640).

- 2.9: `derive Asn1` (decision 0661): a struct's DER encoding with Go's encoding/asn1 rules through `asn1.marshal[T]`, `asn1.unmarshal[T]` and `asn1.unmarshal_prefix[T]`; a field's `asn1 "..."` string is Go's tag text (an unknown option is `XO0422`).

## Changes in 0.51

None yet.

## Changes in 0.50

None yet.

## Changes in 0.49

None yet.

## Changes in 0.48

None yet.

## Changes in 0.47

None yet.

## Changes in 0.46

- An interface value's covariant effect argument widens: `Cred[fs.read]` is
  usable as `Cred[(fs.read, proc)]` (section 6.2, decision 0582).
- An `Os` literal may leave out `fs`, `net`, `env`, `proc` and `stdio`:
  each omitted field is its no-access value; `clock`, `rand` and `tasks`
  stay required (section 6.3, decision 0585).

## Changes in 0.45

- linux/riscv64 (12.1, 12.2; decision 0571 stage 1): `TargetArch` gains
  `Riscv64`, so an exhaustive `match target.arch` needs its arm; the
  target builds with `--backend=llvm` only and is not in `all`.
- freebsd/amd64 and freebsd/arm64 (12.1, 12.2; decision 0573 stage 1):
  `TargetOs` gains `FreeBSD`, so an exhaustive `match target.os` needs its
  arm; the targets cross build and are not in `all`.
- Checksum log server (4.3; decision 0124's addendum): `xo mod sumdb
  keygen` and `xo mod sumdb serve` make a log's key and run a log, its
  records kept in a data directory. `xo mod proxy fill` fills an
  S3-compatible bucket with the proxy protocol's files (decision 0568).

## Changes in 0.44

- `derive Json(match: fold)` (decision 0550, 2.2): a type's decoder matches
  keys as Go's encoding/json does (an exact key, else the first declared
  field whose key folds equal; the last selecting member wins; errors in
  Go's document order). `match` is accepted as a derive argument name.

## Changes in 0.43

- **Destructuring assignment** (5.2, decision 0536): `(a, b) = (b, a)`
  and `(q, r) = divmod(x, y)` assign a tuple's elements to existing
  places, the value first, then each place left to right; `XO0539` for a
  place named twice.
- **Struct targets** (5.2, decision 0538): `P{x, y} = p`,
  `P{x: st.lo, y: xs[i], ..} = p` and `(P{x, y}, n) = (p, 3)` store a
  struct's fields into existing places by the rules of `let`'s struct
  pattern. List targets follow `let`'s list patterns (owner,
  2026-11-06): `[a, b] = xs` is `XO0303`, and `[..] = xs` only
  evaluates `xs`.

## Changes in 0.42

None yet.

## Changes in 0.41

- 5.5 describes native memory management (reference counting, decision 0046, and the one way a cycle forms) instead of only the Go backend's tracing collector; no behavior change.

## Changes in 0.40

- `xo debug PROG` runs a native program under xo's debugger on macOS
  arm64 (10.1, 11.5; decision 0253 stages 2 and 3), with `run`,
  `continue`, `step`, `next` and `finish` and their `stop` fields in the
  protocol, `tasks` and `task N [bt]` from the runtime's records and
  `xo debug -p PID PROG` to attach (stage 4), and `xo debug --dap` for
  editors (decision 0504); darwin
  builds with debug
  information carry `get-task-allow`, and `xo build --entitlement=KEY`
  adds an entitlement.

## Changes in 0.10 to 0.39

The header stayed at draft 0.10 through toolchain v0.39.0 (2026-10-10 to
2026-11-05) instead of moving with each minor release as decision 0089
says; the changes of those releases are listed together here, and
`CHANGELOG.md` has them per release.


- **User capabilities on every backend** (decision 0307): a program's own
  type converted to `Fs`, `Proc`, `Env`, `Net`, `Stdio`, `Clock`, or
  `Rand`, and an `Os` built with a literal, work on the native backends as
  on the Go backend (they were XO1201); `Rand.shuffle` is derived from
  the value's `int`.
- **Raw multi-line strings** (1.6, decision 0320): `r"""..."""` (and
  `r#"""..."""#` to hold `"""`) is a multi-line string with no escapes
  and no interpolation, its common leading indentation removed as for
  `"""`.
- **Embedded files** (3.1, decision 0304): `const X: Str = embed("path")`,
  also `Bytes` and `embed.Dir`, puts files into the program at build time
  on every backend; `XO1506` to `XO1509`.
- **Moves end with their path** (5.3, decision 0300): a move of a
  `Buf`, `StrBuilder`, or `BytesBuilder` on a path that ends (`return`,
  `break`, `continue`, the error side of `?`, a `Never` call) no longer
  reaches the code after it, so `return Some(out.freeze())` inside a loop
  or an `if` is accepted; `XO0510` keeps its meaning.
- **Debug interpolation** (1.6, decision 0296): `${x:?}` writes the Debug
  text of `x`, as `x.debug()` does, so a `Result`, `List`, or `Option`
  needs no `.debug()`. `xo vet` notes `${x.debug()}` with the fix
  (`XO0535`).
- **Format specs** (1.6, decision 0617 A): `${x:>8.2f}`, `${n:06}`,
  `${n:x}`, `${s:*^10}`, Python's and Rust's spec mini language with Go's
  `fmt` output; a spec the type does not take is `XO0180`.
- **Discarded pure results** (2.6, decision 0258): an expression statement
  that drops the value of a call that only computes it (`xs.reverse()`,
  `s.trim()`, a function with no effects) is error `XO0209`, fixed by
  `xs = xs.reverse()` or `let _ = f()`.
- **`xo build --stamp NAME=VALUE`** (10.1, decision 0165): sets a `const
  NAME: Str` of the main module for one build (versions, commits);
  `XO1501` when there is no such constant. `std/cli` writes shell
  completion scripts (std.md 14.5).
- **Formats** (std.md 16 to 19, decision 0164): `std/csv` and
  `std/toml` (every backend), `std/regexp` and `std/archive` (gzip, tar,
  zip; Go backend, native builds report XO1201, planned).
- **Files** (std.md 3.1, 3.5, decision 0163): streaming `File` handles,
  `append`, `copy`, permission bits, symbolic links, `glob`, advisory
  locks, and `Env.config_dir`/`cache_dir`. Go backend; native builds
  report XO1201 (planned).
- **Terminals** (std.md 3.6, 15, decision 0162): `Stdio` tells whether
  each stream is a terminal and its width, reads secrets without echo,
  and reads binary input; `std/term` colors output following NO_COLOR
  and FORCE_COLOR. Every backend.
- **Commands and children** (std.md 3.8, decision 0161): `Proc.cmd`
  builds a `Cmd` (directory, environment from an `Env`, input, the
  terminal, merged streams) run by `output`, `run`, or `spawn` (a
  `Child` with streaming reads and writes); `Proc.pipeline` pipes
  commands. Go backend; native builds report XO1201 (planned).
- **`std/cli`** (14, std.md 14, decision 0160): command line parsing
  for tools: flags of five types and repeated ones, positional and rest
  arguments, subcommands, `--`, variables as fallbacks, generated help,
  and usage errors with exit status 2 (`parse_or_exit`). Every backend.
- **Logging is the effect `log`** (6.1, std.md 6, decision 0156): the
  `std/log` functions perform `log`; a `pub` function that logs declares
  `uses log`. `xo fix` adds it to existing code (XO0701 with a fix).
- **`xo audit`** (10.1, decision 0156): per dependency effects, lock
  state, ceiling, escape hatches and vouches; attenuations and the
  capabilities passed into dependencies.
- **Capability attenuation** (6.3, std.md 3.2, 3.5, 3.7, decision 0156):
  `os.net.only(hosts)`, `os.env.only(names)`, and `os.proc.only(cmds)`
  return narrowed capabilities; `NetErr` and `ProcErr` gain `Denied`.
  Native builds have `only` too (decisions 0172 and 0175).
- **Effect lock** (4.3, decision 0156): xo.lock records each
  dependency's effects (`<path> effects <labels|none>`); an update that
  widens them fails every load with `XO1317` until `xo mod
  accept-effects` (or `xo get --accept-effects`) records them.
- **Vouches** (4.2, decision 0156): a required module's `use c` lines
  count only with a `vouch` line in the
  consuming module's xo.mod for that exact version, else `XO1316`; an
  unvouched `use c` binding performs `ffi` whatever its own `uses` says.
- **`edition preview`** (4.2, 13, decision 0155): until 1.0 the only
  edition is `preview`, which `xo init` writes. `edition 2026` stays an
  alias of it during the 0.x releases; `xo check` gives the fixable note
  `XO1315` on it and `xo fix` rewrites it. The compatibility promise of 13
  starts with the first frozen edition, named at 1.0.
- **Receiver order** (5.2, decision 0326): a by value receiver that is a
  variable or a field path is read after the call's arguments, as a `var`
  receiver is (0142); `t.size(t.add(v))` sees the item `add` pushed.
- **Assignment order** (5.2, decision 0140): an assignment computes its
  value before it reads the binding it stores into, so changes the value
  makes to that binding are kept (the native backends dropped them).
- **`for b in bytes`** (3.5, decision 0138): `Bytes` is iterable and
  yields each byte as a `UInt8`.
- **`while let`** (3.5, decision 0137): `while let Some(v) = expr { }`
  loops while a refutable pattern matches, and `while let v = opt` is
  the Option shorthand, as for `if let`.
- **Real-time functions** (6.5, decision 0133): `uses realtime` on a
  function declaration forbids allocation (`XO1401`), loops without a
  bound (`XO1402`), calls of functions that are not real-time, function
  values, and interface methods (`XO1403`), recursion (`XO1404`), and
  blocking (`XO1405`). Native builds defer the frees of a real-time
  section to its end and fault with `XO-F007` when it allocated.
- **Loop bounds** (3.5): `for x in xs bound N { }` and
  `while cond bound N { }`, a contract on any loop: a constant range
  longer than N is `XO1402`; otherwise starting iteration N + 1 faults
  with `XO-F006`. `bound` is a contextual word.
- **Builds skip inline test blocks** (9.2, decision 0389): `xo build`
  and `xo run` neither declare nor check a `test` block, as they read no
  `_test.xo` file (decision 0348); an error in one fails `xo check` and
  `xo test`, not a build.
- **A fault inside `Mutex.with` poisons the mutex** (5.4, decision 0482):
  the closure's writes are no longer undone; later `with` and `with_read`
  fault with `XO-F010` until `m.reset(v)`. An `Err` and a cancellation
  still leave the value unchanged. A closure that changes a collection no
  longer copies it to keep the old value for a fault.

## Changes in 0.9

Meaning changes: std/http over TLS speaks HTTP/2 when both sides offer
it, on every backend (below), and
one variable passed to two `var` parameters of a call is an error
(`XO0503`, 5.2, decision 0111; the Go backend shared it, the native
backends reported XO1201). A value that holds a handle (`Mutex`,
`Chan`, `Task`, `Conn`, ...) or a function value is not comparable: `==`,
`Map` keys, `Set` elements, and `derive Eq`/`Hash` on it are `XO0404`
on every backend (2.9, decision 0112; the Go backend compared the
handles, the native backends reported XO1201). Native support grew
(`--no-gc`, 10.1):

- Interface types as values (2.4) build natively (decision 0100).
- Newtypes (2.8, decision 0097: construction, `e.0`, `Email(p)`, Debug
  text, equality, Map keys) and list patterns (3.5) build natively.
- Float32, `Secret[T]`, `Buf[T]`, order of `derive Ord` types, and the
  std value methods listed in decision 0101 build natively.
- `std/path`, `task.semaphore`, `task.once`, and `task.map_concurrent`
  build natively (std.md 7, 9).
- Every Fs method and attenuation, `Stdio.write`, and standard input
  reads (7.2, 7.5: canceled by a cancellation or a stop request) build
  natively (decision 0102).
- Error frames (11.1) are recorded natively and printed in main's error
  report (decision 0104).
- `std/time` builds natively (std.md 13, decision 0094), with the same
  per use zone data and output as the Go backend; so do
  `Duration.from_secs`, `scale`, `ceil_seconds`, and
  `Time.parse_rfc3339` (2.6).
- std/http serves and calls HTTPS on every backend (std.md 4.6, decisions
  0105 and 0106): `http.tls_cert`, `Server.with_tls`, `Client.with_roots`,
  and `TlsErr` are new; the native backends speak TLS with Mbed TLS, so an
  `https` URL is no longer `XO1201` there. Over TLS, servers and clients
  speak HTTP/2 when ALPN agrees on `h2` (decision 0121; the Go backend's
  server spoke HTTP/1.1 only before, its client already used HTTP/2);
  plain `http` stays HTTP/1.1.
- `use c "<header>" [link "<lib>"]... [fails ...]... [in ...]... [as name] [uses ...]` calls C from
  native builds (4.5, decisions 0093 and 0116): bindings generated from
  the header (`xo bind --c`), scalars, Str, Bytes, flat structs, and
  opaque handles at the boundary, the effect `ffi` (6.1) unless the line
  narrows it, `XO1104` and `XO1105` for headers and names that do not
  bind, `fails` clauses that make named functions return `T ! CErr`
  (`XO1109` for a name they cannot apply to), `in` clauses that mark
  pointer parameters C only reads (`XO1110`), struct accessors over
  `Bytes`, and `XO1201` on the Go backend.

## Changes in 0.8

From the spec audit of 2026-10-09 (`bench/results/spec-audit-2026-10-09.md`):
no meaning changes, the spec now says what is not implemented yet.
Method syntax stays receivers (decision 0090), `Map` keeps insertion
order (0091), error frames are lazy and always on (0092), and foreign
calls will be recorded at the boundary (0093); `std/time` is accepted as
specified in std.md 13 (decision 0094).

- `xo build --ci` exists: it fails before building on an unformatted file
  or a `dbg` left in code (10.1, 10.5, 11.4).
- 10.6 lists every diagnostic and fault code with its severity, kept equal
  to the toolchain's registry by a test. `XO1001` is reserved.
- `--json` is accepted by the commands that report results, not by every
  command; `xo test` takes `--cases=N`, and `--fuzz` fuzzes property
  tests only (decision 0764, 10.1).
- **[later]** markers for what is specified but not built: `xo why`,
  `xo debug`, the task line of error
  traces, automatic spans and OpenTelemetry export (std/trace's spans and
  std/metrics exist, 11.6), SBOMs, `std/sys`, `OpenApi` and `Proto`
  derives.
- Modules (4.2, 4.3; decision 0086 steps 1 and 2): `require <path>
  <version>` of Xo modules with minimal version selection, git fetch into
  a read only module cache, `xo.lock` hashes verified by every command,
  `xo get`, `xo mod tidy`, `xo vendor`, `--offline`, and `xo.work`
  workspaces (`--workspace=off`). New codes `XO1301` to `XO1308` (10.6).
  An import from a module that is not required is `XO1306`.
- From the Codex r2 rerun (`bench/results/codex-xo-r2-2026-10-09.md`): a
  closure whose body never completes has result type `Never` when nothing
  else determines it (3.3); `x.display()` is callable on every `Display`
  type, derived and std errors included (std.md 1); several `match` arms
  on one line keep parsing, with a fix that splits them (`XO0175`).
- Effect ceilings and checked semver (4.2; decision 0086 steps 3 and 4):
  `require <path> <version> uses none` (or `uses net, fs.read`) in xo.mod
  and `use <dir> uses ...` in xo.work bound what a dependency's functions
  may declare; a call above the ceiling is `XO1309` at the call site.
  `xo get` prints the API and effect changes of every version change
  (`-u` upgrades every requirement). `xo publish [--check]` compares the
  exports and effects with the previous tag and rejects a breaking minor
  or patch release (`XO1310`, `XO1311`); it never tags or pushes.
  `xo init` writes xo.mod and gitignores xo.work. Module paths ending in
  `/vN` (N >= 2) are major version N of the same repository; the suffix
  is skipped for the local name (4.1).
- `std/time` (std.md 13, decision 0094) is implemented on the Go backend:
  zones with per use embedded data (`--tzdata=system` reads the host
  database), civil dates and times with explicit daylight saving gaps and
  overlaps, and layouts with named fields. A constant layout is checked at
  compile time: `XO0420` for an unknown field (10.6), `XO0177` for date
  patterns of other languages. Native backends report it as `XO1201`
  (planned).
- Import direction rules (4.2, 10.3; decision 0095): `deny <pkg> ->
  <pkg>, ...` lines in xo.mod, with `/...` patterns; a forbidden `use` is
  the new error `XO1312` at that line, a rule naming no package is
  `XO1301`. `xo query imports` and `xo query deps` list the `use` lines.
- `std/time` errors display as sentences (std.md 13.5): `ZoneErr` and
  `CivilErr` no longer derive `Display`.
- Newtypes (2.8; decision 0097): `e.0` reads (and on a `var` assigns) the
  underlying value, and the pattern `Email(p)` matches it, irrefutably
  when `p` is (`let Email(s) = e`). Go backend; native builds report
  `XO1201` as for every newtype (native support added in 0.9).
- `xo check --fix` (10.1, 10.2; decision 0096) applies every unambiguous
  machine fix, reformats the changed files, and reports what remains with
  the list of applied fixes; plain `xo check` stays read only. The MCP
  `check` tool takes `fix`.
- From the second pass of the spec audit: `x.debug()` is callable on
  every value, as std.md 1 says every type implements `Debug` (it was
  `XO0601` on concrete types); reproducible builds are stated for the same
  source directory (12.1), which a test now checks.
- Modules in repository subdirectories (4.2; decision 0086): the module
  `github.com/acme/tools/cli` in `cli/` with tags `cli/vX.Y.Z`; fetch,
  version selection, xo.lock, vendoring, `xo get`, and `xo publish`
  handle the prefix. Nested modules are left out of the module around
  them. `XO1311` now also reports a subdirectory module whose path does
  not end with its directory.
- Go calls are recorded (11.3; decision 0093 stage 1), replacing "Go calls
  are not recorded": calls with boundary values only are answered from
  the trace by `xo replay`; calls with a handle or a callback run again
  and are reported (``re executed foreign call `<name>` ``); pure
  functions are `replay rerun` (std's pure packages, and xo.mod lines
  `replay rerun go <path> [names]`, 4.4). Old traces still replay.
- Release builds (8, decision 0099): `xo build --release` compiles out
  `requires(debug)` and `ensures(debug)` on every backend and fails while
  a workspace overrides a required module (`XO1308`, formerly reported
  only by `--ci`). `--ci` does not imply `--release`; `xo run`, `xo test`,
  and plain `xo build` are debug builds.
- Error frames are lazy (11.1, decision 0092, Go backend): a frame keeps
  copies of the parameter values and formats them, at most 64 bytes'
  worth, only when the trace is printed; output is unchanged. About 10
  times cheaper per propagated error with short parameters, 29 times
  with 90 byte ones, and independent of parameter size. Frames are on in
  release builds; `--release --error-args=false` drops the parameter
  values (`(...)`).
- Module proxies, checksum log, definition hashes (4.2, 4.3, 10.3;
  decisions 0124 to 0126, completing 0086): `XO_PROXY` and `XO_NOPROXY`
  with a read only proxy protocol and `xo mod proxy serve`; `XO_SUMDB`
  and `XO_NOSUMDB` check every first fetch against a signed Merkle log
  (new `XO1313`, `XO1314`; `XO1302` now also covers proxies); `xo query
  hash` and the definitions list of `xo publish`.

## Changes in 0.7

Decisions 0041 (Go packages) and 0042 (two phase shutdown).

- Request scoped arenas are on by default for HTTP handlers (5.5; decision
  0066): an implementation detail with no observable effect, off with
  `--no-arenas`.

- Go packages with `use go` (4.4; removed in 0.56).
- Two phase shutdown (7.5).
- `Mutex.with_read`, shared read only access (5.4, std.md 2.7; decision
  0063). A closure parameter declared `var` where the expected function
  type takes it by value is error `XO0401` (it changed a copy only).
- `BytesBuilder`, the move only builder of `Bytes` (5.3, std.md 2.7;
  decision 0078).
- Warning `XO0305` is not reported for a `_` arm that hides at least 8
  variants and more than half of the enum (3.5; decision 0080).
- A rune literal where an integer type is expected is its code point
  (1.6); `Int(r)`, `Rune(n)`, and `Rune.try(n)` convert between `Rune` and
  the integer types (2.1; decision 0079).
- `xo build --hybrid` compiled hot leaf loops to native assembly inside Go
  backend builds (10.1; decision 0084); deprecated since 2026-10-22
  (owner), and removed (decision 0746 stage 1): the flag is a usage error.
- The native backends check `ensures` and struct invariants and unwind
  faults (deferred code, scopes, Mutexes, `task.isolate`, a 500 from an
  HTTP handler) as the Go backend does (3.5, 8, 9.1; decision 0085).
- Habit diagnostics: error `XO0177` (syntax from another language), and
  habit notes and fixes on existing codes, for Go, Rust, TypeScript,
  Python, Swift, and Kotlin forms (10.2; decision 0087). No program that
  was accepted is rejected.
- `clock.sleep_or_cancel(d)` returns cancellation as `ClockErr.Canceled`
  instead of unwinding; reading standard input is a cancellation point,
  and a stop request ends it too (7.2, 7.5; decision 0088).

## Changes in 0.6

Driven by the independent replant of planted safety bugs
(`bench/results/planted-xo-2026-10-07.md`). Decision 0038.

- Reading a `Map` by index, or changing an element in place through it, is
  error `XO0410`; use `get`, `get_or_fault`, or `update`. `m[k] = v` stays (3.6).
- Warning `XO0305`: a `_` arm hides variants of an enum declared in the same
  module (3.5).
- Warning `XO0804`: a value read in one `Mutex.with` is used, or acted on, in a
  later `with` on the same mutex (5.4).
- Regression tests for shrunk contract fuzz failures go in the module's
  `regressions_test.xo`, not `testdata/regressions/` (9.2).
- Go packages with `use go` (4.4), with the `go` effect (removed in 0.56).
- `for x in ch` over channels (3.5, 7.3); `task.Once` and
  `task.map_concurrent_until` in std.
- Two phase shutdown: the first signal requests a stop (`task.stop_requested`,
  `task.stopping`), cancellation follows after a grace period (7.5).
- Std: `Map.get_or_fault`, hex and base64 on `Bytes`, `Time.from_unix_millis`,
  `Atomic.max`, `Range.to_list`, `Patch.apply_to`/`apply_opt`, and `std/path`.

## Changes in 0.5

Driven by the stage 2 benchmark (`bench/results/stage2-xo-check-2026-10-07.md`).
Decision 0037.

- XO0520: a mutated copy of a collection element must be stored again; reading
  it afterwards no longer counts (5.2).
- `is` may be combined with `&&` and `||` (3.5, 15).
- Each arm of a tail `if` or `match` is in return position (2.6).
- `testing` is usable in helper signatures in `_test.xo` files (9.2).

## Changes in 0.4

Driven by the P1 parser and checker, the planted bug benchmark, and the harder
tasks (`bench/results/planted-and-harder-2026-10-07.md`,
`bench/results/check-corpus-v0.3.md`). Decisions 0028 to 0035.

- Task groups that can be stored in structs, `os.tasks` for program lifetime
  work, `try_send`/`try_recv`, `task.map_concurrent` (7.1, std).
- Discarding a `Result` with `let _ =` is an error; use
  `.ignore_err("reason")` (2.6).
- Effect arguments of generic types may be omitted (6.2).
- `x is Pattern` tests a pattern (3.5). All compound assignments, tuple
  fields `t.0`, local `const`, qualified types in `from`, doc comments on
  fields and variants.
- XO0520 also covers `.or_err(...)?` copies and values mutated after being
  stored in a collection (5.2).
- `Mutex.with` keep and fail pattern documented (5.4).
- Grammar readings from the parser and typing readings from the checker are
  written into the relevant sections (1.3, 1.6, 2.1, 2.6, 2.10, 3.3, 7.1, 15).
- Streaming HTTP bodies, `Fs.write_only`, fuller `Set`, `testing.run_main`
  (std).

## Changes in 0.3

Driven by the second paper test (`bench/results/paper-2026-10-07-v0.2.md`).
Decisions 0021 to 0027.

- String interpolation is `${expr}`; `{` and `}` are literal in plain strings.
  Raw strings `r#"..."#` may contain quotes (1.6).
- `defer` blocks are shielded from cancellation (3.5, 7.2).
- XO0520 applies only to values copied out of a collection (5.2).
- `?` works on `Option` in functions returning an optional (2.6).
- A line starting with `.` continues the previous line (1.3).
- Implicit conversions are listed in one place: there are three (2.10).
- Block and loop typing, generic literal inference, qualified variant
  patterns, module local names, pure means no capability effects, `uses (...)`
  allowed on declarations, process signals (various sections).

## Changes in 0.2

Driven by the paper test in `bench/results/paper-2026-10-07.md`. Decisions
0011 to 0020 in `knowledgebase/decisions/`.

- Explicit failure with `return Err(e)` and tail `Err(e)` (2.6). New `Never`
  type (2.1).
- `Ok Err Some None` replace `ok err some none`. `result` and `old` are
  contextual inside `ensures` only (1.4, 2.5, 2.6).
- Full pattern syntax including `_`, literals, ranges, or patterns, nested
  patterns, positional and named variant fields (3.5).
- Unused binding rule relaxed for parameters and `_` names (3.1).
- Effect variables and effect subsumption (6.2). Multiple effects in a
  function type are parenthesized.
- Scope rules: background tasks, exit behavior, error propagation; `scope ...
  timeout` removed in favor of `task.with_timeout` (7).
- Cancellation is observable as a `Canceled` error from fallible blocking calls
  (7.2).
- `Mutex.with` signature and write back rule (5.4); lost update check `XO0520`
  and `Map.update` (5.2).
- Test blocks get an implicit `os: TestOs`; `std/test` renamed `std/testing` (9.2).
- Logging is ambient and untracked (6.1).
- Slicing with ranges, closure literal grammar, trailing commas, const struct
  literals, `{}` is always an empty map (1.6, 3.x, 15).
