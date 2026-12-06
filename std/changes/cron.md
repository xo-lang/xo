# std/cron changes

## 2026-12-05: perf: next's minute and second loops read one field a step (task #1557)

- Kind: perf
- Commit: this push
- Found by: task #1557 (perf-gaps-2026-12-05.md: bench/perf/cron every5 1.22 of Go on linux/arm64 host 1)
- Go reference: github.com/robfig/cron/v3 v3.0.1 Next (spec.go): the same steps, t.Minute() and t.Second() as remainders
- Test: internal/arm64 TestCronEvery5Cost (1,712,412,607 instructions with the base xo, over its 1,200M ceiling; passes after); std/cron_test.xo "next reads the minute and second in a zone whose offset is not whole minutes" (Africa/Monrovia, -0:44:30 before 1972) and the robfig reference property, passing
- Timing: ab-host on host 1, bench/perf/cron every5 3: wall 0.401 (0.395 to 0.409); callgrind 2,985M to 949M instructions
- Shipped in: not yet released

Each step of the minute and second loops reads its field from t plus the
zone's offset at t, where it built a whole civil date: a schedule firing on
the minute stepped 59 seconds a call through it.

## 2026-12-04: test: a Go-reference property of ParseStandard and Next (task #1394)

- Kind: test
- Commit: this commit
- Found by: task #1394 (the std test gaps: the corpus carries robfig's seeded answers but no property test asks the reference live)
- Go reference: github.com/robfig/cron/v3 v3.0.1 ParseStandard (parser.go) and Next (spec.go), the version the module follows (decision 0474)
- Test: std/cron_test.xo "std/cron parses and computes Next as robfig/cron v3.0.1": internal/goref/cron answers robfig for generated specs (TZ= or CRON_TZ= prefix, five fields from every form, descriptors, malformed specs) and a generated start, the module answers its own parse and next 5 fire times; 5000 cases on each of seeds 1 to 4
- Shipped in: not yet released
- Timing: none

Each spec carries a zone prefix because ParseStandard reads time.Local when
there is none and `parse` reads its zone argument; with the prefix both load
the same zone. The reference answers "err" or the next five fire times in
unix seconds, "none" where Next finds none in its five years.

## 2026-12-04: test: a stepped day field is restricted, as in robfig/cron v3 (task #1288)

- Kind: test
- Commit: this push
- Found by: ask #654 (ds-1, task #1279): robfig v1.2.0's TestActivation expects `0 * * */10 * Sun` not to fire on Sunday 2012-07-15; std/cron fires. std/cron follows v3.0.1 (decision 0474), where a step over 1 clears starBit (parser.go getRange, issue #70) and that row expects a firing, so the behavior is kept
- Go reference: robfig/cron v3.0.1 spec_test.go TestActivation (Copyright 2012 Rob Figueiredo, MIT)
- Test: std/cron_test.xo: v3's `*/10 * Sun` row, plus a day 11 Wednesday and a day 8 Sunday (either matches) and a day 12 Thursday (neither); the doc comment says which fields count as starred
- Shipped in: not yet released
- Timing: none

## 2026-12-04: test: robfig/cron's parser and activation tables ported (task #1279)

- Kind: test
- Commit: this push
- Found by: task #1279 (std test gaps, DeepSeek trial)
- Go reference: robfig/cron v1.2.0's parser_test.go and spec_test.go (Copyright 2016 Rob Figueiredo, MIT)
- Test: std/cron_test.xo: the Parse and ParseStandard tables (descriptors, `@every`, malformed specs) and TestActivation's firings; 6 tests pass on arm64 and llvm
- Shipped in: not yet released
- Timing: none

