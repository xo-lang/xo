# std/time changes

## 2026-12-14: fix: parse accepts the last instants of Time's range (task #2237)

- Kind: bug fix
- Before: a text at exactly an endpoint was refused: "1677-09-21T00:12:45Z" (also with an offset, a fraction, or a layout with no offset) was a ParseErr "outside the range of Time", and likewise "2262-04-11T23:47:15Z", though both are Int nanoseconds and Go's time.Parse reads them
- Now: the range checks in the layout readers, the RFC 3339 in-place reader and Civil.to_time accept both endpoints, matching civil_instant's own bound; the zone abbreviation lookup includes them too; one second past either end still errors
- Found by: task #2234's generated-layout property asking Go through internal/goref/time (the saved MIN_TIME_SECS corpus case)
- Test: std/native/time_test.xo "parse accepts the range's last instants, as Go's time.Parse does" fails before the change and passes after it
- Shipped in: not yet released

## 2026-12-06: fix: parse keeps the first nine fractional digits, as Go does (task #1701)

- Kind: bug fix
- Before: Parse("2021-09-29T16:04:33.0000000000Z") (and any fraction past nine digits) failed at the offset with `expected an offset: Z or +hh:mm`, where Go's time.Parse keeps the first nine digits and ignores the rest (its TestParseFractionalSecondsLongerThanNineDigits, Issue 48685)
- Now: both layout parsers (the civil walker and the stream walker) read the fraction with read_fraction: up to nine digits for the nanoseconds and any further digits consumed and dropped; the fixed {frac:N} forms are unchanged (exactly N digits)
- TestParseFractionalSecondsLongerThanNineDigits, flipped from asserting the refusal to Go's table (9, 10, 11, 12 and 15-digit rows) passes; std/time 12, native/time 18 and timego 15 tests pass, and the timegotests corpus (382 cases) passes
- Shipped in: not yet released

## 2026-12-06: test: Go's time tests named, 19 ported and 43 skip-cited by missing function (task #1694)

- Kind: test (task #1694)
- Ported in std/time_test.xo, each answering as go1.26.11 does: TestUnixUTCAndBack and TestUnixNanoUTCAndBack (the ends of a Time's range and samples), TestUnixMilli, TestUnixMicro, TestAddToExactSecond, TestParseDurationRoundTrip (the int64 ends), TestZeroTime (year 1 January 1 is a Monday, a Civil), TestZoneData (America/Los_Angeles at a winter and a summer instant), TestUSPacificZoneAbbr and TestAusZoneAbbr (an RFC 1123 stamp parses back), TestLocationNames (UTC's name), TestWeekdayString, TestRFC3339Conversion, TestParseDayOutOfRange and TestParseMonthOutOfRange (the tables), TestParseFractionalSecondsLongerThanNineDigits, TestFormatAndParse (samples)
- Ported in the corpus (scripts/timegotests now cites them): TestUnixNano and TestUnixNanoUTC, whose nanoutctests and nanolocaltests the corpus already ran under TestUnix's name; 382 cases
- Gap found (fixed in #1701): std/time's parse refused a tenth fractional digit where Go truncates
- Skipped: 43, each naming what it needs: Time.go_string, time.parse_time_zone, a {yday} layout token, Time.monotonic, the runtime Timer/Ticker/After/Tick/AfterFunc/sleep (std/time's clock-capability ticker and Virtual.sleep are the sans-I/O forms), gob and binary encoding, a Month enum, Zone.from_tzdata
- Test: gotestparity -module time: 121 of 121 named, 0 tests and 0 cases missing; std/time's tests pass (12 passed)
- Shipped in: not yet released


## 2026-12-06: fix: the Go-reference format and parse rows carry the layout text again (task #1673)

Task #1632 moved internal/goref/time's fmt and parse kinds from an index
into a Go layout list to the layout text itself, but the #1431 property in
std/testing_test.xo still sent the index, so the reference formatted with
the literal Go layout "0" and answered "0" where std/time formatted RFC
3339: the mismatch the #1670 probe found. The property now pairs std/time's
layout with Go's of the same shape (RFC 3339 uses Go's RFC3339Nano form,
since std/time's {frac} trims as .999999999 does) and sends Go's text. A
row pins a layout with no directives ("0" and "" are copied as Go's Format
copies them).

Tests: xo test --std-module=testing --fuzz --ref --cases=50 on seeds 1 to
4 passes the std/time property.

## 2026-12-06: fix: Duration.abs saturates, and a yearless layout is an error, not a fault (task #1640)

- Kind: fix
- Commit: this commit
- Found by: the corpus's two named differences (task #1632): TestDurationAbs's
  minimum Int, and parseTests's five rows whose layout has no year
- Go reference: time.Duration.Abs returns the maximum for the minimum;
  time.Parse reads a layout without a year as year 0
- Test: internal/stdtest/testdata/corpus/timegotests's dabs rows (the minimum
  row was skipped when the corpus found the fault) and its yearless parse
  rows; std/timego_test.xo's yearless check
- Shipped in: not yet released
- Timing: none

`Duration.abs` of `-2^63` ns is `2^63-1` ns, as Go's `Duration.Abs`: the
native prelude's `duration_abs` does it where the method fell back to
`Int.abs` and faulted. A layout without a year keeps returning a
`ParseErr` (Go's `time.Parse` reads year 0, outside what a `Time` holds;
spec/std.md 67 and std/changes/timego.md say so): an error, not a fault.

## 2026-12-06: test: Go's time package's own table tests as a corpus (task #1632)

- Kind: test
- Commit: this commit
- Found by: task #1632 (Go unit-test parity, the gotestparity gap list: std/time
  had 10 of 114 Go tests cited)
- Go reference: the local GOROOT's src/time (go1.26.11) exported-API test files
  (format, time and zoneinfo tests), through internal/goref/time: Format with
  any layout, ParseInLocation with Go's rules, Duration's String, parse, round,
  truncate, abs and conversions, Time's Add, Sub, Truncate, Round, Unix
  methods, MarshalText, MarshalJSON, UnmarshalText, Civil (wall clock, offset,
  abbreviation) and LoadLocation
- Test: internal/stdtest/testdata/corpus/timegotests, generated by
  scripts/timegotests: 378 cases on arm64 and LLVM
  (TestStdCorpora), and its negative control (every corrupted want differs)
- Shipped in: not yet released
- Timing: none

The corpus reads the Go tests' own tables with go/ast (formatTests, the
TestFormatSingleDigits, TestFormatFractionalSecondSeparators,
TestFormatSecondsInTimeZone, TestMissingZone, TestMinutesInTimeZone and
TestUnderscoreTwoThousand cases, TestFirstZone, parseTests, rubyTests,
parseErrorTests, the month and day range tables, TestParseInLocation,
TestStd0xParseError, secondsTimeZoneOffsetTests, the duration string, parse,
round, truncate and abs tables, the Time sub and unix tables, the JSON texts,
utctests and localtests, TestLoadLocationValidatesNames, TestBadLocationErrMsg
and TestLocationNames), and takes Go's answer live: the Go tests force Local to
America/Los_Angeles, and the rows' "Local" is that zone.

