# 0799: The rest of log/slog's surface in std/log

Status: Accepted (owner, 2026-12-07, xw decision #780; proposed by xo-lang-2, 2026-12-07; task #1696)

## Context

ds-2's slog parity (task #1693, 6c7c697ac5) ported every Go test that
std/log's surface can answer and left 42 skipped, each naming what it
needs (std/log_test.xo, "The rest"). Some of those name something Xo
already does another way, some name Go internals, and some name real
features Go programs use: a handler option that rewrites or drops
attributes, the call site in a record, a handler that drops everything,
a level's text form and parsing, a level that changes while the program
runs, and a value's own logged form. This ADR proposes which of them
std/log gains and with what API, keeping std/log's shape (decisions
0018, 0413, 0558, 0617 C, 0678): `uses log` calls, a `Handler`
interface, `Sink`s, `Map[Str, Debug]` fields, and value types.

## Decision

The owner's answers (xw decision #780): Level stays a four-value enum,
so Level.parse of an offset such as INFO+2 is an error; the call site
comes from a general caller-location intrinsic in the compiler (Go's
runtime.Caller), usable beyond std/log and built by xo-lang-1, and
Record.source lands once it exists.

### Gains

1. **Level text and parse** (TestLevelString, TestLevelParse,
   TestLevelParseError, TestLevelMarshalText, TestLevelAppendText,
   TestLevelMarshalJSON, TestLevelFlag):
   `fn (l: Level) text() -> Str` ("DEBUG", "INFO", "WARN", "ERROR",
   the handlers' spelling) and `fn (static: Level) parse(s: Str) ->
   Level ! LevelErr`, case blind as Go's. Level stays a four-value enum:
   Go's offsets ("INFO+2", "WARN-1") parse to an error naming the
   offset (`LevelErr{msg}`), and their test rows stay skipped with that
   reason. Level's Display is its text, so a flag or JSON field writes
   it.
2. **LevelVar** (TestLevelVar and its four text and flag tests): a
   shared level a running program changes (an admin endpoint, a
   signal): `struct LevelVar {}` made by `fn level_var(l: Level =
   Level.Info) -> LevelVar`, with `set(l)`, `level() -> Level`, `text()`
   and `parse_set(s) -> () ! LevelErr`. It is a handle (copies share
   one atomic cell, as a Chan does). text_handler and json_handler gain
   `level_var: LevelVar? = None`, which overrides `level` when given.
3. **discard** (TestDiscardHandler): `fn discard() -> Handler[{}]`,
   whose `enabled` is false for every level, so calls under it evaluate
   no arguments (decision 0558).
4. **replace** (TestReplaceAttrGroups and slog's ReplaceAttr): text_handler
   and json_handler gain `replace: fn(List[Str], Str, Value) -> (Str,
   Value)? = None`, called with the enclosing group names, the key and
   the value of each attribute, the built-in time, level, msg and source
   ones too (with no groups) as Go's; None drops the attribute. An
   effect-free function only: a handler's effects are its sink's (0617 C).
5. **Source** (TestRecordSource, TestJSONAndTextHandlersWithUnavailableSource):
   `struct Source {function: Str, file: Str, line: Int}` and `Record.source:
   Source? = None`. The call site comes from the compiler's general
   caller-location intrinsic (owner, xw #780; xo-lang-1 builds it), read
   only on the enabled path. Handlers write it only with
   `add_source: Bool = false` (text `source=file:line`, JSON
   `"source":{"function","file","line"}` as Go's). The file is the path
   relative to its module root, so builds on two machines log the same text.
6. **Value text and equality** (TestValueString, TestValueEqual,
   TestKindString): `fn (v: Value) text() -> Str` (what the text handler
   writes) and `Eq` on Value (group members compared in order, as Go's
   Equal); `fn (v: Value) kind() -> Str` for Go's Kind names.
7. **LogValuer** (TestLogValue): `interface LogValuer { fn log_value(self)
   -> Value }`. A field whose static type implements it is captured as
   its `log_value()`, resolved once at the call (Go resolves up to 100
   levels; a LogValuer returning a Value cannot recurse here). For a
   secret's redaction and a costly field's lazy form.
   As built (task #1696, lead 2026-12-07): the call is explicit,
   `{"user": log.valuer(u)}` with `fn valuer[T: LogValuer](v: T) ->
   Valued`. The automatic form cannot be done in std alone: a field
   reaches std/log as a Debug value, and at run time only its kind code
   (rt.dyn_kind) and text are known, not whether its static type
   implements LogValuer. It needs a compiler dyn kind for LogValuer types
   (as DYN_TIME and DYN_DUR, compiler/ssa/iface.xo), xo-lang-1's area;
   it can come later without breaking log.valuer. A std test file's own
   type is not reached through the bound on the native backends
   (XO1201), so the golden log_valuer tests it.
   Automatic form (owner 2026-12-07, xw #784; task #1702): a value whose
   static type has std/log's `log_value(self) -> Value` and no Display
   text becomes a Debug value of kind 9 (compiler/ssa iface.xo
   DYN_VALUER): its text slot holds `log_value()` encoded as `Valued`
   encodes it and its dbg slot its own Debug text, so other Debug
   readers still see the type's text and std/log needs no new intrinsic
   (std/log is in xo's closure, so a seed must read it). `log_value()` is
   called when the value is converted to Debug, not when a record is
   formatted: the lead asked for the lazy form (a pointer to the method
   in the dbg slot, called by std/log), but the method needs its
   receiver and a Debug value keeps only text, so carrying the value
   would put an untracked heap object in a Str slot. Only values of a
   LogValuer type pay, at their conversion. A LogValuer type with its
   own Display text keeps the explicit `log.valuer(v)`.
   slog's LogValuer tests (task #1703, go1.26.11): ExampleLogValuer_secret
   and ExampleLogValuer_group are the golden log_valuer_auto, and
   TestJSONAndTextHandlers' "LogValuer" and "resolve" cases the golden
   log_valuer_slog (Go's JSON lines byte for byte; the text lines in
   std/log's layout). TestLogValue's cycle and panic cases have no Xo
   counterpart: a `Value` is never itself a LogValuer, so resolution is one
   step and cannot loop, and a fault in `log_value()` is a fault, not an
   error value; its "groups are not resolved recursively" case cannot be
   written, a `Value.Group` holding only `Value`s.
8. **Record.add** (TestSetAttrs): `fn (r: Record) with_fields(fields:
   Map[Str, Debug]) -> Record` for a handler that adds fields before it
   passes a record on. Odd key counts and "!BADKEY" cannot arise from a
   Map, so those rows stay skipped with that reason.

### Answered as they are (their tests ported as the Xo equivalent)

- **Record.clone** (TestAliasingAndClone): Record is a value; a test that
  changes a copy and checks the original is the port.
- **MultiHandler.copy** (TestNewMultiHandlerCopy): multi takes a List
  value; the same.
- **Default and SetDefault** (TestSetDefault): configure_handler is
  SetDefault and configure restores the default; the test is ported on
  them. No `default()` getter: a Handler value's effects are fixed where
  it is installed (0617 C), so handing the installed one back out would
  need an effect variable at every reader.

### Not ported (each keeps its skip)

- Allocation counts (TestAttrNoAlloc and three more): Go's allocation
  budget; std/log's costs are guarded by its perf evidence instead.
- The log package's Logger and its bridge (SetLogLoggerLevel,
  NewLogLogger, Logger.Output, SetFlags, SetPrefix: 10 tests): std/log
  is slog's shape only (decision 0018).
- appendRFC3339Millis (TestWriteTimeRFC3339): a Go internal.
- The "!ERROR:" spelling of NaN and Inf in JSON (TestJSONAppendAttrValueSpecial):
  std/json writes no NaN; std/log writes such a Float as the string "NaN"
  in JSON, said in std.md.

## Consequences

- About 30 of the 42 skips become tests; the rest keep a skip naming
  this ADR.
- Source capture waited for the caller-location intrinsic (ADR 0800,
  `uses caller`, in the 0.60.0 seed); it landed after that seed (task
  #1696). The other items were std/log only and landed first.
- spec/std.md 6 and std/changes/log.md gain the new surface.

## Alternatives

- **Level as an Int with named constants** (Go's shape, offsets
  allowed): rejected for now; the enum keeps exhaustive matches, and no
  Xo program has asked for in-between levels.
- **A setter on configure instead of LevelVar** (`log.set_level`): one
  global level only, where Go programs keep a level per handler.
- **Always write the source**: costs a field on every line; Go makes it
  an option, and so does this.
