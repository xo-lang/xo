# std/rate changes

## 2026-12-08: test: the remaining tests cited (task #1781)

- Kind: test
- Commit: this commit
- Why: the 5 x/time/rate tests are cited: std/rate waits take no context and there is no Sometimes helper, nor ReserveN max guard.
- Result: gotestparity -module rate now reports all named (xo symbols results in notes/ds-1/1781-term-base32-rate-split.md).

## 2026-12-05: test: x/time/rate's TestEvery table through stdproven gotests (task #1549)

- Kind: test
- Commit: this commit
- Found by: task #1549 (std test gaps: modules with a pinned Go module whose test tables were not run, notes/xo-lang-2/std-gaps-2026-12-05.md)
- Go reference: golang.org/x/time v0.16.0 rate/rate_test.go TestEvery
- Test: std/evidence/rate/gotests (every: rate.every's float64 bits against Every's); 12 of the table's 13 rows (the one written with a float conversion is skipped), 0 mismatches on arm64 and llvm
- Shipped in: not yet released

rate.every of each TestEvery interval, zero, negative and time.Duration(math.MaxInt64) included, is bit for bit Go's Every.

## 2026-12-04: test: a Go-reference property against golang.org/x/time/rate v0.16.0

- Kind: test
- Commit: this commit
- Found by: goref-gaps.md rank 22 (task #1390)
- Go reference: golang.org/x/time/rate v0.16.0 (TokensAt, AllowN, ReserveN, DelayFrom, CancelAt, SetLimitAt, SetBurstAt), internal/goref/rate
- Test: std/rate_test.xo "a drawn limit, burst and operation sequence gets x/time/rate's answers", `xo test --fuzz --ref --cases=5000` seeds 1 to 4
- Shipped in: not yet released

The property test draws a limit (INF, zero, an interval's rate, finite,
tiny and huge rates), a burst (0 to 10, or a hostile Int), and up to 41
operations on the fake clock (time moves, tokens, AllowN, ReserveN,
reservation delays and cancels, SetLimit and SetBurst), and asks the Go
reference program for the answers of the same operations at explicit
times; the module must give the same. It reuses std/rate_test.xo's
replay_ops and internal/stdtest/ratefuzz_test.go's operation form. Tests
only: no API or behavior change.

## 2026-12-04: test: the limiter tables from x/time/rate's rate_test.go

- Kind: test
- Commit: this commit
- Found by: task #1298 (the Sometimes examples and the fuzz replay were the only tests)
- Go reference: golang.org/x/time/rate v0.16.0 rate_test.go TestEvery, TestLimit, TestLimiterBurst1, TestLimiterBurst3, TestLimiterJumpBackwards, TestSimpleReserve, TestMix, TestReserveSetLimit, TestZeroLimit, TestSetAfterZeroLimit, TestTinyLimit (BSD)
- Test: std/rate_test.xo "as x/time/rate ..." (9 tests)
- Shipped in: not yet released

On the fake clock: Every's interval-to-limit table, bursts of one and three refilling a
token each 100ms, a clock set back keeping its tokens, reservation act times, reservations
and allows sharing one bucket, a raised limit moving a pending reservation, zero and tiny
limits allowing only the first burst, and setting a limit after a zero one.

## 2026-11-16: fix: reservations past 2262 act, delay and cancel as in Go

- Kind: fix
- Commit: this push
- Found by: internal/stdtest/ratefuzz_test.go (seed 2: 3 of 5,000 cases, task #98)
- Go reference: golang.org/x/time/rate v0.16.0 rate.go (Copyright 2015 The Go Authors, BSD-style license); Go's time.Time.Add and Sub
- Test: std/rate_test.xo "reservations past Xo's last Time act, delay and cancel as in Go's x/time/rate" (fails on the old rate.xo); TestRateFuzz seed 2, 20,000 cases (arm64)
- Shipped in: not yet released

A limit as small as 1e-9 puts a reservation's time to act centuries ahead, past 2262, where Xo's Time (Unix nanoseconds in an Int) ends and Go's Time does not. The limiter now keeps its instants as Go does (seconds and nanoseconds from a start at Go's zero Time) with Go's saturating Sub, so `delay`, `cancel` (the tokens it restores) and later reservations match Go there; a float to Duration conversion below Int.min gives Int.min as Go's does on arm64 and amd64. `Reservation.time_to_act` stays a Time, held to Xo's range.

## 2026-11-15: feature: Sometimes (x/time's rate.Sometimes)

- Kind: feature
- Commit: this push
- Found by: scripts/stdaudit gaps rate.Sometimes and rate.Sometimes.Do (decision 0655)
- Go reference: golang.org/x/time/rate v0.16.0 sometimes.go (Copyright 2022 The Go Authors, BSD-style license)
- Test: std/rate_test.xo, Go's sometimes_test.go examples and the zero, max and negative interval tests on the fake clock (arm64, llvm)
- Shipped in: not yet released

`rate.sometimes(clock, first:, every:, interval:)` and `do(f)`: Go's rules (first N calls, every Nth call, once an interval on the clock, once with none), `last` set only with an interval as v0.16.0 does, and the interval measured with the saturating difference so the largest Duration does not overflow.

## 2026-11-15: feature: `RateErr` is an open enum (decision 0649)

- Kind: feature
- Commit: this commit
- Found by: decision 0649 (a new variant of a std error enum broke two SDKs, 0644's `ClientErr.Tls`)
- Go reference: none (Go's errors are values compared with errors.Is; Rust's `#[non_exhaustive]`)
- Test: compiler/check's open enum test; the open_enum golden; xo check over the programs that use the module

`RateErr` is declared `open`: a `match` on it outside std needs a `_` (or
binding) arm, warning XO0306 in 0.52 and an error after, so that std can
add a variant in a minor release without breaking a build. Matches that
already have `_` are unchanged.

## 2026-11-10: refactor: integer bounds as `Int.max` and `Int.min` (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt64 and MinInt64)
- Test: the std module tests and goldens of the gate; the self build

`9223372036854775807` and `-9223372036854775807 - 1` in std/rate's code are
`Int.max` and `Int.min`; masks, Float literals, comments and texts keep their
digits. No behavior change.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: internal/stdtest corpus rate on go, arm64 and llvm

std/rate.xo now holds the bodies of std/native/rate.xo (removed), and the Go
backend compiles them from it as its own package; std/rt/rate.go (`Rate_INF` and RateErr's display for the Go
backend) is removed, the module's own `INF` and `display` serve it. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-11-04: fix: cancelling a reservation that waits forever no longer faults

- Kind: fix
- Commit: this push
- Found by: a random differential against golang.org/x/time/rate v0.16.0 on the virtual clock (the owner's v0.38.1 "not tested yet" list)
- Go reference: Reservation.CancelAt (Time.Add and Time.Sub, which never fault), durationFromTokens
- Test: golden rate_cancel_saturate (Go's answers for the same sequence at one instant), the rate corpus, the differential (200 scenarios; harness in the Xo Lang 2 notes)
- Shipped in: not yet released

A reservation under a limit of 0 (or one so small the wait passes Xo's last Time) acts at the latest Time; `cancel` added the wait to it again and stopped the program with an integer overflow fault (also a Time before 1970 in the saturating add). The limiter's time arithmetic now saturates at Xo's first and last Time where Go's goes past them (helpers local to rate.xo; prelude Time arithmetic is unchanged), and a wait more negative than the shortest Duration is that Duration. The same differential found two more differences, fixed: the tokens differed from Go's in the last bit (Go's tokensFromDuration uses Duration.Seconds, whole seconds plus the rest over 1e9), and `delay()` of a reservation that waits forever stayed the longest Duration where Go's counts down by the time since it was made (Reservation keeps when it was made and its wait). After the fix: 200 random scenarios (about 6,000 calls), 0 differences, native and Go backend; backoff's 200 scenarios against cenkalti/backoff v4.3.0 had none before.

## 2026-11-04: perf: Allow and AllowN build no Reservation

- Kind: perf
- Commit: this push
- Found by: bench/perf/rate allow 1.29 of Go's wall (std-twin rows)
- Go reference: x/time/rate Limiter.Allow (reserveN with no wait)
- Test: the rate corpus (arm64, LLVM, Go backend) and `xo test --std-module=rate`
- Timing: host 1 A/B allow 0.502 of before (0.498-0.507, n=6), about 0.65 of Go's wall
- Shipped in: not yet released

`allow` and `allow_n` answer a Bool inside the limiter's lock; the Reservation (which holds the limiter) is built only by `reserve`.

## 2026-10-29: port: std/rate, golang.org/x/time/rate

- Kind: port
- Commit: this commit
- Found by: gap 15 of the 2026-10-29 std survey (a service limiting its
  clients or its calls out wrote its own token bucket); API approved by
  the lead 2026-10-29 (the Limiter holds its Clock)
- Go reference: golang.org/x/time/rate v0.16.0 rate.go (Limiter,
  reserveN, advance, CancelAt, durationFromTokens, tokensFromDuration)
  and rate_test.go
- Test: internal/stdtest/testdata/corpus/rate, generated by
  scripts/stdcorpus/rate.go from rate_test.go's cases (transcribed, on
  the test's FakeClock), on arm64, LLVM and the Go backend, which
  compiles the native port (std/go_compiled.txt)
- Timing: bench/perf/rate (5,000,000 `allow` calls on 1 token a second, burst 100), quiet --ab, 15 rounds, Xo / Go wall: allow 0.914 (0.911 to 0.92), instructions 1.395; none 0.94

`rate.new(limit, burst, clock)` makes a `Limiter`: `allow`/`allow_n`,
`reserve`/`reserve_n` with `Reservation.delay` and `cancel`, `wait`/
`wait_n` (sleeping on the limiter's clock; cancellation is the task's),
`set_limit`, `set_burst`, `tokens`, and `every(interval)`. Go's `*At`
forms are the clock's time; Go's WaitN context is the task.