The classes not in the corpus, with their reasons in the generated header, are
the wide years (a Time holds 1677 to 2262, a Civil 1 to 9999, so
TestFormatShortYear's years -100001 to 100001 and TestTruncateRound's
Date(-1) have no counterpart), Go's zero Time and monotonic sentinels, the
ISO week, day-of-year and days-in-month numbers and AddDate normalization
that std's Date does not have, the Location-from-bytes tests (a Location built
from bytes, not a name), the ticker, timer, sleep, after, race and monotonic
tests (concurrency and the runtime, not a value's answer), the zone transition
tables keyed on Go's zone internals (the instants are civil rows in the zones
they name), Go's binary and gob encodings, and fuzz targets, examples and
benchmarks.

Two differences the corpus found are documented in its header and left out of
the rows: a layout without a year reads 1970 in std/time's own parser and year
0 in std/timego (Go's rule; a Time holds neither), so those parse rows expect
std/timego's error; and `Duration.abs` of the minimum Int falls back to
`Int.abs`, which faults where Go's `Duration.Abs` returns the maximum (a std
difference; no std change here).

scripts/gotestparity -module time: std/time's cited exported-API tests go from
10 of 114 (146 cases missing) to 59 of 121 (63 cases missing).

## 2026-12-04: test: a Go reference property for formats, zones, durations and rounding

- Kind: test
- Commit: this commit
- Found by: task #1431 (test gaps; std/timego's property covers Go layouts and fixed offsets only, not std/time's own layout text in real zones)
- Go reference: Go 1.26's time package (Format, ParseInLocation, Duration.String, ParseDuration, Truncate, Round and Zone)
- Test: std/testing_test.xo "std/time formats, parses, adds and rounds as Go's time package", "std/time prints and parses durations as Go's time package" and "std/time truncates and rounds as Go's time package" (5000 cases on each of seeds 1 to 4)
- Shipped in: not yet released

The property lives in std/testing_test.xo: std/testing imports std/time, so a
std/time_test.xo property would make an import cycle. It compares Format,
the parse of the formatted text back, offset_at and abbreviation_at, Add and
Sub, Duration.display and Duration.parse, truncate and round against Go for
1970 to 2037 in eight zones with letter abbreviations. Left out as
documented differences: Go's Parse leniencies (one digit numeric field,
extra spaces) where std/time's parse is strict; a text without a year (1970
here, year 0 in Go); a civil time in a gap or overlap with no {offset}
(std/time refuses it); a numeric zone abbreviation ("+1030" in the tz data
for Australia/Lord_Howe), which Go's MST layout formats but cannot parse;
Duration.parse trims its text; and parse error texts, which are std/time's
own.

## 2026-11-19: fix: Civil.format of years -1 to -999 and of offsets under a minute

- Kind: fix
- Commit: this push
- Found by: task #241 (owner's v0.51.1 evaluation, b45)
- Go reference: time/format.go appendInt (the year) and the "-0700" zone (whole minutes)
- Test: std/timego_test.xo "Civil.format years -1 to -999 and offsets under a minute match Go" (fails before: "-001", "-0000")

`{year}` of a year from -1 to -999 had three digits (`-001`); as Go's
appendInt it is "-" and four digits (`-0001`). `{zone}` of an unnamed
offset from -59 to -1 seconds was `-0000`; it counts whole minutes, as
Go's `-0700` and Xo's `{offset}`, so it is `+0000`. Both backends.

## 2026-11-18: fix: a Civil past Go's years on the Go backend

- Kind: fix
- Commit: the task #242 b32/b41/b43 push (std/rt/timecivil.go, timefmt.go)
- Found by: task #242 (owner's v0.51.1 evaluation, b43)
- Go reference: none (native's std/native/time.xo civil arithmetic, ported)
- Test: internal/gen TestGolden/civil_wide_years (fails before: wrapped years and weekdays, a wrapped unix)

On `--backend=go`, a `time.Civil` whose year is past Go's Time range
(about 292e9) formats its own year and weekday, and `unix`,
`days_until` and `add_days` fault when the answer does not fit `Int`,
as native does, instead of wrapping.

## 2026-11-16: feature: time.virtual, a pure Clock

- Kind: feature
- Commit: this push
- Found by: task #141 (decision 0652 step 3): sans-I/O timers
- Go reference: none (Go's tests use fake clocks of their own)
- Test: golden clock_virtual (arm64, LLVM, wasm, Go parity): a retry loop pure with a virtual clock, shared copies, sleep_or_cancel; errorcheck clock_effect_arg
- Shipped in: not yet released
- Timing: none (no hot path)

`time.virtual(start)` is a `Clock[()]` whose time moves only by `sleep` and `advance`. `Ticker`'s clock and `ticker`'s parameter are `Clock[clock]`.

## 2026-11-16: behavior: Date's JSON is its text

- Kind: behavior (breaking)
- Commit: this push
- Found by: task #113 (pgx pgtype.Date.MarshalJSON and UnmarshalJSON); the lead's decision 2026-11-16
- Go reference: Go's time "2006-01-02" layout (Copyright 2009 The Go Authors, BSD-3-Clause) as pgx v5.12.0 pgtype/date.go MarshalJSON writes it (MIT License)
- Test: std/native/time_test.xo ("a Date's JSON is its text"); golden time_hostile_date (object and text bodies, the far ends of Int, Feb 29 of a common year, a one digit month: Go, arm64, LLVM); the same program on the Go backend and arm64 gave the same output
- Shipped in: not yet released

`derive Json(via: json.Value, to: date_json, from: date_of_json)`: a Date encodes as "YYYY-MM-DD"; decoding takes that text or, until the next minor release, the earlier `{"year","month","day"}` object, both checked by time.date (years 1 to 9999), so a hostile body is a decode error rather than a Date that later faults.

## 2026-11-15: feature: Duration hours, minutes, micros; RFC1123Z and DATE_TIME

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): time.Duration.Hours, Minutes, Microseconds, time.RFC1123Z, time.DateTime
- Go reference: time.Duration.Hours, Minutes, Microseconds; time.RFC1123Z, time.DateTime (go1.26.1)
- Test: internal/stdtest/testdata/corpus/time (scripts/stdcorpus time): 220 durations against Go's Microseconds and the bits of Minutes and Hours; both layouts formatted against Go on 8 instants and parsed back (go, arm64, llvm)
- Shipped in: not yet released
- Timing: none

Duration's `hours()`, `minutes()` (whole units plus the rest, Go's sum, to
the bit) and `micros()` are prelude methods; std/time gains `RFC1123Z`,
`DATE_TIME`, `RFC1123Z_LAYOUT` and `DATE_TIME_LAYOUT`. Go's RFC822,
RFC822Z and RFC850 have a two digit year, which std/time's fields do not
write; they are std/timego's constants (Go layouts).

## 2026-11-14: security: days_until, unix and format answer near and past Int's ends (native)

- Kind: security
- Commit: this commit
- Found by: the second reader of std/evidence/time/review.md, after f0454f0a2
- Go reference: Go's arithmetic wraps; its answers are right wherever they fit
- Test: std/native/time_test.xo "answers within a cycle of Int's ends, and years past them, do not fault"
- Timing: a security fix, measured by the std/evidence/time/perf.md run that follows it
- Shipped in: 0.51.1; 0.51.0 and earlier fault on these and wider fields

f0454f0a2 left three faults on fields a JSON body can hold: days_until faulted when its answer was within one 400 year cycle of Int's ends (a negative rest under a product past Int), Civil.unix the same when a positive offset brought the seconds back into range, and Civil.format on a year that normalizes past Int (month 13 of year Int.max). The cycles and the rest now meet in mul_add, which overflows only when the answer does not fit, and format prints a year past Int from its cycles.

## 2026-11-14: security: Date and Civil methods no longer fault on fields far outside the calendar (native)

