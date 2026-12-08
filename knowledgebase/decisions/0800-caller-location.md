# 0800: Caller location at compile time

Status: Accepted 2026-12-07 (owner, xw decisions #780 and #781; task
#1699). Surface details (the `uses caller` marker, `CallSite`, the two
codes) by xo-lang-1 within the owner's design.

## Context

ADR 0799 (std/log's slog surface) needs a log record's source: the
function, file and line of the log call. Go's slog reads it with
`runtime.Caller(skip)`, a walk of the goroutine's stack through the
binary's line tables. The owner chose (xw #780) a general intrinsic,
usable beyond std/log, and (xw #781) to compute it at compile time,
like Rust's `#[track_caller]`, rather than with a runtime stack walk.

Xo already passes call-site constants in two narrow ways: decision
0173's log attribution (the calling module, through a thread-local word
set before a log call) and decision 0597's amendment (a std function's
trailing `rt.Loc` parameter, filled with the call's `file:line`). Both
are internal to std.

## Decision

1. **Marker.** `uses caller` in a function or method declaration's uses
   clause marks it as tracking its caller. Like `realtime` (core 6.5,
   decision 0133) it sits in the uses clause but is not an effect: a
   caller does not declare it and it does not join effect sets.
2. **Value.** The prelude struct `CallSite { function: Str, file: Str,
   line: Int }`. `function` is the declared function the call is
   written in (a closure's calls name the function the closure is in;
   methods as `Type.method`), `file` the source file's path relative to
   its module's root with `/` separators (std files as `std/NAME.xo`),
   `line` the line the call starts on. Two machines building the same
   tree get the same text (0799 item 5).
3. **Read.** `CallSite.caller()`, an associated function of the prelude
   struct, gives the call site of the marked function it is written in.
   Anywhere else (an unmarked function, the top level, a closure) it is
   `XO1406`.
4. **Wrappers.** A call from a marked function to a marked function
   passes the outer call site on, as `#[track_caller]` does; this stands
   in for Go's `skip`. A wrapper that should report its own line is left
   unmarked.
5. **Direct calls only.** A marked function named as a value (function
   value, method value) is `XO1407`, and a marked method does not satisfy
   an interface's method: such calls have no call site the compiler can
   see.
6. **Lowering.** A marked function has one hidden trailing parameter, a
   constant `Str` holding the site (`file`, `line` and `function`, each
   ended by a newline), set at each call as 0597's `rt.Loc` is (a string
   constant, so no allocation and nothing new in any backend's lowering);
   a marked caller passes its own hidden parameter instead.
   `CallSite.caller()` splits it into the struct's views. Same on arm64,
   amd64, LLVM and wasm, stripped or not, inlined or not.

## Consequences

- std/log (0799 item 5) marks its log functions and fills
  `Record.source` from `CallSite.caller()`; any library can do the same
  (assertion helpers, error constructors, test helpers).
- Spec: core 6.6, two rows in 10.6 (`XO1406`, `XO1407`), the prelude's
  `CallSite` in std.md 2.
- A marked function costs one argument a call; reading the site costs
  three string views. No line tables are needed at run time.
- Calls through function values and interfaces cannot carry a site, so
  marked functions are direct-call only; lifting that (a site stored in
  the function value, as Rust's shim reports the definition) is left
  open.

## Alternatives

- **Runtime stack walk** (Go's `runtime.Caller`, unwind tables plus the
  DWARF line program): native only (no wasm), needs line information in
  the binary, loses inlined frames unless inline tables are read, and
  the first lookup parses the line program. Rejected by the owner (xw
  #781).
- **A plain trailing `CallSite` parameter filled when omitted** (0597's
  `rt.Loc` made public): no marker, but every wrapper must name and
  forward the parameter, and it exposes the encoding in signatures.
- **A free function `caller()`**: the prelude declares no free
  functions; an associated function of the struct keeps the name
  together with its type (Rust's `Location::caller()`).