One TestActivation row is left out and filed as a bug (ask #654): a stepped day field (`*/10`) is not treated as starred; robfig keeps the star bit for `*/n`, so with a restricted day of week both fields must match.

## 2026-11-24: fix: `TZ=` with an empty name is UTC, and an unknown zone's text is Go's (b92)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b92 (task #871)
- Go reference: robfig/cron v3.0.1 ParseStandard, which calls go1.26.11 time.LoadLocation
- Test: std/cron module test "a TZ= prefix loads its zone as robfig's time.LoadLocation: empty is UTC, an unknown name unquoted (b92)", failing before
- Shipped in: not yet released

`TZ= 0 3 * * *` (and `CRON_TZ=`) is a schedule in UTC, as robfig's, where
it was refused. An unknown zone reads `provided bad location
Nowhere/City: unknown time zone Nowhere/City`, without the quotes Xo
added. Both `parse` and `Parser.parse`.

## 2026-11-18: fix: a step near Int's largest no longer overflows

- Kind: fix
- Commit: this push
- Found by: TestCronFuzz with the hostile dictionary (task #352)
- Go reference: github.com/robfig/cron/v3 getBits (parser.go), v3.0.1 (Copyright (C) 2012 Rob Figueiredo, MIT license)
- Test: std/cron_test.xo "a step near Int's largest sets the range's first bit only" (failed before)
- Shipped in: not yet released

A field like `1-59/9223372036854775807` faulted with an integer overflow (`1 + 9223372036854775807`). robfig's loop runs in uint64, where the sum cannot wrap; std/cron now ends the loop once the step passes what is left of the range, so the field sets only its first bit, as robfig's.

## 2026-11-16: fix: a field's number is read in Go's strconv.Atoi order

- Kind: fix
- Commit: this push
- Found by: TestCronFuzz seed 8 (task #98 sharded fuzz on host 3)
- Go reference: strconv ParseUint and ParseInt (atoi.go), go1.26 (Copyright 2009 The Go Authors, BSD-style license)
- Test: std/cron_test.xo "a field's number is read as Go's strconv.Atoi" (failed before); TestCronFuzz seeds 8 (5,000 cases), 9 and 10 (arm64)
- Shipped in: not yet released

A field like `9999999999999999999*` gave "value out of range" where Go gives "invalid syntax": Go scans the digits as a uint64 and reports range only once they pass 2^64 - 1, so a later non-digit is a syntax error. Numbers from 9223372036854775800 to 9223372036854775807 were refused as out of range; they are read as Go reads them.

## 2026-11-16: fix: @every duration errors are robfig/cron's (Go's time.ParseDuration text), and no white space around the duration

- Kind: fix
- Commit: this push
- Found by: the new std/cron fuzz harness (decision 0616, internal/stdtest/cronfuzz_test.go with scripts/stdcorpus/cronoracle fuzz, against robfig/cron v3.0.1), task #98
- Go reference: robfig/cron parser.go parseDescriptor: time.ParseDuration(descriptor[len("@every "):]), whose errors are `time: invalid duration "X"`, `time: missing unit in duration "X"`, `time: unknown unit "U" in duration "X"` (time format.go quote: bytes below 0x20 or from 0x80 as \xHH), and which does not trim
- Before: the error carried Xo's Duration.parse text (`invalid duration "1x": expected numbers with units ...`), and `@every  5m` and `@every 5m ` parsed (Duration.parse trims)
- Fix: std/cron checks the duration with Go's grammar first; the cron corpus's ERRS gained seven @every cases (they fail on the old std/cron)
- Shipped in: not yet released

## 2026-11-15: feature: parser with robfig's options: a seconds field, optional fields, descriptors on or off

- Kind: feature
- Commit: this push
- Found by: scripts/stdaudit gaps cron.NewParser, ParseOption, Parser, Second, SecondOptional, WithSeconds and WithParser (decision 0655)
- Go reference: github.com/robfig/cron/v3 v3.0.1 parser.go (NewParser, Parse, normalizeFields) and spec.go (Next's seconds loop) (Copyright (C) 2012 Rob Figueiredo, MIT license)
- Test: corpus cron, 327 schedules over six option sets with Next from seeded starts and 78 error texts, from robfig itself through scripts/stdcorpus/cronoracle (go, arm64, llvm)
- Shipped in: not yet released

`cron.parser(options)` and `Parser.parse`, with `SECOND` to `DESCRIPTOR`; a Schedule now has a seconds field (0 for `parse`'s, as robfig's ParseStandard), and `next` walks seconds as robfig's Next does. `parse` is unchanged.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: internal/stdtest corpus cron on go, arm64 and llvm

std/cron.xo now holds the bodies of std/native/cron.xo (removed), and the Go
backend compiles them from it as its own package, in place of the hand written std/rt/cron.go (removed): the Go
backend now runs the same cron code as the native backends. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-11-03: perf: a schedule skips days that cannot match without a civil conversion

- Kind: perf
- Commit: this commit
- Found by: the std timing rows (std-twin-rows13: monthly_last 3.82 of robfig/cron)
- Go reference: robfig/cron v3.0.1 Schedule.Next (AddDate(0, 0, 1) per day)
- Test: internal/stdtest corpus cron (439 zone cases) on the native and Go backends; bench/perf/cron twincheck
- Timing: monthly_last 0.857 of robfig's wall (was 3.821), every5 0.194, weekday_ny 0.243 on linux/arm64 (bench/results/std-twin-rows17-2026-11-03.md)
- Shipped in: not yet released

`next` steps a day that cannot match by arithmetic when the zone's offset
is the same at the next day's clock, instead of building the civil time
through the zone each day; fire times are unchanged.

## 2026-11-03: feature: std/cron, crontab schedules and their next fire time

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-30 backend survey (std-coverage.md rank 8: cron schedules); decision 0474 (Accepted, owner 2026-11-03)
- Go reference: github.com/robfig/cron/v3 v3.0.1 (parser.go, spec.go, constantdelay.go), MIT license
- Test: internal/stdtest/testdata/corpus/cron (robfig/cron's ParseStandard and Next on 400+ seeded specs in nine zones from ten start times each, DST gaps and overlaps, `@every`, 35 malformed specs) on arm64, LLVM and the Go backend; bench/perf/cron twincheck against robfig itself
- Timing: bench/results/std-twin-rows13-2026-11-03.md: every5 0.19, weekday_ny 0.25, monthly_last 3.82 of Go's wall (not Proven for that schedule; skipping non matching days by arithmetic is next)

`cron.parse`, `Schedule.next`, `Schedule.zone` (spec/std.md 58).