- Kind: security
- Commit: this commit
- Found by: Xo Lang 3's decision 0616 review of std/time (std/evidence/time/review.md, section 4)
- Go reference: Go's time.Date normalizes any field without a panic (its arithmetic wraps)
- Test: std/native/time_test.xo (200,000 random dates and clock fields against the direct formulas, every combination of the Int range's ends in each field, and hostile parse, duration and zone name texts); golden time_hostile_date on arm64, llvm and go
- Timing: a security fix, measured by the std/evidence/time/perf.md run that follows it
- Shipped in: 0.51.1; 0.51.0 and earlier have the fault

A Date, ClockTime or Civil may hold any fields: a struct literal or a JSON body decoded through derive Json. With a year or another field far outside the calendar's range, Date.weekday, add_days, add_months, days_until and display, and Civil.unix, to_time and format faulted on an intermediate overflow, so a server calling one of them on a decoded value could be stopped by a request. The day number is now split into whole 400 year cycles (146097 days, a whole number of weeks) and a rest before any multiplication: weekday, display, to_time and format answer for every field, and add_days, add_months, days_until and unix fault only when the answer itself does not fit Int. The Go backend, whose int64 arithmetic wrapped to wrong answers for such fields (no fault), uses the same split for these methods (std/rt timecivil.go and timefmt.go); its Civil.format still goes through Go's time.Time, so a year outside about plus or minus 2.9e11 formats wrongly there (a known issue, std/evidence/time/review.md). Golden time_hostile_date: a server decoding a Date from a JSON body answers 200 for the Int range's ends on every backend (0.51.0's native backends answered 500).

## 2026-11-14: perf: a zone's abbreviation is written into the formatted text without making a Str (native)

- Kind: perf
- Commit: this commit
- Found by: the std/time speed work of decision 0616 (XO_PROF of bench/perf/time format at 85d121b31: tzrules.name_at's rs_push_word, the Str's allocation and its drop about 8%)
- Go reference: time.appendFormat appends the zone's name to the buffer
- Test: std/native/llrt/tzrules_test.xo (write_name writes what name gives for every zone name of 17 zones at their transitions, and UTC for position -1); std/native/time and std/time tests on arm64 and llvm; TestStdCorpora time, timefuzz and timego on go, arm64 and llvm
- Timing: --ab on linux/arm64 host 1, 9 rounds: bench/perf/time format 0.855 (36.52 to 31.23 ms, n=6), format_layout 0.85 (26.84 to 22.81 ms, n=6)
- Shipped in: not yet released

`{zone}` of a zone with rules built the abbreviation as a new Str from the rules' words (tzrules.name) and appended it; tzrules.write_name now writes the word holding a name of up to 8 bytes into the output in one store.

## 2026-11-14: perf: month and weekday names are written with one store (native)

