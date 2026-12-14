# std/log changes

## 2026-12-14: perf: a JSON string without a backspace or a form feed takes the runtime codec again (task #2206)

- Kind: perf (task #2206; found by task #2205's log perf rerun: json was 1.115 times Go's time, was 0.962)
- Before: #2188's `json_str` ran every string through its per-rune escaper, so the JSON path was about 15% slower and the perf row failed; that escaper agrees with `rtjson.json_enc` on every byte except `\b` and `\f`
- After: `json_str` scans for the byte `0x08` or `0x0c`; a string with neither takes `rtjson.json_enc`, and the per-rune slog escaper stays for those two bytes. The output is unchanged (checked against Go: `rtjson.json_enc` leaves `<`, `>`, `&` raw and escapes U+2028/U+2029, as slog does)
- Test: cmd/xo TestLogJSONEscapeCost (the plain-message against backspace-message CPU ratio: 0.81 after, 1.00 before); std/testing's slog property through internal/goref/log with `--ref`; the log perf row's json 0.970 (was 1.115)
- Shipped in: not yet released


## 2026-12-14: fix: a JSON string escapes a backspace and a form feed as \u0008 and \u000c, as log/slog writes them (task #2188)

- Kind: fix (task #2188; found by routing std/testing's std/log fuzz property's JSON half through internal/goref/log, xw #1314/#1315)
- Before: `log.info("a\bc")` wrote `{"msg":"a\bc"}`; a backspace and a form feed were letter-escaped
- After: `{"msg":"a\u0008c"}`. slog has its own escaper (internal/json), not `encoding/json`'s, and they differ: `encoding/json` letter-escapes `\b` and `\f` since Go 1.22, slog writes `\u0008` and `\u000c`. `std/log` now has its own `json_str`/`json_hex4` for every string it writes (message, keys, and a field's string value); **`std/json` keeps `encoding/json`'s rule** and is untouched
- Test: std/log_test.xo "a JSON string escapes a backspace and a form feed as \u0008 and \u000c, as log/slog's JSONHandler writes them (task #2188)" (fails at the base); the std/log fuzz property in std/testing_test.xo now compares its JSON half against Go (internal/goref/log) instead of an Xo model that shared the same wrong rule
- Shipped in: not yet released


## 2026-12-11: fix: a key in both a logger's with and the call is written twice, as log/slog writes it (task #1980)

- Kind: fix (task #1980; found in #1962's logfuzz rewrite; owner answer to ask #844, xw #849)
- Before: `log.with({"a": 1}).info("m", {"a": 2})` wrote one `a`, the call's (`a=2`, `"a":2`), the two maps merged; Go 1.26's slog handlers write both, `a=1 a=2` and `"a":1,"a":2`
- After: the JSON and text handlers write the logger's `with` fields, then the call's, a key in both twice; the new `Record.attrs: List[(Str, Value)]` holds them in that order for any handler (and `replace` sees each); `Record.fields` and `Record.values` stay merged maps
- Test: std/log_test.xo "a field in both a logger's with and the call is written twice, with's first, as log/slog's handlers write it (task #1980, logfuzz rows 154 and 186)" and "replace sees each of a logger's fields, a name in with and the call twice (task #1980)" (both fail at the base); the logfuzz corpus's 22 such cases rewritten from go1.26.11's slog; std/testing_test.xo's std/log fuzz model
- Shipped in: not yet released


## 2026-12-11: fix: a field named level, msg or time is a second JSON key, as log/slog writes it (task #1962)

- Kind: fix (task #1962; found by ds-3's log stress wants, task #1949)
- Before: a JSON record (configure's JSON format and json_handler) wrote a field named `level`, `msg` or `time` in the built-in's place, so `log.info("m", {"level": "X"})` gave `{"time":...,"level":"X","msg":"m"}` and the record's own level was lost; the text line already wrote `level=X` as an ordinary key
- After: the built-ins first, then every field in the order given, a field of one of those names a second key, as Go 1.26's slog.JSONHandler writes `{"time":T,"level":"INFO","msg":"m","level":"X"}`; std's module attribution still replaces a field named `module`
- Test: std/log_test.xo "a field named level, msg or time is a second key in JSON, as in text and log/slog's handlers (task #1962)" (fails at the base); golden internal/llvm/testdata/golden/log_json_keys; std/testing_test.xo's slog property model
- Shipped in: not yet released


## 2026-12-08: feature: Record.source and add_source (log/slog's AddSource; task #1696, decision 0799)

- Kind: feature (task #1696)
- Added: `struct Source {function, file, line}` and `Record.source: Source?`, the log call's site from the compiler (core 6.6 `uses caller`, ADR 0800): `debug`, `info`, `warn`, `error` and Logger's methods are marked `uses caller`, so a wrapper marked the same reports its own caller. `text_handler` and `json_handler` take `add_source: Bool = false`; with it a record with a site writes slog's `source` attribute (JSON group after level; text `source=FILE:LINE`), `replace` sees it, and a record without a site writes none.
- Test: Go's TestRecordSource and TestJSONAndTextHandlersWithUnavailableSource ported in std/log_test.xo, plus replace dropping source (log 24 of 24)
- Shipped in: not yet released


## 2026-12-07: feature: the automatic LogValuer (log/slog's LogValuer without log.valuer; task #1702, decision 0799)

- Kind: feature (task #1702)
- Added: a field whose type implements LogValuer (and has no Display text) is written as its log_value() by every handler without `log.valuer(v)`: `log.info("login", {"tok": tok})` redacts a Token as Go's slog does. The value is resolved where it becomes a Debug value (the compiler's dyn kind 9); its Debug text elsewhere stays the type's own.
- Test: golden internal/llvm/testdata/golden/log_valuer_auto (text, JSON, and the Debug text outside a log call) on arm64, LLVM and wasm; at the base the fields print as the structs, password included.
- Shipped in: not yet released


## 2026-12-07: feature: log.valuer and LogValuer (log/slog's LogValuer; task #1696, decision 0799)

- Kind: feature (task #1696)
- Added: `interface LogValuer { fn log_value(self) -> Value }` and `log.valuer(v)`, a field value written as v.log_value() by every handler (a secret redacted, a struct as a group of chosen fields); explicit at the call, where slog resolves it from the type (decision 0799's note)
- Test: golden internal/llvm/testdata/golden/log_valuer (text, JSON and Debug text) on arm64 and LLVM; it caught the text format writing the encoding of a Str-valued valuer, fixed before landing; std/log's tests pass (20)
- Shipped in: not yet released


## 2026-12-07: feature: the handlers' replace option (log/slog's ReplaceAttr; task #1696, decision 0799)

- Kind: feature (task #1696)
- Added: text_handler's and json_handler's replace option: an effect free function given the enclosing group names, the key and the value of each attribute (the built-in time, level and msg first, with no groups, then each field leaf), returning the key and value to write or None to drop it; a built-in given a new key is written as a field (after the record's own, where Go keeps its place)
- Test: slog's TestReplaceAttrGroups ported (the calls compared sorted: Go calls it for a logger's With fields at With time), and a drop, rename and redact case in JSON and text; std/log's tests pass (19)
- Shipped in: not yet released


## 2026-12-07: feature: LevelVar and the handlers' level_var option (task #1696, decision 0799)

- Kind: feature (task #1696)
- Added: log.level_var and LevelVar (log/slog's LevelVar: level, set, text, parse_set; copies share one atomic cell), and text_handler's and json_handler's level_var option, read per record; setting it moves the call sites' guard to the installed handler's new lowest level, so a record it now takes is not dropped before the handler is asked
- Test: slog's TestLevelVar, TestLevelVarMarshalText, TestLevelVarAppendText, TestLevelVarString and TestLevelVarFlag ported as one test (a handler made with it follows each change from the next record); std/log's tests pass (17)
- Shipped in: not yet released


## 2026-12-07: feature: Level text and parse, discard, Value text, kind and equality, Record.with_fields (task #1696, decision 0799)

- Kind: feature (task #1696)
- Added: Level.text and Level.parse (log/slog's Level.String and UnmarshalText; Level stays a four-value enum, so an offset such as INFO+2 is an error, owner xw #780), LevelErr, log.discard (DiscardHandler: enabled for no level, so arguments are not evaluated), Value.text, Value.kind and Value.equal (slog's Value.String, Kind.String and Value.Equal), Record.with_fields (Record.AddAttrs)
- Test: slog's TestLevelString, TestLevelParse, TestLevelParseError, TestKindString, TestValueEqual, TestValueString, TestDiscardHandler, TestSetAttrs and TestAliasingAndClone ported (their offset and pointer rows have no Xo form); std/log's tests pass (16)
- Shipped in: not yet released


## 2026-12-06: test: log parity pass 2, 14 ported and 42 skip-cited by missing function (task #1693)

- Kind: test (task #1693)
- Ported: the handler cases std/log can answer, each as a test over its handlers: TestDefaultHandle's message/preformatted/group chains, TestSecondWith, TestHandlerEnabled's level matrix, TestMultiHandler's any-enabled rule, TestLoggerError's err field, TestTextHandler's quoted key with "=" and a quote, and, already carried, TestJSONAndTextHandlers, TestEmptyGroup, TestJSONHandler's no-ReplaceAttr line, TestTextHandlerPreformatted, TestAttrs and TestRecordAttrs (through the preformatted and value-kind rows), TestAnyValue's scalar mappings, and TestLoggerNoOps (the empty with and with_group rows)
- Skipped: the other 42, each cite naming what it needs: ReplaceAttr, AddSource/Record.source, DiscardHandler, the !ERROR spelling, allocation counts, Level.text/Level.parse (std's Level is a four-value enum) and LevelVar, Value.eq/Value.text/Value.any/Value.time/LogValuer, Record.clone and Record.add, MultiHandler.copy, Default/SetDefault, SetLogLoggerLevel/NewLogLogger/Logger.log/Logger.log_attrs, appendRFC3339Millis, and the log package's Logger (flags, prefix, Output)
- Test: gotestparity -module log: 56 of 56 named, 0 tests and 0 cases missing; std/log's tests pass (10 passed, 1 skipped without --real)
- Shipped in: not yet released


## 2026-12-06: test: Go's log and log/slog tests named, and duration/time rows (task #1686)

- Kind: test (task #1686)
- Go reference: go1.26.11's log and log/slog tests, as scripts/gotestparity -module log lists them
- Citations: the six tests the loggotests corpus and std/log_test.xo run are cited (TestJSONAndTextHandlers, TestEmptyGroup, TestHandlerEnabled, TestJSONHandler, TestTextHandler, TestTextHandlerPreformatted, TestMultiHandler); the other 49 carry one skip reason each, grouped where the reason is the same (ReplaceAttr and source, allocation counts, the package-global logger, Level's text/flag forms, Record's and Value's storage, the log package's Logger)
- Corpus: scripts/loggotests gained a durations-and-times case (3s and 1ns as JSON numbers, a nanosecond time as RFC 3339 in UTC), each row still with its bytes-plus-"!" negative control; internal/goref/log writes the time attr in UTC so the generated rows do not depend on the host's zone
- Test: gotestparity -module log: 56 of 56 named, 0 tests and 0 cases missing
- Shipped in: not yet released

## 2026-12-07: fix: JSON strings keep <, > and & as log/slog's JSONHandler does

- Kind: behavior (breaking: four characters of a JSON record's strings)
- Commit: this commit
- Found by: task #1672 (xo-lang-2's #1670 probe ran the testing module's fuzz property at seed 2)
- Go reference: log/slog's JSONHandler appendEscapedJSONString: <, > and & unescaped, U+2028 and U+2029 escaped (go1.26.11)
- Test: std/log_test.xo's JSON record test, std/testing_test.xo's slog property (its lg_json_str model), corpus loggotests

The JSON record was written as encoding/json's Marshal would (the Go
backend's rule): <, > and & became \u003c, \u003e and \u0026, which the
byte-for-byte loggotests comparison caught once goref/slog stopped
re-sorting Go's line. They stay as they are, as slog writes them, on every
backend. std/testing_test.xo's time property also asks the reference for a
Go layout by constant name (RFC3339Nano for Xo's RFC3339, which holds
{frac}), where it sent an index the reference read as a layout.

## 2026-12-06: behavior: a record's JSON is in log/slog's order, not sorted


- Kind: behavior (breaking: the JSON key order)
- Commit: this commit
- Found by: task #1651 (the loggotests corpus compared byte for byte with slog)
- Go reference: log/slog's JSONHandler, attributes appended in order (go1.26.11)
- Test: internal/stdtest/testdata/corpus/loggotests (byte for byte, time masked), std/log_test.xo, std/testing_test.xo's slog property, the log_handlers and log_group goldens
- Shipped in: not yet released
- Timing: none

configure's JSON format and json_handler wrote an object's keys sorted by
name ({"a":1,"level":"INFO","msg":"m","time":...}). log/slog's
JSONHandler writes time, level and msg first, then the attributes in the
order given, a group nested where its attribute was ({"time":...,
"level":"INFO","msg":"m","a":1}). std now writes slog's order, and the
loggotests corpus compares the whole line byte for byte (the record's
time masked to T, since the test world has its own clock). A field named
level, msg or time replaces the built-in in its place, as before; std's
module attribute goes last.

## 2026-12-04: behavior: a Time or Duration attr is written as log/slog writes it

- Kind: behavior (breaking for JSON durations)
- Commit: this commit
- Found by: task #1434 (the slog property's Time and Duration tokens); owner decision #709 (option A: match slog fully)
- Go reference: log/slog's TextHandler (appendRFC3339Millis, Duration.String) and JSONHandler (appendJSONTime, int64 nanoseconds), go1.26.11; encoding/json's Time and Duration for configure's JSON format
- Test: std/testing_test.xo's slog property now generates Time and Duration fields (a Time over its whole range and around millisecond edges, any Duration) against Go; the log_handlers golden
- Shipped in: not yet released
- Timing: none

A Time or Duration attr was a Value.Any of its Debug text: value_of now
reads its static kind (rt.dyn_kind, set by the compiler since
2026-11-12), so it is Value.Time or Value.Dur, also inside a group.
text_handler writes a Time as RFC 3339 with exactly three fraction
digits, truncated, in UTC (2026-12-04T10:20:30.123Z); a Duration as
before (1.5s). The JSON handler and configure's JSON format write a
Time as an RFC 3339 string with the nanoseconds' trailing zeros removed,
and a Duration as an integer of nanoseconds ("d":1500000000, was
"d":"1.5s"). configure's text format is unchanged.

## 2026-12-04: test: the slog property's reference can name time and duration attrs; both are left out until a Time carries its kind

- Kind: test (reference program and the property's note only; no std/log behavior change)
- Commit: this commit
- Found by: task #1434 (extending the property to every value kind)
- Go reference: log/slog's TextHandler and JSONHandler (go1.26.11) for Time and Duration attrs (internal/goref/slog's new t and d tokens)
- Test: std/testing_test.xo's slog property at 5000 cases on seeds 1 and 2 with the current generated kinds
- Shipped in: not yet released
- Timing: none

A Time field was generated and failed at once: slog's TextHandler writes a
Time as RFC 3339 with milliseconds (`1970-01-01T00:00:00.000Z`), std writes
its Debug text (RFC 3339Nano, `1970-01-01T00:00:00Z`); a Duration in JSON is
a number of nanoseconds for slog (`"a":0`), the text `"0s"` for std. The
cause is std/native/log.xo's value_of: a Map[Str, Debug] carries no kind, so
a Time or a Duration becomes Value.Any(text) and the handlers cannot format
it as slog does. Fixing it is a compiler change (Debug carries the static
kind), not a handler change: the property leaves time and duration fields out
until then, and the reference keeps its t and d tokens ready for that.

## 2026-12-04: fix: text_handler and json_handler write both fields whose dotted keys are equal, as log/slog's handlers

- Kind: fix
- Commit: this commit
- Found by: task #1371's run of task #1366's slog property (a --fuzz --ref case), finding SL_X5 (task #1382)
- Go reference: log/slog (go1.26) text_handler.go, json_handler.go, handler.go appendAttr
- Test: std/log_test.xo "text_handler and json_handler write both fields whose dotted keys are equal, as log/slog's handlers (task #1382)" (fails at the base); std/testing_test.xo's slog property with SL_X5 on (300 s --fuzz --ref clean)
- Shipped in: not yet released

A field `a.b` beside a group `a` holding `b` wrote one `a.b=` in text
and dropped `"a.b"` in JSON; log/slog writes both (`a.b=x a.b=y`, and
`"a":{"b":"y"},"a.b":"x"`), and so do text_handler and json_handler
now. They take a top-level field's value from the record's values rather
than `Record.fields`, a Map by dotted key, which still holds one of them.
No API change.

## 2026-12-04: fix: text_handler quotes and writes whole Floats as log/slog's TextHandler, and a dotted group name is written once in JSON

- Kind: fix
- Commit: this commit
- Found by: task #1366's property test against log/slog (internal/goref/slog), findings SL_X1, SL_X2, SL_X3 (whole Floats, owner decision #693) and SL_X4
- Go reference: log/slog (go1.26) text_handler.go needsQuoting and appendString, json_handler.go
- Test: std/testing_test.xo "a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366)" with SL_X1 to SL_X4 on, failing before and passing after against Go; std/log_test.xo "text_handler writes as log/slog's TextHandler: quoted keys and strings (task #1371), whole Floats as strconv 'g' (decision #693)" (fails at the base)
- Shipped in: not yet released

text_handler quotes a key, and a string or `Any` value, with strconv.Quote when slog
would: an empty text, a byte below a space, a space, `=`, `"`, or a rune
that is invalid, a space or not printable. `a=x y` is now `a="x y"`, `a=`
is `a=""`, `x y=1` is `"x y"=1`. Numbers, booleans, times and durations
are written as before.

text_handler writes a whole-number Float as slog's strconv `'g'` text:
`f=1`, `f=0`, `f=-0`, `f=1e+21` (it wrote Xo's `f=1.0`). JSON records
already wrote `1`. configure's own text format (spec 13.3) is unchanged
and keeps `1.0`.

json_handler wrote each member of a group whose name has a dot twice,
nested and flat (`{"a.b":{"a":"e"},"a.b.a":"e"}`); it writes it nested
only, as slog.

## 2026-12-04: test: text and JSON handler lines for levels, kinds and groups

- Kind: test
- Commit: this commit
- Found by: task #1295 (only the JSON escaping case was in the module test)
- Go reference: log/slog handler_test.go, json_handler_test.go, text_handler_test.go (go1.26.11)
- Test: std/log_test.xo "as log/slog's handler tests: levels, attrs and groups in text and JSON"
- Shipped in: not yet released

The text line writes the time, level and msg then the fields in order (k=v n=1 b=true, a
group as g.k=v), the JSON line sorts its keys and nests a group, and a handler's level
drops records and sets enabled. slog's quoting of values with spaces or quotes, and its
msg="" for an empty message, are not ported: std/log writes values as they are and leaves
an empty msg out (log_handlers' golden).

## 2026-12-03: fix: JSON records are written again on wasm

- Kind: fix
- Commit: this commit
- Found by: task #1249 (tier 5902, #1247: TestWasmCommandGoldens and TestSelfhostWasm log goldens lost every JSON line)
- Go reference: none (a write path of Xo's runtime)
- Test: the wasm log goldens (logging, log_state, log_handlers, log_group, log_json_keys) fail at 4c228b8fb4 and pass after
- Affected: wasm builds since 2026-12-02 (4c228b8fb4); native unchanged
- Shipped in: not yet released

The 2026-12-02 change wrote a JSON record through llrt's stdio.eprint,
which writes nothing in a WASI module; a wasm build writes it through the
runtime's eprintln again, chosen at compile time.

## 2026-12-02: perf: a JSON record is written without a copy for its newline

- Kind: perf
- Commit: this commit
- Found by: task #300 (host 1 linux/arm64 rows: bench/perf/log json 1.13 of Go with standard error to /dev/null)
- Go reference: log/slog json_handler.go (the handler appends the newline to its buffer and writes once)
- Measured: linux/arm64 host 1, 9 interleaved rounds, json 1.061 of Go before and 1.019 after (to a file 1.072 and 1.018); xo bench --ab json 3: wall 0.981 of before (0.94 to 1.04, within noise, n=4)
- Test: log module tests; bench/perf/log json output unchanged (time masked)
- Affected: none (no behavior change)
- Shipped in: not yet released

rt.eprintln copied each JSON line into a new buffer to add the newline;
the line is now written with the newline appended in its spare capacity.

## 2026-11-18: perf: a JSON record writes its fields from the pair list

- Kind: perf
- Commit: this push
- Found by: task #271 (bench/perf/log json 1.10 to 1.12 of Go on linux/amd64)
- Go reference: log/slog json_handler.go (attributes appended in order, no map)
- Measured: linux/amd64 exclusive 3 rounds, json 1.108 to 1.120 of Go before, 0.986 to 0.999 after (text unchanged, 0.86); callgrind linux/arm64 10,146 to 8,849 instructions a record
- Test: log module tests; the 8 log goldens on arm64 (output unchanged; a record with groups keeps the old path)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-17: perf: a JSON record skips the fields' text view

- Kind: perf
- Commit: this push
- Found by: task #271 (bench/perf/log json 1.204 of log/slog's wall on host 1, 1.184 on the Mac)
- Go reference: log/slog's JSONHandler (values encoded as they come)
- Test: the log module tests; golden log_json_keys (the same lines as before)
- Timing: Mac, 1,000,000 JSON records: 0.72 s to 0.67 s user (the write per record, as slog's, is most of the rest); host 1 `xo bench --ab` (ab-host.sh 404753408 abf4ac162, n=3) wall 0.983 (0.976 to 0.984), better: the write dominates there, so json stays about 1.18 of slog
- Shipped in: not yet released

A record written as JSON outside a test built the fields' text view (each
value's text) as well as their values, and used only the values; it now
builds the values alone.

## 2026-11-17: perf: JSON records through log.configure are built in one string

- Kind: perf
- Commit: this push
- Found by: std/evidence/log/perf.md (task #88): json 1.537 times Go's log/slog on linux/arm64 host 1
- Go reference: log/slog JSONHandler (one buffer per record), go1.26 (Copyright 2022 The Go Authors, BSD-style license)
- Test: golden log_json_keys (keys sorted, replaced time, level and msg, groups, escaping; the same output before and after); host 1 `xo bench --ab` bench/perf/log json: 0.804 of before (wall 125.1 to 100.5 ms; cpu 0.799)
- Shipped in: not yet released

A JSON record from `log.configure(out, format: Format.Json)` appended its keys and values into one string with room reserved, where it built a list of (key, JSON text) pairs, a string per value, and the line by concatenation. The output is unchanged.

## 2026-11-16: perf: group decoding compares the field tag as a byte

- Kind: perf
- Commit: this push
- Found by: cmd/xo TestVetCostStd (XO0913 at std/native/log.xo:162, reported by Xo Lang 2: bench programs reaching std/log were refused)
- Go reference: none (internal encoding of groups, decision 0678)
- Test: TestVetCostStd (failed before, passes after); xo test --std-module log
- Shipped in: not yet released

Decoding a group's fields took a one-byte Str slice per field for its tag; it now compares the byte.

## 2026-11-16: feature: groups (log.group, Logger.with_group, Value.Group; decision 0678)

- Kind: feature
- Commit: this push
- Found by: the stdaudit gaps slog.Group and slog.Logger.WithGroup (decision 0678)
- Go reference: log/slog Group, Logger.WithGroup and the handlers' group rules (empty key inlined, empty group left out), go1.26 (Copyright 2022 The Go Authors, BSD-style license)
- Test: golden log_group (go, arm64, LLVM): text, JSON, handlers, configure, nested with_group
- Shipped in: not yet released

`log.group(fields)` is a field value that groups fields under the field's key, and `Logger.with_group(name)` puts a logger's later fields under name. Text records write dotted keys (`req.method=GET`), JSON records nested objects; `Record.values` carries `Value.Group` and `Record.fields` the dotted keys. Breaking for a `match` on `log.Value` with no `_` arm: add a `Group(fields)` arm.

## 2026-11-16: fix: JSON records escape <, > and & and write floats as Go's json.Marshal

- Kind: fix
- Commit: this push
- Found by: internal/stdtest/logfuzz_test.go (task #108), seed 2
- Go reference: encoding/json Marshal (HTML escaping, floatEncoder), go1.26 (Copyright 2010 The Go Authors, BSD-style license), which the Go backend's records use
- Test: std/log_test.xo "JSON records are Go's json.Marshal" (failed before); TestLogFuzz 20,000 cases (arm64)
- Shipped in: not yet released

On the native backends a JSON record left `<`, `>` and `&` as they are and wrote a Float field with its Xo text (`1e+20`, `1e-07`); the Go backend's records (json.Marshal) write `\u003c`, `\u003e`, `\u0026` and encoding/json's numbers (`100000000000000000000`, `1e-7`). Both configure's records and json_handler's now do as Go.

## 2026-11-12: feature: log handlers, sinks and typed values

- Kind: feature
- Commit: this push
- Found by: the owner's std features axis, high group (decision 0617 C)
- Go reference: log/slog Handler, TextHandler, JSONHandler, Value
- Test: golden log_handlers (arm64, LLVM, Go backend parity, wasm); cmd/xo TestAuditInstalls
- Shipped in: not yet released

`configure_handler(h)` sends every record to a `Handler[fx]`; `text_handler` and `json_handler` write `configure`'s lines to a `Sink[fx]` (`stderr_sink`, `stdout_sink`, `file_sink`, `conn_sink`, `func_sink`); `multi` and `level_range` combine them. A handled `Record` gains `time` and `values` (`log.Value`, log/slog's `Value`). A sink's write error drops the line and counts it (`dropped()`). The installing call performs the handler's effects (spec core 6.3); `xo audit` lists it. Times and durations arrive as `Value.Any` for now.

## 2026-11-11: docs: the header says what the module is for

- Kind: docs
- Commit: this commit
- Found by: pkg.xolang.org and xolang.dev showed `xo doc std`'s summary of std/log as a note about the file (the Xo Lead, 2026-11-11)
- Go reference: none
- Test: cmd/xo TestDocStdSummaries
- Shipped in: not yet released

The header comment of std/log.xo opens with a sentence that says what the module is for, which `xo doc std` lists as its summary. No declaration changed.

## 2026-11-07: feature: log calls below the level do not evaluate their arguments; `log.enabled`

- Kind: feature
- Commit: this push
- Found by: Xo Lang 1's xo-vs-go survey, row 7 (log/filtered 1.79x Go)
- Go reference: log/slog Logger.Enabled (Go builds a call's arguments before the level check; Xo now skips them)
- Test: golden log_lazy (arm64, LLVM, Go backend parity, wasm)
- Timing: pending, xo bench --ab on bench/perf/log filtered
- Shipped in: not yet released

`debug`, `info`, `warn` and `error` (and a `Logger`'s) are compiled as `if log.enabled(level) { call }` on every backend (decision 0558), so a record below the configured level builds no fields map, interpolation or `Debug` boxes. `log.enabled(level)` is new for work that is not an argument. An argument with a side effect does not run when the record is dropped.

bench/perf/log `filtered` (100,000 records below the level, two fields each) on linux/arm64 host 1, `--ab` against the commit before, 6 rounds: wall 13.5 ms to 0.54 ms (B/A 0.04, 0.039 to 0.047), max RSS unchanged (1260 kB).

## 2026-11-04: perf: a record's JSON keys are ordered by insertion, not sort_by

- Kind: perf
- Commit: this commit
- Found by: the log twin row (a closure and a second list per record)
- Go reference: log/slog's JSONHandler writes attributes in order; Xo sorts the keys of a record for stable output (unchanged)
- Test: internal/llvm/testdata/golden/log_with and the log goldens (same output)
- Shipped in: not yet released

The keys of a record (a handful) are put in order by insertion into a list of indexes, with no closure and no second list for `sort_by`. The output is the same.


## 2026-10-29: feature: a Logger that carries fields (log.with)

- Kind: feature
- Commit: this commit
- Found by: the 0.35 std survey (rank 14): a request id on every record
  of a handler meant passing the same map to each call
- Go reference: log/slog Logger.With (go1.26.1); decision 0413
- Test: internal/llvm/testdata/golden/log_with (arm64, LLVM, and the Go
  backend: fields on every record, a derived logger, a record's field
  overriding the logger's, the level filter)

`log.with(fields)` returns a `log.Logger` whose `debug`, `info`, `warn`
and `error` add its fields to every record; `l.with(more)` derives one
with more fields. A record's own field replaces the logger's of the same
name. A logger made in a dependency's code keeps that dependency as its
records' module (decision 0173).
