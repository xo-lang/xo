# 0764: xo test --fuzz: fuzz targets in Xo, hostile generators, corpus dirs

Status: Proposed (xo-4c, 2026-11-23, task #816; owner's agent survey
item 1, notes/lead/survey-2026-11-23/SUMMARY.md). Nothing built yet;
staged below.

## Context

Std's fuzz evidence (decision 0616's fuzz kind) comes from 92 Go files in
internal/stdtest (`*fuzz_test.go`). Each is a Go generator that writes Xo
source from a template string, a Go reference that computes the expected
answer, and a committed corpus (`testdata/corpus/MODULEfuzz/`) rewritten
by an environment variable. gguffuzz_test.go is 730 lines; the survey
counts about 500 on average. The hostile values they draw (Int edges,
invalid UTF-8, huge lengths, deep nesting) live in Go
(internal/hostile), so a user of Xo cannot reach them, and an agent
writing a harness writes two languages and a template.

Xo already has most of a fuzzer on the native backends (decision 0120):

- property tests (`test "x" for v: T`) generate values of any builtin,
  struct or enum type from a recorded choice stream (Go's PCG,
  std/native/llrt/testworld.xo `gen_draw`);
- a failing case is shrunk by replaying edited choice lists
  (XO_PROP_REPLAY, compiler/xo/test.xo `shrink`, through a serving test
  binary);
- the report names the seed and the shrunk input as `name = Debug` lines.

What is missing: a way for the test itself to draw values (a structured
file is not a type), hostile values in the stream, a place for inputs
that once failed, a long run mode, and speed (`run_property` starts one
process per case; only shrinking uses the serving binary).

## Decision

A fuzz target is a property test. `xo test --fuzz` runs property tests
long, with hostile values, and keeps what fails.

1. **`testing.Gen`, a draw handle.** A property test parameter of type
   `testing.Gen` is the case's generator itself (prop_inputs passes the
   handle instead of a generated value). Every draw goes through the
   recorded choice stream, so a test that builds its input by hand still
   replays, shrinks and reports:
   ```
   fn (g: Gen) int() -> Int                    // the property tests' Int (edges included)
   fn (g: Gen) int_in(lo: Int, hi: Int) -> Int // lo..=hi
   fn (g: Gen) bool() -> Bool
   fn (g: Gen) chance(n: Int) -> Bool          // true one time in n
   fn (g: Gen) bytes(max: Int) -> Bytes
   fn (g: Gen) str(max: Int) -> Str
   fn (g: Gen) pick[T](xs: List[T]) -> T
   fn (g: Gen) value[T]() -> T                 // what `for v: T` would generate
   ```
   The report prints a Gen parameter as its choice count, and the test's
   own `log` records (8.6) carry the structured input when the author
   wants it shown.
2. **Hostile values in std.** `testing.hostile`, ported from
   internal/hostile (which stays for the Go harnesses until they are
   ported): `ints()`, `uints()` (as Int bit patterns), `lengths(width)`,
   `digits()`, `hex()`, `utf8()` (invalid and edge UTF-8 as Bytes),
   `cut_utf8(s)`, `depths()`, `nest(open, close, n)`. Each returns a
   List, drawn with `g.pick`, so they shrink like any choice. Under
   `--fuzz` the type driven generators draw from them too: an Int is a
   hostile Int one time in 8, Bytes is invalid UTF-8 one time in 8, a
   length a hostile length; plain `xo test` keeps today's values, so no
   existing seed's inputs change.
3. **A corpus dir per target.** `testdata/fuzz/NAME/` beside the module
   (NAME the test's name with every run of characters other than
   `[a-z0-9]` written `_`), one file per input: a first line
   `xo fuzz v1`, then the choice list. Plain `xo test` replays every file
   of a target's dir as one case before its generated cases, on every
   backend that runs property tests, with the file name in a failure's
   report. A choice list replays on a changed test (draws past its end
   are zero, `v % n` keeps each in range), so an old file is never
   rejected; it may only exercise less.
4. **`xo test --fuzz[=PATTERN] [--fuzztime=D] [--cases=N]`.** Runs the
   property tests whose name matches PATTERN (all, without one) until D
   (default 1m) or N cases each, seeds counting up from `--seed`, cases
   served by one test binary over the existing pipe (serve_run) and
   restarted after a case it does not survive (a fault, a timeout). The
   first failure of a target is shrunk, written to
   `testdata/fuzz/NAME/<16 hex digits of its choices' hash>`, reported
   with its path, and the run goes on to the next target. The summary
   line adds `fuzz: N cases in D (R/s)` per target under `-v`. `--fuzz`
   writes nothing else (no regressions_test.xo, decision 0250 keeps that
   file for contract fuzzing).
5. **Proven evidence.** A ported module's fuzz kind (0616) runs
   `xo test --std-module=M --fuzz --cases=N` with the seeds of its
   evidence file; scripts/stdproven/run.sh learns the form when the first
   harness is ported. The Go harnesses stay until each module's port
   lands; nothing is removed in this ADR.

Stages: (A) Gen and testing.hostile, with tests; (B) the corpus replay in
plain `xo test`; (C) `--fuzz` with the serving loop, saving, `--fuzztime`;
(D) port one #788 harness (std/gguf's mutated half and its invariants,
then the structured half with an Xo reference) and compare lines and
cases per second with gguffuzz_test.go on arm64 and llvm; the result goes
in this ADR. The wasm backend runs property tests through its own driver
and gets the corpus replay only (no `--fuzz`) until a task asks.

## Consequences

- A fuzz harness is one `_test.xo` file in one language; the expected
  answer comes from invariants, round trips, or a reference written in
  Xo. Harnesses whose reference is Go's own package (a differential test
  against Go) keep their Go driver.
- Inputs that once failed become permanent cases of plain `xo test`
  without a generated test file, and a shrunk input is replayed by
  copying one file.
- No coverage guidance: generation is random with hostile bias. Edge
  counters in codegen (as Go's libFuzzer mode) are a later decision if
  the stage D comparison shows random runs miss what the Go harnesses
  find.
- `--fuzz`'s hostile bias changes generated values only under the flag;
  plain `xo test` is unchanged except for the corpus cases.

## Alternatives

- Keep Go harnesses and share internal/hostile: no user of Xo can fuzz,
  and two languages per harness stays.
- Go's corpus format (`go test fuzz v1` with typed values): readable, but
  a structured input built from a Gen has no typed form; choice lists
  replay every target. A file's values can still be shown by running it.
- A new `fuzz "name"` declaration: duplicates property tests, their
  shrinking and their report; `--fuzz` on property tests adds nothing new
  to the language.
- Coverage-guided first: needs instrumentation on three backends before
  any harness is ported; random with hostile bias is what the Go
  harnesses do today, so stage D compares like for like.
