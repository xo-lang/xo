# 0778: Time carries a monotonic reading (amends 0364)

Status: Accepted (owner, 2026-12-02, xw ask #586 and decision #587; ask #579
and decision #583 before it). Implementation: Xo Lang 2, task #1146.

## Context

`Time` is the nanoseconds since 1970 in one `Int` (decision 0364), read from
the wall clock: CLOCK_REALTIME on Linux, clock_gettime_nsec_np(REALTIME) on
macOS, GetSystemTimePreciseAsFileTime on Windows. `clock.since(t)` was
`clock.now() - t` on that clock. Timers, poll deadlines and task budgets use
the monotonic clock (CLOCK_MONOTONIC, CLOCK_UPTIME_RAW, QueryPerformanceCounter).

When the two clocks disagree, a program that times a timeout with `since`
sees the timeout fire early or late. On the windows/arm64 VM the wall clock
runs at about 0.9 times QPC (gotchas/winarm-vm-wall-clock-slow.md), so the
goldens http_timeout_handler and net_lookup_dial_timeout measure a 300 ms
timeout as about 275 ms and print false (task #1146, found by #571). The same
happens on any host whose wall clock is stepped or slewed (NTP, a suspended
VM) between the two readings. Go avoids it: time.Now() stores a monotonic
reading in the Time, and Sub, Since and Until use it when both operands have
one.

## Decision

A `Time` holds its wall time, as before, and an optional monotonic reading.

- `Clock.now()` of the OS clock returns a `Time` with a reading: the
  monotonic clock the timers use (sysio.mono_ns: CLOCK_MONOTONIC,
  CLOCK_UPTIME_RAW, QueryPerformanceCounter) in nanoseconds, at least 1, so
  that 0 means "no reading". Only differences of readings mean anything.
- `clock.since(t)` and `a - b` (Time minus Time) use the readings when both
  operands have one, else the wall times, as Go's Sub.
- `t + d` and `t - d` (Duration) keep the reading, moved by d, as Go's Add.
  If the moved reading would overflow, the result has none.
- Everything else gives a `Time` with no reading: `Time.UNIX_EPOCH`,
  `Time.from_unix`, `from_unix_millis`, `from_unix_micros`,
  `from_unix_nanos`, `Time.parse_rfc3339`, the decode of a `Time` from JSON,
  CBOR, YAML, TOML, SQL or any derived codec, `Civil.instant`,
  `time.truncate`, `time.round` (Go's Truncate and Round strip the reading
  too), and `time.Virtual`'s clock (its times are virtual wall times; its
  `since` is unchanged). Under `xo run --record` and replay, `Clock.now`
  gives no reading, so a replay computes the same durations as the recording.
- `==`, `!=`, `<`, `<=`, `>`, `>=`, `compare`, hashing (Map and Set keys) and
  derived Eq, Ord and Hash look at the wall time only. This is Go's
  Time.Equal behavior without Go's `==` trap: Go's `==` compares the
  reading too, which is why Go code must use Time.Equal; Xo keeps `==` a
  value comparison on the instant: `t == Time.parse_rfc3339(t.format_rfc3339())`
  holds for a whole-second t as it did, a Time read back from JSON equals the
  one written, and a Map keyed by Time finds a key whatever its source. The
  order operators use the wall time too, unlike Go's Before and After, so
  that `<` agrees with `==` and is transitive across times with and without
  a reading. Only durations (since, Time minus Time) read the monotonic clock.
- Encoding and text (`format_rfc3339`, `"${t}"`, JSON, CBOR, YAML, TOML,
  SQL, any derived codec) write the wall time only, as Go's MarshalJSON
  strips the reading. Go's String() prints `m=+0.000` for the reading; Xo's
  text form is unchanged.
- The range of the wall time (decision 0364, 1677 to 2262) is unchanged.

The two words are an implementation detail: no spec text gives the size of
a `Time`. The compiler lowers `Time` as a pair of Ints (wall, reading); the
std methods keep building on `Time.UNIX_EPOCH + Duration`, which has no
reading.

## Consequences

- `since` and Time minus Time measure elapsed time on the clock the timers
  use: a 300 ms timeout measures at least 300 ms on the windows/arm64 VM,
  and a wall clock step between two `now()` readings no longer shows in
  their difference (it shows in each Time's wall value, as it should).
- A `Time` is two words in memory: Lists, structs and Maps of `Time` grow by
  8 bytes an element.
- Behavior a user can see changes only for durations between two `now()`
  values whose wall clock moved by other than elapsed time (a step, a slew,
  a drifting VM clock): CHANGELOG "Changed".
- Time minus Time is no longer `a.unix_nanos() - b.unix_nanos()` in every
  case; code that needs the wall difference writes that.

## Alternatives

- A process-wide table of recent (wall, reading) pairs that `since` looks up
  (no layout change): whether a call hits the table depends on what other
  code did; the owner chose the exact version (ask #586).
- Keep the wall clock and call the VM's drift an environment fault (ask #579
  option B): any wall clock step still shows in `since`.
- Go's `==` that compares readings: a known trap (Go's docs tell users not
  to use `==` on Time); Xo's `==` stays the instant.
- Make `now()` itself monotonic (an anchored wall clock): `now()` would
  drift from the system's wall time over a long run.