- Kind: perf
- Commit: this commit
- Found by: the std/time speed work of decision 0616 (std/evidence/time/perf.md at 85d121b31: time/format 1.087 of Go; XO_PROF: put_name's slice and append 19% of bench/perf/time format)
- Go reference: time.appendFormat appends the name's bytes
- Test: std/native/time and std/time tests on arm64 and llvm; TestStdCorpora time, timefuzz and timego on go, arm64 and llvm
- Timing: --ab on linux/arm64 host 1, 9 rounds: bench/perf/time format 0.982 (37.85 to 37.15 ms, n=9), format_layout 0.972 (28.8 to 27.99 ms, n=6)
- Shipped in: not yet released

put_name sliced the three letter name out of its table and appended the slice; it now loads the three bytes and writes them in one little endian store.

## 2026-11-14: perf: a field ending a format layout is recognized from one word load (native)

- Kind: perf
- Commit: this commit
- Found by: the std/time speed work of decision 0616 (std/evidence/time/perf.md at da2ba49a9: time/format 1.117 of Go; XO_PROF: field_code_b's string compare 17% of bench/perf/time format)
- Go reference: time.nextStdChunk (a layout's elements recognized by a switch on their bytes)
- Test: std/native/time_test.xo (field_word_fast against field_scan for every field it knows at the end of a layout after 0 to 9 bytes, and near misses there); TestStdCorpora time, timefuzz and timego on go, arm64 and llvm
- Timing: --ab on linux/arm64 host 1, 9 rounds: bench/perf/time format 0.963 (38.28 to 36.87 ms, n=9)
- Shipped in: not yet released

field_fast reads the word after a field's `{`, so it needs 8 bytes after it; a field ending the layout (both bench layouts end with one: `{offset}`, `{zone}`) fell back to field_scan's byte scan and name compare on every call. It now takes the word ending at the layout's end, shifted so the bytes past the end are zero.

## 2026-11-14: perf: a fixed zone's abbreviation borrows the zone, and instant makes its error text only on an error (native)

- Kind: perf
- Commit: this commit
- Found by: the std/timego parse profile (std/changes/timego.md, the same day): abbr_at moved a fixed zone's label out, so every caller of Zone.abbreviation_at owned its zone
- Go reference: time.Location's lookup returns its zone's name without copying it
- Test: std/native/time and std/time tests on arm64 and llvm; TestStdCorpora time and timefuzz on go, arm64 and llvm; the rc stage of `xo dev dump ssa` shows abbr_at and Zone.abbreviation_at borrowing their Zone
- Timing: --ab on linux/arm64 host 1, 9 rounds: bench/perf/time parse_layout 1.019 and civil 0.986 (within noise) for instant's error text; the borrowed zone is part of timego parse's 0.806 (std/changes/timego.md)
- Shipped in: not yet released

time.instant built the civil time and zone text its errors name (seven pads and an interpolation) on every call; it is now made only on an error path.

## 2026-11-13: perf: zones list their rules' transitions until 2038, so lookups binary search (native)

- Kind: perf
- Commit: this commit
- Found by: the std/time speed work of decision 0616 (XO_PROF of bench/perf/time format: tzset 14% for New York)
- Go reference: time.Location.lookup over a zoneinfo file built fat (zic -b fat, the Linux and macOS hosts' files), where tzset runs only past 2037
- Test: std/native/llrt/tzrules_test.xo (17 zones of every rule kind, every hour from 1990 to 2045 and around every transition: the same offset and name with and without the listed transitions); TestStdCorpora time, timefuzz on arm64 and llvm
- Timing: --ab on linux/arm64 host 1, 9 rounds: bench/perf/time format (New York and UTC) 0.767 (50.6 to 38.8 ms, n=9), civil (New York) 0.820 (9.5 to 7.8 ms, n=6)
- Shipped in: not yet released

The program's zone table is slim: its transitions stop where the footer's rules take over (2007 for the United States), so every later lookup ran tzset's year arithmetic. Loading a zone now lists the rules' transitions until 2038 (found with tzset itself, so every time keeps its zone), and lookups binary search them, as Go's do over a fat file.

## 2026-11-13: perf: format reads a text layout's fields a word at a time, and writes short literals as stores (native)

- Kind: perf
- Commit: this commit
- Found by: the std/time speed work of decision 0616 (bench/perf/time against Go: format 1.90, format_layout 1.19 on linux/arm64 host 2)
- Go reference: time.nextStdChunk (a layout's elements recognized by a switch on their bytes, not a scan), appendInt's one store per small number
- Test: std/native/time_test.xo (field_fast against field_scan for every field it knows, at the layout's end, and near misses); TestStdCorpora time and timefuzz on arm64 and llvm
- Timing: bench/perf/time format --ab on linux/arm64 host 1, 9 rounds: field_fast 0.805 (70.0 to 56.4 ms, n=6), then the literal stores 0.880 (56.1 to 49.3 ms, n=6) and on format_layout 0.938 (44.8 to 42.0 ms, n=6). A word load for a field among the layout's last 8 bytes measured within noise (1.019) and was left out
- Shipped in: not yet released

`time.format` with a layout text recognized each `{field}` by scanning to its `}` and comparing the name; the common fields (and their `short`, `name`, `1` and `compact` forms) are now matched by comparing one or two little endian words of the layout, with the scan kept for anything else. A one or two byte literal between fields (`-`, `:`, `, `) is written as one store on both the text and the Layout paths, not as a slice of the layout. Output unchanged.

## 2026-11-13: fix: a duration of 20 or more digits past the range is an error, not a wrapped value (native)

- Kind: fix
- Commit: this commit
- Found by: the json fuzz of decision 0616 (jsonfuzz seed 325, case 615000: `"92233720368547758097ns"` decoded to 17 ns)
- Go reference: time.ParseDuration (go1.27.4): "time: invalid duration"
- Affected: Xo 0.50.1 and earlier, native backends: Duration.parse and everything that reads a duration's text (json Duration fields, flags, config)
- Test: std/native/llrt/text_test.xo, 16 long durations with go1.27.4's results (3 fail without the change)
- Timing: none (the check is on the path for 19 or more digits only)
- Shipped in: not yet released

The integer part's slow path for 19 or more digits checked the range before each digit but not after it, so a sum that wrapped past -2^63 went on with the next digit and could wrap back into range: 92233720368547758097 (5 times 2^64, plus 17) parsed as 17. A wrapped sum now ends the parse with the error.

## 2026-11-13: perf: civil dates from days with Neri and Schneider's method

- Kind: perf
- Commit: this push
- Found by: xo prof of bench/perf/time format (date_of 20% flat)
- Go reference: time/time.go absDays.date (go1.26: the Neri and Schneider algorithm)
- Test: std/native/time_test.xo checks every day from -106751 to 106750 against the old method; corpora time, timego, timeformat
- Timing: bench/perf/time format_layout on linux/arm64 host 1, --ab against the parent (3 rounds): 0.941 (0.932 to 0.967; 48.3 to 45.5 ms)
- Shipped in: not yet released

date_of turned a day count into a year, month and day with the 400, 100 and 4 year cycle divisions; it now uses Go's absDays.date (one multiply and shift chain over a shifted day count), with the old method kept for days outside its range.

## 2026-11-13: perf: Layout.parse reads the RFC 3339 seconds layout without walking it

- Kind: perf
- Commit: this push
- Found by: xo prof of bench/perf/time parse_layout
- Go reference: time/format.go parseRFC3339 (Go's Parse takes it for RFC3339 and RFC3339Nano)
- Test: std/native/time_test.xo: 21 texts in 2 zones against time.parse (the general path); corpora time, timego, timeformat
- Timing: bench/perf/time parse_layout on linux/arm64 host 1, --ab against the parent (3 rounds): 0.601 (0.593 to 0.631; 34.0 to 20.4 ms)
- Shipped in: not yet released

A Layout whose text is the ISO layout now goes to the fixed-position reader that time.parse already used for that layout, as Go's Parse does for RFC 3339; other layouts are unchanged.

## 2026-11-11: feature: parse_civil, Civil.format, Civil.unix, Civil.to_time (years outside 1677 to 2262)

- Kind: feature
- Commit: this push
- Found by: the lead (BigQuery TIMESTAMP, ASN.1, YAML and mail years 0001 to 9999 hit "out of range"), decision 0614 (owner: option b)
- Go reference: time.Parse and Time.Format for years 1 to 9999 (go1.26.1)
- Test: golden time_civil_wide (go, arm64, llvm; values checked against Go's time.Parse)
- Timing: none on the existing paths (format and parse of a Time keep their code; the split adds one call)
- Shipped in: not yet released

`Time` is unchanged. `parse_civil` reads what `parse` reads, for any year, into a `Civil`; `Civil.format` writes any
year; `unix()` and `to_time()` give the instant.

## 2026-11-08: perf: read_fixed compares the first byte, then the name as one slice

- Kind: perf
- Commit: this push
- Found by: xo prof of bench/perf/time parse_long (read_fixed 24% flat)
- Go reference: time/format.go lookup (Go compares names with a prefix test on the whole string, not byte by byte)
- Test: internal/stdtest corpora time, timego, timeformat (arm64, LLVM, Go backend); bench/perf/time parse_long output unchanged
- Timing: bench/perf/time parse_long (new workload: weekday, month and zone names) on linux/arm64 host 1, --ab against the parent (6 rounds, stopped early): 0.957 (0.951 to 0.97)
- Shipped in: not yet released

`read_fixed` (std/native/time.xo) matched a month, weekday or zone name against the packed names one byte at a time with index arithmetic per byte; it now skips a name whose first byte differs and compares the rest as one slice. Results are unchanged.

## 2026-11-08: perf: time's put_num writes two and four digit fields in one store

- Kind: perf
- Commit: this push
- Found by: xo prof of bench/perf/time (put_num 33% of format_layout)
- Go reference: time/format.go appendInt (Go writes the digits into the buffer directly)
- Test: internal/stdtest corpora time, timego, timeformat (arm64, LLVM, Go backend; all pass); bench/perf/time output unchanged
- Timing: bench/perf/time on linux/arm64 host 1, --ab against the parent (6 rounds, stopped early): format_layout 0.899 (0.874 to 0.917), format 0.927 (0.912 to 0.94)
- Shipped in: not yet released

`put_num` (std/native/time.xo) wrote a zero padded field of width 2 or 4 by slicing a digit table and `write_str`; it now computes the ASCII digits of a value in range and writes them with one `write_le`. Other widths and out of range values keep the earlier path.

## 2026-11-08: perf: time.format and time.parse write and read the RFC 3339 layout in one pass

- Kind: perf
- Commit: this push
- Found by: lead's queue (std timing rows against Go)
- Go reference: time.Time.AppendFormat and time.Parse's RFC 3339 fast paths (format_rfc3339.go, parseRFC3339; go1.26.1)
- Test: testdata/corpus/time and the std/native/time_test.xo cases (unchanged, all pass); bench/perf/time output unchanged
- Timing: bench/perf/time on linux/arm64 host 1, --ab against main (7 rounds): format 0.785 (0.767 to 0.802), format_layout 0.964 (0.936 to 0.977), parse 0.367 (0.359 to 0.374)
- Shipped in: not yet released

`time.format` of the layout `{year}-{month}-{day}T{hour}:{minute}:{second}{offset}` writes the 20 to 25 bytes directly instead of scanning the layout text, `time.parse` of the common RFC 3339 texts reads them in place and sends any other text to the general reader, and `read_digits` runs over a local index. Output is unchanged on every input.

## 2026-11-06: feature: Time.rfc3339_offset keeps the offset parse_rfc3339 drops

- Kind: feature
- Commit: this commit
- Found by: aws-19: azcore re-parses the offset of an RFC 3339 text by hand, since a `Time` is an instant and `parse_rfc3339` loses `+01:00`
- Go reference: time.Parse(time.RFC3339Nano, s) then Time.Zone() (go1.26.1)
- Test: testdata/corpus/time "Time.rfc3339_offset is the offset Go's time.Parse reads from an RFC 3339 text" (Go's offsets of 12 valid texts, 7 refused)
- Shipped in: not yet released

`Time.rfc3339_offset(s)` is the offset the text carries as a `Duration` (`Z`, `+00:00` and `-00:00` are zero), or `None` exactly when `Time.parse_rfc3339(s)` is. With the instant from `parse_rfc3339`, a caller can format the text back in its own offset with `time.fixed`.

## 2026-11-06: behavior: time.parse no longer checks the weekday against the date

- Kind: behavior
- Commit: this push
- Found by: aws-19: azcore parses HTTP dates whose weekday Go's time.Parse ignores, and time.parse refused the ones that disagree with the date
- Go reference: time.Parse (format.go go1.26.1): the weekday name is read and not validated
- Test: std/native/time_test.xo "parse reads a weekday without checking it against the date, as Go's time.Parse" (Wed 2006-01-02, a Monday, parses; an unknown name is still a ParseErr)

`time.parse` and a layout's `parse` read a `{weekday}` field and no longer return a ParseErr when it names another day than the date does (`weekday Wednesday does not match 2006-01-02, a Monday`); a text that is not a weekday name is still refused. Both native parsers and the Go backend changed; the spec's parsing rule says so.

## 2026-11-06: docs: {frac} and {frac:N} carry their leading dot

- Kind: docs
- Commit: this commit
- Found by: aws-19 (azfile SAS port, feedback 5f3c3e5), who wrote `.${frac}` and got `..1234567`
- Go reference: none (Xo layouts)
- Test: none (doc comment and spec field list only; behavior unchanged)
- Shipped in: not yet released

## 2026-11-03: perf: parse keeps a field's argument as an integer code and the literal as a layout range

- Kind: perf
- Commit: this commit
- Found by: the Mac XO_PROF of bench/perf/time parse (6M parses): `drop Str` 13 percent, `field_code_b` 11, `field_ok` 3 beside `parse_stream`'s own 56
- Go reference: time/format.go parse
- Test: the time corpus (arm64, Go backend), bin/xo test --std-module=time
- Timing: host 2 A/B in bench/results/std-twin-time-2026-11-03.md (parse 0.815 of before, host 2)
- Shipped in: not yet released

`parse_stream` no longer copies a `Str` for each literal run and field argument: the argument is a code (`arg_code`: 0 none, 1 to 9, 20 short, 21 name, 22 compact) and a literal is a range of the layout. Same results and error texts.

## 2026-11-03: perf: format scans each field once and appends two digits and names in one call

- Kind: perf
- Commit: this commit
- Found by: the host 1 profile of bench/perf/time format (3.70 of Go): `format_stream` 38 percent self, `obj_rs_push_byte` 10, `field_code_b` 7, `item_mode` 7, `put_name` 6
- Go reference: time/format.go nextStdChunk (one switch on the first byte)
- Test: the time corpus (arm64, LLVM, Go backend), twincheck bench/perf/time
- Timing: Mac iteration (not evidence): format/Go 2.57 to 2.13; host row follows

`field_scan` reads a `{name:arg}` field in one pass and returns its code, mode and end packed in an Int (the no-argument fields decided on the name alone), replacing the colon search, `arg_literal`, `field_ok` and `item_mode` calls per field per `format`. Two digit numbers and month and weekday names are appended with one `write_str` of a table slice instead of two or three `write_byte` calls.

## 2026-11-03: perf: parse reads the layout as it parses

- Kind: perf
- Commit: this commit
- Found by: bench/perf/time parse 4.7 of Go's wall on host 1 (std-twin-rows2-2026-11-03.md)
- Go reference: time/format.go parse (one loop over the layout)
- Test: the time corpus (arm64, LLVM, Go backend), twincheck bench/perf/time
- Timing: Mac iteration (not evidence): parse 100 to 86 ms (Go 35), parse_layout unchanged at 50; host row follows in std-twin-time-2026-11-03.md

`time.parse` with a layout text no longer builds a list of items: `parse_stream` reads a literal run and the field after it from the layout as it parses. A malformed layout is not reported by it; `parse` then checks `layout_simple` and, if the layout is not simple, runs the list form so the fault text is unchanged. A parse error on a simple layout is the input's and is returned as is.

## 2026-11-03: perf: format scans the layout once and writes each field as it is read

- Kind: perf
- Commit: this commit
- Found by: bench/perf/time format 5.4 of Go's wall on host 1 (std-twin-rows2-2026-11-03.md); the Mac profile put `layout_items` at 49 percent
- Go reference: time/format.go appendFormat (one pass over the layout, the date fields computed once)
- Test: the time corpus (arm64, LLVM, Go backend), twincheck bench/perf/time
- Timing: Mac iteration (not evidence): format 189 to 145 ms (Go 53), format_layout unchanged at 69; host row follows in std-twin-time-2026-11-03.md

`time.format` with a layout text no longer builds a list of items: `format_stream` computes the instant's fields once and, reading the layout, writes literals and fields into one BytesBuilder through the same field switch as `format_items` (kept for `Layout.format`). A layout that is not well formed (unmatched brace, unknown field, bad argument, `{hour12}` without `{ampm}`) falls back to `layout_items`, so the fault text is unchanged. A per-item function with the fields in a struct was tried first and made the const Layout path slower.

## 2026-11-03: perf: a layout string is parsed with fewer allocations

- Kind: perf
- Commit: this commit
- Found by: bench/perf/time (new twin): format 7.0 and parse 6.1 of Go's wall with string layouts; layout_items 51% of the format profile
- Go reference: time format.go (go1.26.1)
- Test: bench/perf/time (twincheck), `xo test --std-module=time`, internal/stdtest corpus time

`layout_items` keeps the literal before a field as a view of the layout where it is the only one, and sizes
its item list once. Xo / Go wall with string layouts: format 7.0 to 5.4, parse 6.1 to 4.7; with `time.Layout`
consts (decision 0332) format is 2.03 and parse 1.90. Prefer a const Layout in hot code.

## 2026-10-30: perf: a duration's sign byte is read once (Duration.parse)

- Kind: perf
- Commit: this commit
- Found by: native parse_duration's code against LLVM's (bench/perf/text dur_parse): the sign's byte was loaded three times
- Go reference: time/format.go ParseDuration (go1.26.1), which reads `c := s[0]` once; unchanged semantics
- Test: duration_parse_edges, parse_edge_scalars and load_ranges on arm64 and LLVM with Go parity; std time tests

The native backend reuses a load only into a block of one predecessor,
so the third read, after `c == 45 || c == 43` joined, was a third ldrb;
the source now reads the byte into a local as Go does. With the compiler
change in the same commit (`c < 9 || c > 13` as one compare),
bench/perf/text dur_parse on arm64 (xo bench --ab n=15): instructions
0.993, wall and cycles within noise.

## 2026-10-30: perf: a duration's fraction digits are read by two loops, not one that tests an overflow flag each digit (Duration.parse, a decoded JSON Duration)

- Kind: perf
- Commit: this commit
- Found by: a CPU profile of bench/perf/text dur_parse, native against LLVM (40 runs merged): the fraction loop tested its overflow flag every digit
- Go reference: time/format.go leadingFraction (go1.26.1), unchanged semantics: the digits after an overflow are read and not accumulated
- Test: duration_parse_edges, parse_edge_scalars, text_table, load_ranges, std_error_display and codex_gaps on arm64; the first four on LLVM with Go parity; stdfuzz -area=time,strconv seeds 1, 7 and 11 at 1500 cases, no divergence

The digits up to an overflow accumulate in one loop, which stops at the
overflow, and a second loop skips the rest. bench/perf/text dur_parse on
arm64 (xo bench --ab n=15): wall 0.95 (0.911 to 0.99), cycles 0.923,
instructions 0.997; against LLVM, instructions 0.986 and cycles 1.081
(1.184 before tw61 to tw64), the checksum unchanged.

## 2026-10-29: feature: truncate and round, ISO weekday numbers, a Ticker

- Kind: feature
- Commit: this commit
- Found by: the 0.35 std survey (rank 17), decision 0414
- Go reference: time.Time.Truncate and Round (time.go, go1.26.1: the duration counted from the zero time, `div`), time.NewTicker and Ticker.Reset (sleep.go, tick.go)
- Test: the golden time_truncate_ticker (60 instants and durations against Go's formula, durations up to 2**50 ns, negative instants, weekday numbers, a ticker on the real clock) on arm64, LLVM, and the Go backend; std/native/time_test.xo (the ticker on the FakeClock: multiples of the period, a slow caller, reset, two waiters get different ticks)

`time.truncate(t, d)` and `time.round(t, d)` follow Go's Truncate and
Round, counting from January 1 of year 1. `Weekday.number()` is ISO 8601
(Monday 1 to Sunday 7) and `time.weekday_from(n)` its inverse. A
`time.Ticker` from `time.ticker(clock, period)` ticks without a task:
`wait()` sleeps to the next tick, a slow caller's missed ticks are dropped
as Go's channel drops them, and each tick reaches one waiter.

## 2026-10-26: fix: the named layouts build on the Go backend (Layout values, RFC3339_LAYOUT, RFC1123_LAYOUT, DATE_LAYOUT, TIME_LAYOUT)

- Kind: fix
- Commit: this commit
- Found by: a Go backend program using `time.DATE_LAYOUT.format(t, time.utc())` failed to build with `main.xo:5:15: undefined: rt.Time_DATE_LAYOUT` (the arm64 and LLVM backends were right; reported by DS-2, 2026-10-26)
- Go reference: n/a (std/rt's Go port of std/time.xo; the Go backend reads a std constant as a value)
- Test: the golden time_named_layouts (the four layouts format, display and parse) on the Go backend through TestGoldenGoParity, and the same golden on arm64 and LLVM, whose want.txt is the arm64 output

`std/rt/timefmt.go` now declares the four constants that `std/time.xo`
defines as lazy constants (decision 0332): `var Time_DATE_LAYOUT =
Time_layout(nil, Time_DATE)` and its three siblings, parsed once when the
package loads instead of at the first read, which is the same thing since
the parse is pure. There was no declaration at all, so every read of one
of the four was a Go compile error.

## 2026-10-26: perf: the arithmetic of a duration's text that its own tests guard is not checked a second time (Duration.parse, a decoded JSON Duration)

- Kind: perf
- Commit: this commit
- Found by: the arm64 assembly of `text.parse_duration` against LLVM's on bench/perf/text dur_parse (7 checked operations the guards before them already rule out: `nv * unit`, `nv - x`, `nd + nv`, the two guard expressions `MIN_INT + x` and `MIN_INT - nv`, `n - i`, `i + 1` and `i + 2` in unit_of, and `byte - 48`)
- Go reference: time/format.go ParseDuration (go1.26.1), unchanged semantics
- Test: duration_parse_edges, parse_edge_scalars, text_table, std_error_display, codex_gaps and the other time goldens on arm64 (10 of 10); stdfuzz -area=time,strconv seeds 1, 7 and 11 at 1500 lines per backend, no divergence

Each is `wrapping_*` now with the guard named in a comment: `nv >= -unit_limit(unit)`
bounds the product, `nv >= MIN_INT + x` (x >= 0) the difference, `nd >= MIN_INT - nv`
(nv <= 0) the sum. bench/perf/text dur_parse, instructions on arm64: 3.255 G to
3.166 G (0.973; LLVM 3.016 G, so 1.079 of LLVM's before, 1.050 after), the checksum
unchanged.

## 2026-10-25: perf: a duration's text is read with unchecked byte reads (Duration.parse, a decoded JSON Duration)

- Kind: perf
- Commit: this commit
- Found by: the asm diff of text.parse_duration against LLVM on bench/perf/text dur_parse (a bounds check at each `b[i]` under `i < n`, n at most the length by space_start's contract, which the native range pass cannot relate)
- Go reference: time/format.go ParseDuration (go1.26.1), unchanged semantics
- Test: duration_parse_edges, parse_edge_scalars, text_table, std_error_display and codex_gaps on arm64; stdfuzz -area=time,strconv seeds 1, 7, 11 at 1500 lines per backend, no divergence

The reads of b[0], b[len - 1], the sign, the lone `0`, the number start, the
`.` and unit_of's bytes use raw.byte_at on the bytes' address, as the digit
loops already did: each is under `i < n` with n at most the length. A text
with a space or a non ASCII end byte still trims through strings.space_end and
space_start, whose results stay within [lo, hi]. bench/perf/text dur_parse,
instructions on arm64: 3.449 G to 3.276 G (0.950; LLVM 3.154 G, so 1.039 of
LLVM's, was 1.093), the checksum unchanged.

## 2026-10-25: perf: an RFC 3339 time's fraction and digits are read in single passes (Time.parse_rfc3339, a decoded JSON Time)

- Kind: perf
- Commit: this commit
- Found by: the sampler on bench/perf/text time_parse (XO_PROF=cpu at 1 kHz: text.parse_time_at 24 ms of 286 samples on arm64 and 18 ms of 210 on LLVM, the hottest line text.xo:601, the nine iteration fraction loop with its `i + 1 + k < j` test)
- Go reference: time/format_rfc3339.go parseRFC3339 (go1.26.1), whose fraction it parses and truncates to nanoseconds the same way
- Test: text_test on arm64 and LLVM; TestStdCorpora time and strconv on arm64 and LLVM (13 fraction length rows added at the guard: lengths 0 to 12, all nines at 9 and 10); stdfuzz -area=time (200 lines per backend, no divergence); the wasm goldens sample; the fixed point (bootstrap ok)

A full nine digit fraction now reads its digits with no test a digit, at the
form num2 and num4 take; a shorter one pads with zeros, and digits past the
ninth are dropped, not rounded, as before. The five separators are one xor
test instead of five branches, and the year's four digits are one 32 bit load
and one nibble test (high nibble 3, low nibble at most 9) instead of two num2
calls, four loads. bench/perf/text time_parse against main's std (one xo, A
the parent's std): instructions 0.955 on arm64 (0.948 to 0.964) and 0.976 on
LLVM (0.974 to 0.979), wall within noise on both. A single test a fraction
byte (`d | (9 - d)` sign bit) measured better on arm64 and worse on LLVM than
Go's two compares, so the compares stay.

## 2026-10-24: perf: an RFC 3339 time is parsed with one span check (Time.parse_rfc3339, a decoded JSON Time)

- Kind: perf
- Commit: this commit
- Found by: Xo Lang 1 (the native JSON Time decode at 1.13 times LLVM's instructions: text.parse_time_at was 1,282 instructions to LLVM's 621, with 31 bounds checks and 29 overflow checks)
- Go reference: time/format_rfc3339.go parseRFC3339 (go1.26.1), which reads its bytes unchecked after one length test
- Test: TestStdCorpora time, json, jsondecode, jsonencode (Go's RFC 3339 parse and error rows) on arm64 and LLVM; goldens time_parse_digits, parse_edge_formats, parse_edge_scalars, time_fixed_offsets, json_text, json_value, json_decode_fields, native_json, text_table (arm64, LLVM with Go parity)

The parser checked every byte it read (b[o + k], fourteen of them in the digit
pairs) and every sum and product. It now checks its span once and reads the
bytes through the data address, and the arithmetic its own range checks bound
(digits, a year of 0 to 9999, the fields, the zone, the seconds) wraps
instead of checking. A span outside the Bytes is None (it faulted; no caller
passes one). Quiet `xo bench --ab` (one xo, A the parent's std): a list of 1000
Times decoded 20,000 times, wall 0.746 (0.735 to 0.752), instructions 0.783;
bench/perf/jsontime wall 0.948 (0.936 to 0.956), instructions 0.879. The
LLVM build gains too: native is at 0.984 of its instructions and 1.038 of its
wall time on the first.

## 2026-10-24: behavior: Time.parse_rfc3339 and a Time decoded from JSON refuse a time outside Time's range

- Kind: behavior
- Commit: this commit
- Found by: the parity sweep of the Go backend's lenient parses (owner decision, 2026-10-24; spec gap queued 2026-10-23)
- Go reference: time.Parse then UnixNano (which wraps outside 1677-09-21T00:12:43.145224192Z to 2262-04-11T23:47:16.854775807Z)
- Test: golden time_parse_digits (13 texts at and one past either end of the range, and far outside it: years 0001, 1500, 2300 and 9999)

`Time.parse_rfc3339` returned `Some` of a wrapped nanosecond count for a time
outside the 64-bit range of `Time` (2300-01-01 came back as a time in the
1700s), and std/json decoded it the same way. Both now answer `None` and the
decode error "expected RFC 3339 time string", as for any text that is not a
time; the range's two ends, to the nanosecond, are accepted. The native
backends (std/native/llrt text.xo parse_time) and the Go backend (std/rt
time.go inTimeRange) agree.

## 2026-10-24: perf: Duration.parse's digit loops on the native backends

- Kind: perf
- Commit: this commit
- Found by: Xo Lang 1, a dur_parse loop at 1.24x LLVM's wall time with 1.06x its instructions (quiet --ab, 30 rounds)
- Go reference: time.ParseDuration (unchanged results)
- Test: golden duration_parse_edges (51 texts at the overflow edges: the largest and smallest durations and one past each, long runs of leading zeros, huge fractions, Unicode white space at either end; the same on arm64, LLVM and the Go backend), parse_edge_scalars, parse_edge_formats

std/native/llrt text.xo parse_duration read each digit's byte three times
and checked `nv * 10`, `MIN_INT + c` and `t - c` for overflow, which its
guards already rule out (nv at least -922337203685477580, c 0 to 9, t at
least MIN_INT + c); LLVM's ranges dropped those checks and the native
backends did not. Each byte is read once and the guarded operations wrap.
The white space trim (strings.space_end and space_start, two calls the
native inliner does not take) runs only when the text's first or last
byte is white space or not ASCII. Quiet --ab, 30 rounds, against main: a
loop of 2,000,000 parses wall 0.885 (0.865 to 0.902), instructions 0.874;
bench/perf/text dur_parse wall about 0.93 net of its setup; against LLVM
the loop's wall went from 1.238 to 1.105.

## 2026-10-24: fix: Time.parse_rfc3339 on the native backends refuses what RFC 3339 forbids

- Kind: fix
- Commit: this commit
- Found by: the main check (TestTimeDiff) after the Go backend's parse became strict (9af520838)
- Go reference: time.Parse(time.RFC3339Nano, ...), whose lenient fallback accepts what the RFC forbids
- Test: golden time_parse_digits (Time.parse_rfc3339 beside the JSON decode, six new cases), TestTimeDiff

`Time.parse_rfc3339` on the native backends was written as the union of Go's
parsers (std/native/prelude.xo time_parse_rfc3339): it took a one digit hour
("1994-08-29T2:05:34Z"), a comma fraction, and an offset up to +24:60, while
the JSON decoder of the same type refused them (text.xo parse_time). Both
backends and both entry points now read the one shape: two and four digit
fields, upper case T and Z, a '.' fraction of one or more digits, a Z or
+-HH:MM offset with hours to 23 and minutes to 59.

## 2026-10-24: fix: the Go backend refuses an RFC 3339 time the spec does not allow

- Kind: fix
- Commit: this commit
- Found by: Xo Lang 1's time_parse_digits golden (ad8786870): the Go backend took a one digit hour
- Go reference: time.Parse(time.RFC3339Nano, ...) (its lenient fallback accepts what RFC 3339 forbids)
- Test: golden time_parse_digits (arm64, LLVM, Go parity), eleven new cases

`Time.parse_rfc3339` and a `Time` decoded from JSON on the Go backend (std/rt
time.go parseRFC3339) called time.Parse, which after its strict RFC 3339
parser refuses falls back to a lenient layout parse: it accepted
"2026-10-24T0:02:03Z" (a one digit hour, minute, second, month or day), a
lower case t or z, and a comma fraction. The native backends refuse those
(text.xo parse_time: fixed two and four digit fields, T, a '.' fraction, Z or
+-HH:MM). The Go backend now checks the same shape first, then lets time.Parse
check the ranges.

## 2026-10-23: perf: the monotonic clock on macOS is CLOCK_UPTIME_RAW, as Go's nanotime

- Kind: perf
- Commit: this commit
- Found by: macOS `sample` of bench/perf/conc rwmutex (clock reads were most of the running samples), Xo Lang 3
- Go reference: runtime nanotime on darwin (mach_absolute_time)
- Test: xo bench --ab (bench/results/mono-clock-2026-10-23.md)

On macOS `mono_ns` (the scheduler's stamps, timers, budgets, and the monotonic
reading of `Time`) read CLOCK_MONOTONIC, which goes through gettimeofday and
costs several times a CLOCK_UPTIME_RAW read (one commpage read). It now reads
CLOCK_UPTIME_RAW, as Go does. Behavior change: the clock stops while the Mac
sleeps, so a duration measured across a system sleep no longer includes it
(spec/std.md makes no promise either way; Linux and Windows are unchanged).

## 2026-10-22: fix: Earlier and Later in a daylight saving gap were swapped

- Kind: fix
- Commit: 86e417086
- Found by: a field report (02:30 on 2026-03-08 in New York gave Earlier 03:30 EDT and Later 01:30 EST, so Earlier was after Later)
- Go reference: none (Go's time.Date picks one instant and documents no choice); Temporal's `disambiguation: "earlier"` and `"later"`
- Test: internal/gen/testdata/golden/time_civil ("order": gaps and overlaps in New York, Berlin, Sydney and Lord Howe's 30 minute change, Earlier never after Later, and the distance between the two), internal/llvm/testdata/golden/tz_table (arm64, LLVM, and the Go backend agree)

`instant` with `Ambiguity.Earlier` in a spring forward gap used the offset
before the change, which gives the later instant, and `Later` the offset after
it. The overlap case was right. Both now give the earlier and the later
instant: 02:30 on 2026-03-08 in New York is 01:30 EST with `Earlier` and 03:30
EDT with `Later`; in Lord Howe's gap (02:00 to 02:30) 02:15 is 01:45 and 02:45.
spec/std.md 13.2 said the offset before and after the change (Python's `fold`),
which is the reverse of the names; it now says the earlier and the later
instant. A program that relied on the old gap result swaps the two arguments.
The native `civil_instant` and the Go backend's `civilInstant` changed alike.

## 2026-10-22: perf: format looks the zone up once

- Kind: perf
- Commit: fdc3297ca
- Found by: the std Go ranking (Layout.format 1.7x Go's time.Format), XO_PROF=cpu
- Go reference: time.Format
- Test: std module tests native/time (arm64, llvm); goldens time_format, time_zones

`Layout.format` and `format` called the zone twice per call that printed a zone
name (the offset, then the abbreviation, each walking the footer rule with
`tzset`). A new `tz.lookup` returns the offset and the name's position in one
walk and `{zone}` builds the string only when printed. Number fields of width
2 and 4 write their digits without the division loop, and the output buffer
starts with room for a typical result. Same output. 300,000 ISO in UTC and
300,000 long layouts in America/New_York: 1,707 M to 1,467 M instructions
(native arm64; `xo bench --ab` wall 0.798, instructions 0.859); Go's
`time.Format` on the same loop: 983 M, so 1.74x to 1.49x Go.
bench/results/time-format-2026-10-22.md.

## 2026-10-22: perf: parse no longer builds strings it does not use

- Kind: perf
- Commit: 6235fe89d
- Found by: the std Go ranking (Layout.parse 3.4x Go's time.Parse), XO_PROF=cpu
- Go reference: time.Parse
- Test: std module tests native/time (arm64); goldens time_format, time_zones

`parse` and `Layout.parse` built the error-text date (`when`, six `pad` calls)
on every successful call, named each number field with a string it then
matched on, built a name list for every month and weekday name, and sliced the
text for each literal. The date text is built only in the error paths, number
fields carry an integer, short month and weekday names compare three bytes
against one packed string, and literals compare bytes in place. Same results
and error texts. 300,000 ISO and 300,000 long layout parses: 3,605 M to 1,622 M
instructions (native arm64; `xo bench --ab` wall 0.409, instructions 0.450);
the same program against Go's `time.Parse`: 1,290 M, so 2.8x to 1.26x Go.
bench/results/time-parse-2026-10-22.md.

## 2026-10-22: guidance: std formats with a lazy const Layout, not the layout text

- Kind: perf
- Commit: 8ddf1bbe0
- Found by: bench/results/time-format-cache-variants-2026-10-22.md (ADR 0332's two estimates, measured)
- Go reference: none
- Test: none (std's own callers: native/http.xo HTTP_DATE_LAYOUT, native/mail.xo DATE_LAYOUT)

`time.format(t, z, text)` and `time.parse` parse the layout text on every call
(5,344 M instructions for 600,000 formats). A Mutex held Map from text to
Layout costs 1,995 M (`xo bench --ab` 0.373x instructions) and a lazy
`const L: time.Layout = time.layout(text)` 1,710 M (a further 0.856x
instructions, 0.822x wall); Go's time.Format is 983 M. The const is the
shipped choice: std callers with a fixed layout (the HTTP date) use one.

## 2026-10-22: perf: format writes digits into one byte buffer

- Kind: perf
- Commit: da2bdc4c9
- Found by: the mail Date header measurement (a Layout formatter was 13% slower than a hand written one), Xo Lead
- Go reference: time.Time.appendFormat (appendInt, appendNano)
- Test: std module tests native/time ("every format field and argument form"; 2,625 layout, zone and time combinations agreed with the old text)

`Layout.format` and `time.format` build the text in a byte buffer with the
digits written straight in (no `"${n}"` strings, no padding by
concatenation, no name lists built per call), and each item carries its
argument as a number instead of comparing it. Same text. 600,000 formats
of a Layout: 2,390 M to 1,637 M instructions (-31.5%, native arm64; Go's
955 M, so 2.5x to 1.7x Go); the Str layout form 6,232 M to 5,626 M (it
parses the layout on every call). bench/results/time-format-bytes-2026-10-22.md.

## 2026-10-22: feature: time.Layout, a layout parsed once

- Kind: feature
- Commit: 3d8c505f0
- Found by: bench/results/time-layout-parse-cost-2026-10-21.md
- Test: std module tests native/time ("a Layout formats and parses as its text")

`time.layout(text)` returns a `Layout` (faults on a bad layout; a constant
layout is checked at compile time), `Layout.format(t, z)` and
`Layout.parse(s, z)` give the results of `format` and `parse` with that text,
and `RFC3339_LAYOUT`, `RFC1123_LAYOUT`, `DATE_LAYOUT` and `TIME_LAYOUT` are the
named layouts. Held in a `const` (decision 0332) the layout is parsed once per
process on first use. std/http keeps its literal layout until a seed has
decision 0332 (the compiler's own build imports it).
The Str functions are unchanged. 600,000 formats: 6,202 M to 2,375 M
instructions (native arm64; Go's time.Format 955 M, so 6.5x to 2.5x Go);
600,000 parses: 3,291 M to 1,586 M (Go 471 M, 7.0x to 3.4x). The Go backend
gains little (5,666 M to 5,522 M format). `RFC1123_LAYOUT` prints the zone as
UTC (the `{zone}` field), unlike Go's abbreviation; HTTP dates keep a literal
GMT layout.

## 2026-10-21: perf: layout fields recognized in bytes

- Kind: perf
- Commit: (filled in after the push)
- Found by: bench/results/regexp-time-csv-vs-go-2026-10-21.md
- Test: std module tests native/time on arm64 and LLVM

A layout field and its argument are recognized by comparing the layout's bytes
(no Str per field name), and `format` builds its text in one StrBuilder.
300,000 x 2 formats 7,390 M to 6,206 M instructions, 300,000 parses 3,768 M to
3,300 M. Results and error texts are the same.

## 2026-10-21: perf: layout items carry an integer field code

- Kind: perf
- Commit: (filled in after the push)
- Found by: XO_PROF=cpu (bench/results/regexp-time-csv-vs-go-2026-10-21.md)
- Test: std module tests native/time on arm64 and LLVM

`format` and `parse` switch on an integer code per layout item instead of
comparing field names. 300,000 x 2 formats 9,612 M to 7,390 M instructions,
300,000 parses 4,824 M to 3,768 M. Results and error texts are the same.

## 2026-10-21: perf: layout fields validated without a list

- Kind: perf
- Commit: (filled in after the push)
- Found by: XO_PROF=cpu (bench/results/regexp-time-csv-vs-go-2026-10-21.md)
- Test: std module tests native/time on arm64 and LLVM

A layout field is checked without building its argument list; the list is
built only for the error text. 300,000 formats: 9,612 M to 8,725 M
instructions; parses 4,824 M to 4,382 M. Results and error texts are the same.

## 2026-10-21: fix: the sign of an offset under a minute

- Kind: fix
- Commit: dd2e401a
- Found by: differential test against Go
- Go reference: time.Time.Format's zone offset (format.go, go1.26.1)
- Test: std/native/time_test.xo (1,200 random instants in fixed zones, both layouts covering every field, against Go's Format); internal/llvm/testdata/golden/time_fixed_offsets (arm64, LLVM, and the Go backend agree)

`{offset}` and `{offset:compact}` of a zone whose offset is negative but
under a minute (-59s) showed `-00:00`; Go takes the sign of the offset in
whole minutes and shows `+00:00`. Native and the Go backend's formatter
both had it. Everything else matched Go on all 1,200 instants.
