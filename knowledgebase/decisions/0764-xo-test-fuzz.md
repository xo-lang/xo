# 0764: xo test --fuzz: fuzz targets in Xo, Go references as data, removing the Go fuzz code

Status: Accepted (the lead for the owner, who delegated decisions
overnight, 2026-11-23, xw #368 answering ask #363; proposed by xo-4c,
task #816; owner's agent survey item 1,
notes/lead/survey-2026-11-23/SUMMARY.md; revised 2026-11-23 for the
owner's amendment: the goal is removing the Go fuzz code).
Stage A built 2026-11-23; the rest staged below.

## Context

Std's fuzz evidence (decision 0616's fuzz kind) is Go code, counted at
c3dad9607a with wc -l:

| Where | Files | Go lines | What it does |
|---|---|---|---|
| internal/stdtest `*fuzz*_test.go` | 94 | 27,714 | harness: generate cases, write an Xo test, compare with an answer |
| scripts/stdcorpus generators (`*.go`, not oracle dirs) | 130 | 48,938 | Go's answers on Go's test inputs and seeded random ones, written as `_test.xo` corpora (internal/stdtest/testdata/corpus, 183 dirs, 115 MB) |
| scripts/stdcorpus `*oracle/` | 35 dirs | 20,997 | own-module Go programs for third-party references (yaml, amqp, protobuf, jwt, bcrypt, ...) |
| scripts/stdfuzz | 3 | 3,185 | backend differential: one program, arm64, llvm and go outputs compared |

About 100,800 lines in all (the amendment's "about 35,000" counted the
harnesses and part of stdcorpus). The hostile values the harnesses draw
(Int edges, invalid UTF-8, huge lengths, deep nesting) live in Go
(internal/hostile), so a user of Xo cannot reach them, and an agent
writing a harness writes two languages and a template.

The committed corpora already store Go's answers as Xo tests: plain
`xo test` and TestStdCorpora replay them with no Go. Go runs only when a
corpus is regenerated or a fresh seed is fuzzed. That split is kept and
made the only use of Go.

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
that once failed, a long run mode, speed (`run_property` starts one
process per case; only shrinking uses the serving binary), and a way to
ask Go's package for an answer without Go writing the test.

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
   The report prints a Gen parameter as `g = testing.Gen` and then
   `(N choices drawn)`, and the test's own `log` records (8.6) carry the
   structured input when the author wants it shown. The body draws after
   the case's input line was written, so the native harness writes a
   second choices line when the case fails or faults
   (twflags.prop_end, report.prop_late) and `xo test` keeps the last
   one; the Go backend counts after the body ran. A shrink candidate
   counts only if its whole choices, the body's included, are shortlex
   smaller.
2. **Hostile values in std.** `testing.hostile_*`, ported from
   internal/hostile (which stays for the Go harnesses until they are
   ported): `hostile_ints()`, `hostile_uints()` (as Int bit patterns),
   `hostile_lengths(width)`, `hostile_digits()`, `hostile_hex()`,
   `hostile_utf8()` (invalid and edge UTF-8 as Bytes),
   `hostile_cut_utf8(s)`, `hostile_depths()`,
   `hostile_nest(open, close, n)` (flat names: a module has no nested
   namespace). Each returns a
   List, drawn with `g.pick`, so they shrink like any choice. Under
   `--fuzz` the type driven generators draw from them too: an Int is a
   hostile Int one time in 8, Bytes is invalid UTF-8 one time in 8, a
   length a hostile length; plain `xo test` keeps today's values, so no
   existing seed's inputs change.
3. **A corpus dir per target.** `testdata/fuzz/NAME/` beside the module
   (NAME the test's name with its capital letters lower case and every
   run of characters other than `[a-z0-9]` written `_`), one file per input: a first line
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
   harness is ported. Each stage below removes the Go files of the
   harnesses it ports in the same push, once the ported target has run
   the seeds of the module's last fuzz evidence with no new mismatch.
6. **Two kinds of target.** Every harness is one of:
   - **moves fully to Xo**: the expected value is a property (round
     trip, no fault or hang on hostile input, chunked equals one-shot,
     agrees with a model or reference parser written in Xo, documented
     rules). The target is one `_test.xo` file; no Go remains.
   - **keeps a Go reference**: the expected value is what Go's package
     (standard library or the third-party module std follows) answers.
     The target is still one `_test.xo` file that generates the input
     and computes Xo's answer; only the answer comes from Go, through
     item 7, and only on a fresh run.
7. **Go reference programs.** `internal/goref/MODULE/main.go`, one per
   module of the second kind, package main, its own go.mod when it needs
   a third-party module (as the oracle dirs today). It reads cases from
   stdin, one per line (`CASEID KIND HEX`, the input bytes in hex, KIND a
   short word the target chooses), and prints `CASEID ANSWER` per case,
   ANSWER the canonical text the Xo target prints for the same case (an
   error as `err ` and Go's class, not its message, where the messages
   differ by design). It generates nothing, writes no Xo and knows no
   seed. Size target: at most 150 lines each (most need 40 to 90: a
   switch on KIND around the package calls); a program past 150 lines is
   split by KIND or the target's input made simpler. A target names its
   program with `testing.reference("MODULE")` in a `reference` block, and
   calls `g.expect(kind, input, answer)` for each answer it wants Go to
   check.
8. **Corpora store Go's answers.** Under `--fuzz --ref`, `xo test` runs
   the target, collects its `expect` calls, pipes them to
   `go run ./internal/goref/MODULE` once per batch (1,000 cases), and
   compares. A mismatch is shrunk as any failure (the reference reruns
   on each shrink step's inputs) and saved as
   `testdata/fuzz/NAME/<hash>` with the choice list followed by
   `want KIND HEX ANSWER` lines, Go's answers in order. Plain `xo test`
   replays the file and compares each `expect` with its stored `want`, so
   it needs no Go; an `expect` past the stored lines is not checked. The
   evidence run's seeds go through `--ref`; a seed's case files are kept
   only for mismatches (the answers of passing cases are not stored, so a
   corpus stays small). Today's testdata/corpus files stay as they are
   and keep replaying in TestStdCorpora; their generator is removed when
   the module's target lands, and the corpus is frozen (its header names
   the Go version that made it; a module that must refresh one reruns
   `--fuzz --ref` and stores the mismatches instead).
9. **Peer references.** A protocol harness (dns, sql's Postgres and
   MySQL drivers, websocket, grpc, smtp, tls, udp, textproto, httpproxy,
   jsonrpc, amqp, otlp) compares two clients against one hostile server.
   The server moves to Xo (std/net's loopback listener, the target draws
   the bytes it sends); the Go reference program gets KIND `client`:
   it dials the address in the case line, reads to the end, prints what
   its client returned. Corpus files store the served bytes in the choice
   list and Go's client's result as `want`, so the replay is again Go
   free.
10. **stdfuzz.** The backend differential needs no Go answer: its cases
   become property targets in the modules they call, and
   `xo test --fuzz --backend=arm64,llvm` already runs them on both native
   backends; a mismatch between backends is a failure of one of them
   against the property or the stored `want`. scripts/stdfuzz is removed
   at stage F. Its Go backend column ends with ADR 0746 (use go removal)
   anyway.

### Addendum (2026-12-05, task #1519): the peer fixture and the reference's replay

Item 9's "dials the address in the case line" cannot work as written: `xo
test` serves a case's XO-PROP-EXPECT lines only after the test process
exits (compiler/xo/test.xo parse_run), so the reference program runs when
the test's peer is gone. Item 9 reads instead: the case line's input is
the bytes the hostile server serves after its protocol's handshake; KIND
`client` replays them on a loopback listener of its own, runs its real
client against it (answering the handshake for that client's own key
where the protocol has one), and answers what its client returned. The
Xo side serves the same drawn bytes with std/testing's peer fixture,
`peer_listen(net)` and `peer_serve(n, l, script)`: the script reads the
client's request, writes the answer and returns what the test keeps (the
property closes over a Mutex). Both sides render their client's result
the same way; corpus files store the served bytes as the input and Go's
result as `want`.

`--fuzz` admits a property's `net.listen`, `net.dial`, `net` and `sync`
under `--real` and no other effect (compiler/xo/test.xo fuzz_peer);
without `--real`, decision 0786's fakes rule still holds. The first user
is std/websocket's client against gorilla's (std/websocket_test.xo and
internal/goref/websocket's `client`).

Addendum (2026-12-05, task #1505): a peer property under `--fuzz --real`
now runs its cases through run_fuzz, not once per process: the dispatch
reached the one-shot real branch first, and the serving binary got no
XO_TEST_REAL. `real_words` gives every run of an effectful test that
word (serve_fields, its fallbacks, and the corpus replay). fuzz_peer
admits `net` for a datagram peer (std/udp's socket reads and writes,
which a datagram protocol needs); the dns peer is its first user.

Addendum (2026-12-06, tasks #1519 and #1603): std/pty's TestPtyFuzz
stays a Go harness, a named exception. It feeds a real pseudo-terminal
through `uses proc` (a child on /bin/cat) and compares the kernel's
answers against creack/pty's rules, so it has no byte input a case line
could hold; and `--fuzz` admits only the fakes (rand, clock) and, under
`--real`, net.listen, net.dial, net and sync, no proc effect (fuzz_peer),
so a property can neither declare nor run it. Its generator's coverage
check, TestPtyFuzzCases, needs no xo.

Addendum (2026-12-06, task #1543): the pty exception ends. `fuzz_pty`
admits `proc` (with sync, rand and clock) under `--fuzz --real` for a
property of std/pty only, and std/pty_test.xo's property draws the
harness's cases from testing.Gen: a size of any Int (hostile, edges, up
to 2**17, any) whose fields come back as their low 16 bits, raw bytes of
every value through /bin/cat read with a drawn max, and printable cooked
lines echoed twice with CR LF, up to 8 on one terminal so set_raw changes
both ways. The cases check themselves (no Go reference program), and a
failing one shrinks and replays from its seed. ptyfuzz_test.go is
removed; stdproven's pty harness is std/pty_test.xo.

## Stages and the migration of every harness

- **A** Gen and testing.hostile_*, with tests. Built 2026-11-23:
  std/testing.xo, std/native/testing.xo, std/rt/testing_gen.go;
  cmd/xo TestPropertyGen (every backend), std/testing_test.xo.
- **B** the corpus replay in plain `xo test` (choice files, `want` lines).
  Built 2026-11-23: the choice files replay (std/rt/testing.go
  corpusFiles, compiler/xo/test.xo corpus_case; cmd/xo
  TestPropertyCorpus, every backend). `want` lines are read and skipped:
  comparing them needs `g.expect`, which lands with stage C's `--ref`.
- **C** `--fuzz` with the serving loop, saving, `--fuzztime`, and `--ref`
  with item 7's protocol. `--fuzz` built 2026-11-23 (compiler/xo/test.xo
  run_fuzz and save_corpus; testworld.serve_next's `s=N` field sets a
  case's seed; std/rt/testing.go runFuzz for the Go backend; cmd/xo
  TestPropertyFuzz, every backend). Case seeds are seed * 1000003 + i,
  so a fuzz run does not repeat plain `xo test`'s cases. The test result
  cache keys on the corpus files (a new file reruns the tests) and never
  stores a `--fuzz` run. `--ref` built 2026-11-23 (compiler/xo/testref.xo,
  std/rt/testing_ref.go; cmd/xo TestPropertyRef, every backend), with
  three differences from items 7 and 8: the reference is built once per
  run with `go build` (not `go run` per batch); `testing.reference` is a
  call in the test body (there is no `reference` block); and stored
  `want` lines match an expect by kind and input, not by order. On the
  native backends a passing case reports its choices up to its last
  expect (no second choices line), so its `(N choices drawn)` counts
  those.
- **D (proof)** port adler32 (Go reference: `internal/goref/adler32`,
  hash/adler32) and deque (property: a List model). Report Go lines
  removed, Xo lines added, cases per second against the old harness on
  arm64 and llvm (old: XO_ADLER32FUZZ_N and XO_DEQUEFUZZ_N cases timed
  by go test; new: `--cases=N` timed by xo test). The result goes in this
  ADR.

  Stage D result (2026-11-23, task #816): std/adler32_test.xo (64 lines)
  and std/deque_test.xo (73) with internal/goref/adler32 (62 lines of Go)
  replace internal/stdtest/adler32fuzz_test.go (230) and dequefuzz_test.go
  (240): 470 Go lines removed, 137 Xo and 62 Go added. The frozen corpora
  keep replaying in TestStdCorpora. scripts/stdproven runs a ported
  harness (`{"std/M_test.xo", ""}` in its harnesses) as `xo test
  --std-module=M --backend=B --fuzz --ref --cases=N --seed=S` per backend,
  and `fuzz -from 2` reruns the Go harness's evidence seeds (2 to 201).
  Wall time on the Mac, build included (2,000 cases; new targets
  also at 100,000):

  | target | backend | old, 2,000 | new, 2,000 | new, 100,000 |
  |---|---|---|---|---|
  | adler32 | arm64 | 1.48 s | 0.84 s | 8.88 s (11,261 a second) |
  | adler32 | llvm | 2.02 s | 0.89 s | 12.47 s (8,019 a second) |
  | deque | arm64 | 1.09 s | 0.84 s | 3.04 s (32,895 a second) |
  | deque | llvm | 2.01 s | 1.78 s | 4.34 s (23,041 a second) |

  Both targets found a planted bug and shrank it (adler32 wrong past 20
  bytes: 21 zero bytes; deque's model push_front broken: 68 steps). A
  corpus directory now writes capital letters lower case (item 3), so a
  test named "a List" no longer drops the L into a run of `_`.
- **E** the other 17 property harnesses and toml (its toml-test cases
  become corpus files with stored answers; no reference program).
  Stage E first batch (2026-11-24, task #816): debug (the profile
  routing rules), backoff (cenkalti/backoff's NextBackOff arithmetic as
  an Xo model) and cli (an Xo model of Go's FlagSet.parseOne over the
  generator's value pools) are property targets in std/debug_test.xo,
  std/backoff_test.xo and std/cli_test.xo; debugfuzz_test.go (123 lines),
  backofffuzz_test.go (203) and clifuzz_test.go (292) are removed, and
  the backoff and cli corpus files under internal/stdtest/testdata/corpus
  are frozen (they still run). Each target caught a planted bug in its
  model (backoff's delay off by 2 ns, cli's 30s one nanosecond long) and
  saved the failure under the module's testdata/fuzz. A std module's
  saved failures now land in std/testdata/fuzz/NAME, where plain `xo
  test --std-module` replays them.
  Stage E second batch, path (2026-11-24, task #816): std/path_test.xo's
  target compares std/path with an Xo model of the documented rules
  written by components (Clean's four rules, Split, Dir, Base, Ext,
  Join, filepath.Rel and IsLocal on Unix) and by a set of pattern
  positions for Match (a bad pattern is an error whatever the name, `*`
  steps by bytes and never crosses `/`), over pathfuzz's generator;
  pathfuzz_test.go (179 lines) is removed and its corpus frozen. It
  caught two planted model bugs (Rel without its `..` check, `*` across
  `/`) within 50 cases.


  Stage E, region (2026-11-24, task #816): std/region_test.xo's target
  maps a file of a hostile length, slices it twice and reads one value
  near an edge (u8 to f64_le, bytes, View[Float32] with its quiet NaN
  bit, View[Int], len) against an Xo model that assembles the little
  endian value from the file's bytes by shifts, over regionfuzz's
  generator; regionfuzz_test.go (302 lines) is removed and its corpus
  frozen. Two planted model bugs (no quiet bit, i32's sign at the wrong
  bit) failed it at cases 2734 and 8.

  Stage E, task (2026-11-24, task #816): std/testing_test.xo's target
  (std/testing imports std/task, so a std/task test of Gen would cycle)
  runs map_concurrent, a Semaphore, a Once or a bad limit over
  taskfuzz's generator against a model: each item's own result in input
  order, never more than the limit in flight, f run once, the fault
  message. taskfuzz_test.go (305 lines) is removed and its corpus
  frozen. Two planted model bugs (Err(x / 2 + 8), a Once caller's own
  item) failed it at cases 1 and 7.

  Stage E, bufio (2026-11-24, task #816): std/bufio_test.xo runs
  read_line, read_until, read_exact, peek and read over scripted chunks
  against an Xo model of Go's bufio.Reader by positions (ReadBytes, Peek,
  Read, io.ReadFull, the end reported once); bufiofuzz_test.go (366
  lines) is removed and its corpus frozen. Planted model bugs (Peek keeping
  the end, a kept \r, an empty rest as Some) failed it at cases 7, 17 and 1.

  Stage E, uniclass (2026-11-24, task #816): std/regexp_test.xo's
  Unicode class target (std/uniclass imports nothing, and a test of it
  that compiled patterns would import std/regexp back, so it lives with
  regexp) answers each `\p{...}` pattern over 24 runes from an Xo model:
  the rune looked up in std/uniclass's TABLES and RANGES directly, the
  name resolved by Go's unicodeTable rules (canonical spelling without
  `_`, `-` or spaces; Any and Ascii built in; a sign -1 class inverted;
  (?i) adds the fold table; a parse tree past 1000 deep is an error),
  over uniclassfuzz's spellings, forms and hostile names.
  uniclassfuzz_test.go (300 lines) is removed and its corpus frozen.
  Three planted model bugs (spaces kept in a name, the sign ignored, no
  fold table) failed it at cases 106, 643 and 188.

  Stage E, float16 (2026-11-24, task #816): std/float16_test.xo narrows
  a Float against an Xo model of round to nearest, ties to even (a binary
  search over a format's bits, a NaN quiet with its top payload bits) and
  widens a 16 bit pattern by its fields; float16fuzz_test.go (352 lines)
  is removed and its corpus frozen. Planted model bugs (ties to odd, a NaN
  not made quiet, a half subnormal's scale) failed it at cases 28, 8 and 6.

  Stage E, log (2026-11-24, task #816): std/testing_test.xo's target
  (std/testing imports std/log) writes a record with fields, some on a
  Logger from with, through json_handler and text_handler, against an Xo
  model of Go's encoding/json Marshal of the map (keys sorted by bytes,
  encodeState's escapes with HTML escaping, floatEncoder) and of the text
  record; the row's "read back with std/json" became a written model, so
  key order and escaping are checked too. logfuzz_test.go (329 lines) is
  removed and its corpus frozen. Planted model bugs (< unescaped, keys
  unsorted, no .0 on a whole Float, a replaced field moved to the end, e+0N
  trimmed) failed it at cases 1, 1, 3, 7 and 67.

  Stage E, sse (2026-11-24, task #816): std/sse_test.xo's targets feed
  random streams (BOMs, every line end, comments, ids with NUL, retries of
  digits and not, bytes that are not UTF-8, an unfinished last event) to a
  Parser in random chunks, a fifth of the time with a line limit, against
  an Xo model of the WHATWG event stream interpretation (9.2.6) over the
  whole stream, and read encode's text back through the model.
  ssefuzz_test.go (441 lines) and its Xo side scripts/ssediff are removed;
  it had no corpus. Planted model bugs (U+D800 range decoded, CR not a
  line end, BOM kept, an id with NUL taken, CR in encode's data kept)
  failed it at cases 11, 1, 5, 36 and 5.

  Stage E, time (2026-11-24, task #816): std/testing_test.xo's target
  (std/testing imports std/sql, which uses std/time) builds random
  layouts from every field of spec/std.md 13.3 (literals, years, months
  and days of 1 and 2 digits, month and weekday names, hours of 24 and
  12 with AM/PM, fractions of any and fixed width, offsets, zone names),
  formats instants across Time's whole range at nine offsets against an
  Xo model (Hinnant's civil calendar), and parses the text and mutations
  of it (replaced, deleted, inserted and cut bytes, hostile digit runs)
  against a strict model of parse. timefuzz_test.go (346 lines) is
  removed and its corpus frozen. Planted model bugs (the weekday off by
  four, a fraction's trailing zeros kept, a day checked against 31 only,
  hour 12 without the modulo, a 1 digit day needing 2) failed it at
  cases 4, 7, 5383, 151 and 2.

  Stage E, trace (2026-11-24, task #816): std/trace_test.xo's target
  drives a Ring and a Recorder with a scripted clock and random source
  (draws all zero, zero at the ends, short and long; clocks that go
  back; caps from -1 to 7; ends twice and changes after an end) against
  an Xo model of the module's docs and OpenTelemetry Go's rules, and
  checks each span's JSON keys and its decode back. tracefuzz_test.go
  (646 lines) and its Xo side scripts/tracediff are removed; it had no
  corpus. Planted model bugs (no second draw for an all zero id, a span
  of exactly min left out, an attribute key appended instead of
  replaced, Ok not final, an end before the start kept) failed it at
  cases 12, 1, 58, 58 and 94.

  Stage E, gguf (2026-11-24, task #816): std/gguf_test.xo's target
  writes a whole file to the test's file system and loads it: a
  structured file, that file with one hostile fault, or a mutated file
  (invariants only). gg_parse, the port of ggParse (gguf.cpp's rules),
  gives the structured answers. gguffuzz_test.go (730 lines) is removed
  and its corpus frozen. Planted reference bugs (every file refused,
  version 3 refused, an alignment not a power of two kept, an offset
  past its place kept, a part block row kept, a repeated key kept)
  failed it at cases 1, 1, 1730, 57, 5 and 423.

  Stage E, safetensors (2026-11-24, task #816): std/safetensors_test.xo's
  target writes and loads a structured file, that file with one hostile
  header fault, or a mutated file (invariants only); st_eval, the port
  of stzEval, gives the structured answers. The header is written by
  hand (st_quote), not with std/json. safetensorsfuzz_test.go (573
  lines) is removed and its corpus frozen. Planted reference bugs
  (every file refused, part bytes kept, overlapping ranges kept, a
  negative dimension kept, a name not UTF-8 kept, data left after
  kept) failed it at cases 1, 935, 109, 877, 14 and 183.

  Stage E, amqptest (2026-11-24, task #816): std/amqptest_test.xo's
  target is a script on one queue (sends, peek-lock and receive and
  delete receivers given credit one at a time, every settle, closes,
  the broker's clock jumping past the locks, the queue's state) run
  by std/amqp's client against the broker on the test world's network;
  AqModel, the port of the harness's model of Service Bus's rules,
  chooses the steps and gives the answers. go-amqp's driver goes with
  the harness: amqptestfuzz_test.go (453 lines) and scripts/amqptestdiff
  (the vendored go-amqp v1.7.0 driver and its broker program) are
  removed. 30,000 cases take 7 s on the Mac. Planted model bugs (a
  release counted, a lock run out past the maximum kept, a lost lock
  settled, delivery-failed read as undeliverable-here, a close counted,
  a dead letter's description lost, a deferred message delivered)
  failed it at cases 1, 29, 6, 3, 1, 7 and 2.

  Stage E, toml (2026-11-24, task #816): the toml-test suite's 539
  documents stay as the frozen corpus tomltest (the suite is data, no
  program reads it now), and std/toml_test.xo's property test is the
  harness's document generator (keys, values, headers, comments and
  hostile numbers and nesting, one in ten cut, one in ten with a byte
  changed) ported, checked by its invariants (tf_check): to_json and
  decode agree on what is TOML, to_json writes JSON, encode round
  trips. tomlfuzz_test.go (510 lines) is removed and its seed 1
  corpus frozen. Planted bugs in std/native/toml.xo (to_json's strings
  unescaped, encode's literal strings taking a newline, encode's \n
  written as \r, a small float's digits shifted, a dotted key written
  bare, decode ignoring a syntax error) failed it at cases 3, 8, 8,
  41, 3 and 1.
- **F** Go standard library references on pure functions (43 harnesses),
  one module per push, in the order of decision 0461 (parsers of
  untrusted input first); the stdcorpus generator of each module and
  scripts/stdfuzz go with them.

  Stage F, url (2026-11-24, task #816): std/url's property test (in
  std/testing_test.xo, since std/testing uses std/url and std/url's
  own test file cannot use std/testing back) is the harness's text
  generator ported (an alphabet of escapes valid and broken, query
  syntax and multi-byte text, escaped UTF-8 cut inside a rune, one in
  five changed by a byte), asking internal/goref/url (140 lines of Go,
  net/url) for QueryEscape, PathEscape, QueryUnescape, PathUnescape,
  ParseQuery's Encode and a Values edit sequence's Encode, answers as
  the hex of their text. A query whose decoded keys hold `%` asks no
  query answer (a key that is not UTF-8 keeps its bytes as escapes and
  may become another key's text, which Go keeps apart). urlfuzz_test.go
  (393 lines) is removed, its seed 1 corpus frozen. 3,000 cases on arm64 take under a second. Planted
  bugs in std/url.xo (`+` a space in paths, not queries; remove finding
  no key; set appending; the escape error's bytes in hex; the semicolon
  error's text) failed it at cases 26, 11, 8, 1 and 2.

  Stage F, url's URL type (2026-11-24, task #816): a second property
  test in std/testing_test.xo ports urltypefuzz_test.go's generator
  (httpurlfuzz's structured, random and absolute shapes without the
  raw bytes that are not UTF-8, a hostile port or cut UTF-8 escape,
  one in four changed by a byte) and asks internal/goref/url for
  Parse and ParseRequestURI (String, Hostname, Port, RequestURI,
  Redacted, EscapedPath, EscapedFragment, Query().Encode(), the host
  and userinfo under spec std 20.1's rule), the base's Parse of a
  second case, and JoinPath with 0 to 3 elements. urltypefuzz_test.go
  (337 lines, with the two helpers urlfuzz's removal moved into it) is
  removed, its seed 1 corpus frozen; TestUrlTypeFuzz leaves
  stdproven's url entry. 3,000 cases on arm64 take under a second.
  Planted bugs in std/url.xo (parse's error naming the URL with its
  fragment, a shorter redaction, request_uri empty for an empty path,
  resolve_path losing the base's last `/`, join_path unescaping `%2F`,
  port dropping leading zeros) failed it at cases 2, 51, 9, 234, 36
  and 106.

  Stage F, csv (2026-11-24, task #816): std/csv_test.xo (new) ports
  csvfuzz_test.go's generator (0 to 5 records of clean and breaking
  fields, comment and empty lines, every line end, a long quote run
  or hostile digits, one in ten cut and one in ten changed by a byte,
  options drawn at random) and asks internal/goref/csv (new; the
  options a header line of the input) for ReadAll's records or error
  text and, after a read, Writer's text. The generator gains the
  field `\.` (which the writer quotes): planting `\.` unquoted
  passed 3,000 cases without it. Planted bugs in std/native/csv.xo
  (the field count error's line, `\.` unquoted, \r written under
  crlf, a leading space unquoted, trim inverted, the quote error's
  text) failed it at cases 5, 24, 32, 15, 15 and 12 of 3,000.
  csvfuzz_test.go (283 lines) is removed, its seed 1 corpus frozen.

  Stage F, base64 and base32 (2026-11-24, task #816): a property test
  in std/base64_test.xo and in std/base32_test.xo ports the shared
  generator (0 to 300 bytes from runs, text and 0x00 0xff pairs, and
  a text near their encoding: newlines put in, cut, a byte replaced,
  padding dropped or added, two encodings joined, a random string
  over the alphabet; for base32 one case in fifty at a hostile depth)
  and asks internal/goref/base64 and internal/goref/base32 (new) for
  EncodeToString and DecodeString's bytes or error text; for Std,
  Bytes.to_base64 and Bytes.from_base64 are checked too. Planted
  bugs (base64: a stray symbol's offset, padding left off, the offset
  of a missing second pad; base32: one pad short, \r kept, two error
  offsets) failed it at cases 2, 1, 51, 1, 9, 13 and 2 of 3,000. Its
  byte generator pushes at least one byte a run: with zero allowed,
  shrinking (whose draws past the recording are 0) looped to 53 GB
  (gotchas/property-gen-loop-stalls-on-zero.md, task #848).
  base64fuzz_test.go (327 lines) and base32fuzz_test.go (123 lines)
  are removed, their seed 1 corpora frozen; bxCorpusCurrent, which the
  remaining harnesses share, moves to corpuscurrent_test.go.

  Stage F, crc32 and crc64 (2026-11-24, task #816): a property test in
  std/crc32_test.xo and in std/crc64_test.xo ports the harnesses'
  generator (0 to 600 bytes, a fifth 0 to 16, a tenth up to 9,000, from
  runs, text and 0x00 0xff pairs; a split point, a chunk size, and one
  case in eight a hostile start) and asks internal/goref/crc32 and
  internal/goref/crc64 (new) for the checksums and Update from the
  start; update from a split, from 0 and in chunks is checked against
  the checksum. Planted bugs (crc32: an IEEE start masked to 31 bits, the three way join unshifted, the last tail byte dropped, the table loop shifting by 7; crc64: an ISO start masked to 32 bits, NVMe summed as ECMA, ECMA's byte loop shifting arithmetically) failed it at cases 1, 2, 4, 1, 1, 1 and 1 of 3,000.
  crc32fuzz_test.go (240 lines) and crc64fuzz_test.go (223 lines) are
  removed, their seed 1 corpora frozen.

  Stage F, tabwriter and html (2026-11-24, task #816): std/tabwriter_test.xo
  (new) ports the harness's writers (every pad byte and flag sum) and
  texts of cells (UTF-8, invalid and cut runes, escapes, HTML, empty
  cells) written in random pieces, and asks internal/goref/tabwriter
  (new; the writer and piece lengths a header line of the input) for
  what Go's Writer wrote. Planted bugs in std/tabwriter.xo (an empty column with a tab kept discardable, a tab cell width rounded down, the Debug bar skipped before the second cell, UTF-8 counted by bytes, an escape counted one wide, an entity counted zero wide) failed it at cases 1, 5, 5, 1, 22 and 13 of 3,000.
  std/html_test.xo gains a property test over the harness's entity
  alphabet, hostile numeric references and changed texts, asking
  internal/goref/html (new) for EscapeString and UnescapeString.
  Planted bugs (U+009F not replaced, &#0; kept as NUL, a three byte reference consumed, hex F not a digit, a legacy name one shorter, escape_string's fast scan missing >) failed it at cases 6, 5, 1, 6, 6 and 2 of 3,000.
  tabwriterfuzz_test.go (191 lines) and htmlfuzz_test.go (224 lines)
  are removed, their seed 1 corpora frozen.

  Stage F, regexp (2026-11-24, task #816): std/regexp_test.xo gains a
  property test porting the harness's patterns (RE2 pieces to depth 3,
  one in eight with a mistake put in at a rune boundary, now also a
  count past 1000 as min or max) and four inputs each, asking
  internal/goref/regexp (new) for the error code and expression or the
  first match, every match's submatch indexes, the split and the
  replacement. Planted bugs (split dropping an empty first match, the
  tail kept one short, lazy repeats greedy, {2,1} accepted, a repeat
  error's expression cut, _ not a word character) failed it at cases
  1, 1, 15, 82, 5 and 25 of 3,000; one planted bug, a min of 1001
  let through the parser's first check, is equivalent (the repeat's
  own check rejects it with the same error). regexpfuzz_test.go (253
  lines) is removed, its seed 1 corpus frozen.

  Stage F, htmlent (2026-11-24, task #816): std/htmlent_test.xo gains a
  property test over the tables' names and changed names (cut short, a
  letter's case flipped, a byte added, the ; dropped or added, random
  letters), asking internal/goref/html's new kind ent for what Go's
  UnescapeString makes of & and the name, and "" outside the tables.
  The harness's text of references moves to std/html_test.xo (std/html
  imports std/htmlent, so htmlent's tests cannot use it): the legacy
  names, every two rune name and one in forty of the rest, numeric
  references in decimal and hex with hostile digits, unescaped and
  escaped as Go's. Planted bugs (nbsp; as a space, the longest name
  without ; one short, a first byte range cut, the binary search's
  last slot skipped, ENTITY2's search from 1) failed it at cases 856,
  8, 52, 118 and 225 of 3,000. htmlentfuzz_test.go (275 lines) is
  removed, its seed 1 corpus frozen.

  Stage F, heap (2026-11-24, task #816): std/heap_test.xo (new) ports
  the harness's initial lists (equal keys common, Int's edges one in
  seven in the widest range) and up to 120 pushes, pops, removes,
  fixes and peeks, asking internal/goref/heap (new) for Go's answers
  and final order from heap.Init; a tracked heap given the same
  operations must report every element's last position as where it
  is. Planted bugs (from_list's first sift one short, the larger child
  taken, remove never sifting up, fix never sifting down, the right
  child read past the end, swap reporting the wrong element) failed it
  at cases 6, 1, 3, 2, 2 and 1 of 3,000; one, down swapping equal
  keys, is equivalent (only equal keys trade places, and the skipped
  sift up would need a child below its parent). heapfuzz_test.go (298
  lines) is removed, its seed 1 corpus frozen.

  Stage F, jpeg encode (2026-11-24, task #816): std/jpeg_test.xo's
  property test ports the harness's images (gray, RGBA, CMYK and YCbCr
  of every subsample ratio, at its sizes and 1 in 30 a side of 65,535
  or 65,536; noise, gradient, flat, checker and, new, flat 16 pixel
  tiles of saturated colors) at qualities -3 to 106, and asks
  internal/goref/jpeg (new) for Encode's bytes or error text. Planted bugs (the zero run limit, the 0xff stuffing, the quality clamp, the rounding of a negative coefficient, the Cb clamp, the 4:2:0 average) failed it at cases 37, 2, 2, 2, 89 and 2 of 3,000; the Cb clamp passed until the tile images were added.
  jpegencfuzz_test.go (205 lines) is removed; its corpus
  testdata/corpus/jpegenc is stdcorpus's and stays as it is.

  Stage F, hpke (2026-11-24, task #816): std/hpke_test.xo (new) ports
  the harness's cases (every KEM, KDF and AEAD identifier, the key pair
  from drawn IKM, the encapsulated key, a ciphertext, the info or the
  additional data changed, or the messages swapped; export lengths at
  either side of the HKDF limits; a changed public key), with std/hpke's
  Sender on a seeded Rand in place of Go's (testing/cryptotest needs a
  Go test), and asks internal/goref/hpke (new) for Go's NewRecipient,
  both Opens, Export and NewPublicKey. Planted bugs (the nonce's sequence shift, the HKDF length limit one over, the one stage key schedule's info length, the ChaCha20 error text taken for AES-128, a long hybrid public key accepted, the info hash cut) failed it at cases 13, 8, 13, 4, 10 and 4 of 3,000.
  hpkefuzz_test.go (249 lines) is removed; it had no corpus.

  Stage F, fnv (2026-11-24, task #816): std/fnv_test.xo (new) ports the
  harness's generator (0 to 600 bytes, a quarter 0 to 8, from runs,
  text and 0x00 0xff pairs; a split point; one case in eight a hostile
  start and 128 bit state) and asks internal/goref/fnv (new) for the six
  sums and Go's Write on each hash restored to the state; each update
  from the split is checked against the sum. Planted bugs (the 128 bit prime's shift one short, FNV-1a's 64 bit step on 7 bit bytes, a 128 bit state read as 7 bit bytes, FNV-1's 32 bit step adding the byte, FNV-1's 128 bit step or-ing it, the high product's input losing its top bit) failed it at case 1 of 3,000 each.
  fnvfuzz_test.go (283 lines) is removed, its seed 1 corpus frozen.

  Stage F, lzw (2026-11-24, task #816): the property test is in
  std/testing_test.xo, since std/testing uses std/compress through
  std/http (a std/compress test of Gen would cycle). It ports the
  harness's generator (an order, a literal width with Go's range errors,
  data up to 9,000 bytes that fills and resets the code table, a byte too
  large, half the time the first past the width; the stream unchanged, cut, a bit flipped, bytes after the end
  code, or random; one case in 40 a hostile width or depth) and asks
  internal/goref/lzw (new) for Go's encoding and decoding; a stream that
  decodes is checked with max_size one byte short. Planted bugs (the MSB and the LSB encoders' table reset one code early, a byte one past the width accepted, the decoder's KwKwK code refused, the code width stopping at 11 bits, max_size one byte over) failed it at cases 112, 54, 32, 2, 8 and 2 of 3,000.
  lzwfuzz_test.go (335 lines) is removed, its seed 1 corpus frozen.

  Stage F, compress (2026-11-24, task #816): the gzip, DEFLATE and zlib
  property test is in std/testing_test.xo too. It ports the harness's
  generator (streams std writes at levels -2 to 9, unchanged, cut or with
  a bit flipped; a level 6 stream's dynamic header bits changed; one to
  four hand-built stored, fixed Huffman, random dynamic or reserved
  blocks with bad LEN and NLEN, reserved symbols and distances, far
  distances and no end; zlib and gzip wrappers right or wrong in each
  field, a second member, trailing bytes) and asks
  internal/goref/compress (new) for Go's write and one-shot read; a
  Decompressor in chunks, a Compressor in chunks and max_size one byte
  short are checked locally. Planted bugs (a corrupt input offset one
  past, the gzip FHCRC and the zlib Adler-32 not checked, a gzip name of
  5 bytes too long, the max_size text one over, a stored block's NLEN
  written wrong) failed it at cases 2, 4, 11, 75, 1 and 5 of 3,000.
  compressfuzz_test.go (585 lines) is removed, its seed 1 corpus frozen.

  Stage F, archive (2026-11-24, task #816): the untar and unzip property
  test is std/archive_test.xo. It ports the harness's generator and
  mutations (hand-built tar headers with hostile numeric fields, every
  magic and type flag, PAX and GNU long name records, a prefix, a bad
  checksum; tar cut, a header byte changed with the checksum recomputed,
  hostile base-256 sizes, trailing bytes, no end; zip cut, bit flips,
  central directory, local header and end record fields, a prefix) and
  asks internal/goref/archive (new, archiveref_test.go's reference moved)
  for Go's archive/tar and archive/zip answers. The harness's archives
  came from Go's tar.Writer and zip.Writer; here they come from
  archive.tar and archive.zip, with hand-built headers for what those do
  not write (GNU, link and device entries), Unix modes written into the
  central directory and the data descriptor flag toggled with a wrong
  CRC. Planted bugs (a `../` path kept, the reader's mode masked to
  0o777, base-256 sign bits ignored, the zip CRC unchecked without a data
  descriptor, the not-a-file message changed, the checksum field read one
  byte off) failed it at cases 29, 4, 30, 172, the first and 710 of
  3,000. archivefuzz_test.go and archiveref_test.go (730 lines) are
  removed, the seed 1 corpus frozen.

  Stage F, pem (2026-11-24, task #816): the property test is in
  std/testing_test.xo, since std/testing uses std/x509 through std/tls.
  It ports the harness's generator (one to three blocks of four Ed25519
  certificates Go made, kept as DER constants, other types and bytes,
  line widths, CRLF, white space, headers, a wrong END; then up to two
  changes, the hostile headers among them) and asks internal/goref/pem
  (new) for encoding/pem.Decode's certificates through
  x509.ParseCertificate. Six bugs planted in pem_next (BEGIN off a line start, a header count, text after END, the padding count, tab white space, a digit after padding) fail at cases 161, 1715, 20, 1, 6 and 469 of 3000 on arm64.
  pemfuzz_test.go (293 lines) is removed, its seed 1 corpus frozen.

  Stage F, mime (2026-11-24, task #816): the property test is in
  std/testing_test.xo, since std/testing uses std/mime through std/http.
  It ports the harness's tables and generator (a Content-Type of a type
  and 0 to 3 parameters, cut, a byte changed or a hostile continuation
  index; format_media_type's names and values, plus one non-ASCII value
  with ' * % that the harness lacked; a sniffing signature with text or
  binary filler, cut; an extension) and asks internal/goref/mime (new)
  for Go's mime and net/http answers. The old harness took
  parse_media_type's and type_by_extension's answers from the Go
  backend's std/rt, so this is the first check of them against Go. A
  header whose RFC 2231 escapes decode to bytes that are not UTF-8 is not
  asked (std/mime leaves such a value out; Go keeps it). Planted bugs
  (content after the subtype accepted, a duplicate parameter accepted,
  the RFC 2231 encoder not escaping ', the GIF89a signature changed,
  newline not leading space when sniffing, upper case extensions not
  lowered) failed it at cases 25, 36, 16, 129, 178 and 8 of 3,000.
  mimefuzz_test.go (332 lines) is removed, its seed 1 corpus frozen.

  Stage F, mail (2026-11-24, task #816): std/mail_test.xo's property test
  ports the harness's tables and generator (addresses from display names
  plain, quoted, RFC 2047 encoded or malformed and specs quoted, dotted,
  literal or broken, cut, a byte changed or a hostile digit run; lists of
  1 to 3 with groups; header blocks of odd, folded or broken lines in LF
  or CRLF; dates Go takes and refuses) plus tabs in addresses and two
  digit years at the 1969 pivot, which the harness lacked, and asks
  internal/goref/mail (new; the local zone pinned to UTC, as the
  harness did) for Go's net/mail answers. Planted bugs (a double dot
  accepted, iso-8859-1 words not decoded, the year pivot at 70, groups
  not parsed, a tab not skipped as space, an empty header block not an
  error) failed it at cases 2, 46, 24, 26, 191 and 159 of 3,000.
  mailfuzz_test.go (430 lines) is removed, its seed 1 corpus frozen.

  Stage F, xml (2026-11-24, task #816): std/xml_test.xo's property test
  ports the harness's tables and generator (a prolog and a root of up to
  three levels from good and bad names, attributes and text, a second
  root one in ten; cut, a byte changed, a hostile character reference or
  elements nested 1 to 100 deep) plus U+FFFE and U+FFFF in text, which
  the harness lacked, and asks internal/goref/xml (new) for Go's
  Decoder.Token, Token with Strict false and HTML's autoclose and
  entities, and RawToken; each mode is also read through a Reader, which
  must agree and repeat its error. The harness's coverage check (each
  decoder part reached) is not kept. Planted bugs in std/native/xml.xo
  (U+FFFE taken as a Char, U+0001 taken, a character reference past
  U+10FFFF taken, HTML entities in strict mode, an unquoted attribute
  value in strict mode, the mismatched end tag's error text) failed it at
  cases 23, 50, 38, 174, 57 and 37 of 3,000. Two other planted bugs (the
  surrogate range, \r out of range) cannot fail: a Str holds no
  surrogate and \r becomes \n before the check. xmlfuzz_test.go (372
  lines) is removed, its seed 1 corpus frozen.

  Stage F, netip (2026-11-24, task #816): the property test is in
  std/testing_test.xo, since std/testing imports std/netip. It ports the
  harness's generator (IPv4 with 3 to 5 fields, leading zeros, big and
  empty octets and hostile digits; IPv6 with groups of 0 to 5 hex digits,
  "::", an embedded IPv4 and a zone; prefixes, host:port forms and 0 to
  20 raw bytes, each cut or a byte changed) plus whole addresses at the
  edges of 10/8, 172.16/12, 192.168/16 and 169.254/16, which the harness
  drew too rarely for 3,000 cases. It asks internal/goref/netip (new)
  for Go's ParseAddr with every accessor, Prefix, WithZone, Next and
  Prev, ParsePrefix with Masked, Contains and Overlaps, ParseAddrPort,
  net's SplitHostPort with JoinHostPort, AddrFromSlice and Compare.
  Planted bugs in std/netip.xo (172.16/12 masked as /13, fc00::/7 as
  /8, 169.255 link-local, port 65536 taken, overlaps true across
  families, a leading zero octet taken, the too-many-colons error text)
  failed it at cases 233, 971, 309, 451, 93, 9 and 10 of 3,000.
  netipfuzz_test.go (437 lines) and its Xo client scripts/netipdiff are
  removed; the harness kept no corpus.

  Stage F, binary (2026-11-24, task #816): std/binary_test.xo's property
  test ports the harness's generator (values small, near a power of two,
  the hostile Ints and varint edges, or any word shifted down, negated or
  not; bytes from Go's varints cut short or not, the 10 byte forms in
  range and overflowing, runs and random bytes, at an offset) and asks
  internal/goref/binary (new) for Go's puts in both orders, AppendUvarint,
  AppendVarint, the reads ("-" past the end), Uvarint and Varint. Planted bugs (a tenth byte of 2 accepted, an 11 byte varint read, the encoder's loop signed, varint's zig-zag a logical shift, get_varint's sign flip wrong, get_i16_le sign extended at bit 15, a read that fits at the end refused) failed it at cases 165, 68, 4, 4, 11, 1 and 23 of 3,000.
  binaryfuzz_test.go (277 lines) is removed, its seed 1 corpus frozen.

  Stage F, gif (2026-11-24, task #816): std/gif_test.xo's property test
  ports the harness's generator (1 to 3 frames written by encode_all with
  global or local palettes, delays, disposal methods and loop counts,
  mutated 3 in 4: a bit flipped, a byte set, cut, a block length marked,
  bytes inserted, a header field set; the version headers Go quotes; a
  hostile screen, offset or size) plus a one frame stream written by hand
  at the edges Go's encoder never writes (the frame one pixel past the
  screen, interlaced, pixels one past the palette, a literal width of 1
  to 12), which the harness lacked, and asks internal/goref/gif (new) for
  Go's DecodeAll, Decode and DecodeConfig and, new, EncodeAll of what
  DecodeAll gave against encode_all. Planted bugs in std/native/gif.xo
  (the disposal mask, frame bounds one past the screen, a pixel equal to
  the palette length, the interlace pass steps, the loop count's high
  byte, a literal width of 9, a missing image's error text) failed it at
  cases 674, 116, 15, 298, 35, 392 and 221 of 3,000; without the hand
  written streams three of them passed. giffuzz_test.go (407 lines) is
  removed, its seed 1 corpus frozen.

  Stage F, png (2026-11-24, task #816): std/png_test.xo (new) ports the
  harness's generator (files built chunk by chunk with valid CRCs: every
  color type and bit depth, valid and not, interlace, hostile 32 bit sizes,
  PLTE and tRNS of any length, IDAT split, cut, padded or a bit flipped,
  filter bytes out of range, missing IEND or IDAT, trailing bytes) plus
  images std/png encoded (Gray, NRGBA, RGBA64, Paletted), cut or a bit
  flipped, and asks internal/goref/png (new) for Go's Decode, DecodeConfig
  and, new, Encode of the decoded image. The Encode check found a std/png
  bug: an RGBA64 channel over its alpha made encode fault and `at` carry
  into the next channel; both now wrap as Go's uint16 and uint8 (a unit
  test fails before the fix). Planted bugs (Paeth's tie to b, Average's
  first pixel without the halving, pass 3's y offset, PLTE longer than the
  bit depth allows, a 257 byte tRNS, a filter method error's text, the
  uint16 wrap widened) failed it at cases 23, 1, 13, 403, 400, 71 and 8 of
  3,000. pngfuzz_test.go (489 lines) is removed, its seed 1 corpus frozen.
  Stage F, timego (2026-11-24, task #816): std/timego_test.xo's property
  test ports scripts/stdcorpus/timego.go's generator (its 45 layouts, an
  instant from 1677 to 2262 or near a boundary, UTC or a fixed zone, the
  formatted text parsed back, changed one time in three: a digit run set
  to a field's bound or made hostile, a byte replaced, deleted or
  inserted, or cut) and asks internal/goref/timego (the removed
  internal/stdtest/timeref oracle) for Go's Format and Parse. It found a
  bug: a zone offset out of range behind a bad sign ("x2500") read as
  "expected time zone offset", where Go names the field out of range;
  fixed, with a unit test. Planted bugs (the two digit year pivot at 70,
  hour 24 accepted, 12 AM as 13, PM from hour 13, the year not taken
  mod 100, yday padded with spaces) failed it at cases 837, 167, 390,
  541, 87 and 295 of 3,000; the RFC 3339 fast path accepting minute 60
  is caught by a unit test (the generator reaches it too rarely).
  timegofuzz_test.go, the generator and its map entry are removed, the
  corpus frozen (stdcorpus -check no longer regenerates it).

  Stage F, asn1 (2026-11-24, task #816): std/asn1_test.xo's property
  test ports scripts/stdcorpus/asn1.go's generator (its 18 kinds of DER
  value nested to depth 4, changed two times in five: a bit flipped, a
  byte replaced, cut, or the first length made long form; one in eight a
  hostile value: SEQUENCEs nested to hostile depths, one past the limit,
  long form lengths, hostile INTEGERs, base 128 runs maybe unended, a BIT
  STRING pad of 7 or 8 over zeros) plus UTCTime years from 1950 to 2049,
  and asks internal/goref/asn1 (new; the generator's tree walk, which
  applies Go's maxDecodeDepth of 10,000 itself, since Unmarshal into a
  RawValue does not descend) for Go's Unmarshal and Marshal, BitString,
  ObjectIdentifier and explicit tags. Planted bugs (a long form length
  of 127 accepted, a base 128 0x80 lead byte allowed, SET OF unsorted, a
  negative INTEGER's minimal check dropped, a pad of 8, the UTCTime
  pivot at 49, the OID first arcs split at 40, depth 10,001) failed it at
  cases 311, 228, 6, 28, 185, 2188, 143 and 252 of 3,000.
  asn1fuzz_test.go, the generator and its map entry are removed, the
  corpus frozen.

  Stage F, protobuf (2026-11-24, task #816): std/native/protobuf_test.xo
  ports scripts/stdcorpus/protobuf.go's generator (wire fields with padded
  varints, hostile lengths and groups to depth 3, cut or changed bytes,
  group chains around the 10,000 recursion limit, the curated wire cases,
  M, S, R and O messages both ways with S.fl's signaling NaNs quieted as
  dynamicpb does, the append, size, zigzag and field number checks) and
  asks internal/goref/protobuf (internal/stdtest/protoref moved, reading
  `ID KIND HEX` lines) for Go's protowire and dynamicpb answers. Planted
  bugs (a tenth varint byte of 2, field number 0 accepted, the recursion
  limit one deeper, a length one past the end, zigzag without the
  negation, a fixed32 of three bytes) failed it at cases 1457, 943, 5, 68,
  38 and 522 of 3,000. protobuffuzz_test.go (41 lines) and the generator
  are removed, the seed 0 corpus frozen.

  Stage F, image (2026-11-24, task #816): std/image_test.xo's two
  property tests replace scripts/stdcorpus/image.go's fixed tables with
  drawn ones: colors (premultiplied, edges often) through every model
  and conversion, the color types, the channel functions, palettes with
  repeats, and images of every model (YCbCr in all six ratios) of 1 to 6
  by 1 to 5 pixels for At, Set, SubImage (with Xo's crop checked against
  it), the RGBA and NRGBA conversions, Draw, DrawMask, Uniform fills and
  Floyd-Steinberg over rectangles inside, clipped, inverted or hostile,
  plus Image.scale with each of the four kernels. They ask
  internal/goref/image (new: image, image/color and image/draw) and
  internal/goref/imagescale (scripts/stdcorpus/imagescaleoracle moved,
  still its own module for golang.org/x/image v0.46.0). Both build
  rectangles as given, not with image.Rect, which swaps inverted corners
  where std/image's Rect is empty; x/image's kernel scalers panic on a
  negative size, where std/image leaves the destination unchanged, so
  imagescale answers that. Half the draw rectangles fall inside the
  image and half the offsets are 0: with only random ones, Floyd-Steinberg
  disabled outright first failed at case 251. Planted bugs (gray's
  rounding at 1 << 14, YCbCr to RGB's cr factor, palette ties to the
  last entry, an empty SubImage not empty, the Floyd-Steinberg right
  weight 6, DrawMask Over's divisor 65536, nearest neighbor sampling off
  the pixel center, the CatmullRom kernel) failed them at cases 1730,
  57, 1, 340, 1601, 1089, 1 and 37 of 3,000. imagefuzz_test.go, the
  generator (1,252 lines) and its map entry are removed, the corpus
  frozen.

  Stage F, big (2026-11-24, task #816): std/testing_test.xo's property
  test (std/testing imports std/big, so the test lives on that side, as
  mime's) draws what scripts/stdcorpus/big.go generated: operands of up
  to 1,500 bits with runs of ones and zeros and both signs for every
  BigInt operation, primes and products of two, operands shifted past
  Karatsuba's 40 words (with only the generator's sizes, a planted
  Karatsuba bug survived 3,000 cases), consecutive Fibonacci numbers and
  shared factors for gcd, moduli of 1 and 2 and zero operands, parse on
  the corpus texts, the hostile digits and hex and refused bases, and
  jacobi. It asks internal/goref/big (new). Planted bugs (a negative
  rsh not rounded down, jacobi's sign for a negative modulus, mod_inverse
  of 0 modulo 1, exp's sign for an odd exponent, Karatsuba's low half,
  base 63 accepted, the Lucas parameter search cut short) failed it at
  cases 342, 118, 2251, 121, 404, 2443 and 124 of 3,000. bigfuzz_test.go
  and the big generator are removed (bigRand stays for bigfloat and
  bigrat), the corpus frozen.

  Stage F, template (2026-11-24, task #816): std/template_test.xo's
  property test draws what scripts/stdcorpus/template.go generated
  (pipelines, builtin functions, if, with, range with break and continue,
  variables, trim markers, define, block, template, bad syntax, the
  hostile dictionary's numbers as literals but never where range or a
  variable can reach them) and named sets for render_named, and asks
  internal/goref/template (new; the generator's data conversion and its
  slice that keeps a Str valid move there). Two biases came from planted
  bugs that survived 3,000 cases: printf takes one to three arguments
  (MISSING and EXTRA), and a comparison repeats its operand one time in
  four (lt on equal Ints). Planted bugs (Int truth, the index bound, the
  left trim marker, missingkey=error on a map, lt, html's quote escape,
  printf's MISSING) failed it at cases 397, 204, 269, 44, 1214, 613 and
  133 of 3,000. templatefuzz_test.go and the generator are removed, the
  corpus frozen.

  Stage F, xmlcodec (2026-11-24, task #816): std/xmlcodec_test.xo's
  property test draws what scripts/stdcorpus/xmlcodec.go generated
  (documents for parse_root, attr_of and direct_text, build rows of
  paths, leaves, character data and comments, checked against the
  Writer too, strings for int_of, float_of and bool_of, floats for
  float_text, the hostile numbers and depths). derive Xml cannot be
  tested inside std/xmlcodec (the code derive generates imports it back,
  XO0604), so std/testing_test.xo's second test draws xmlderive.go's
  XBasic documents, cut or hostile, for decode and encode_value; a
  document Go's Decoder rejects is kind derive_bad (the syntax error
  wins, std.md 34). Both ask internal/goref/xmlcodec (new). Planted bugs
  (the printer's parent stack trimmed to one, leaf text not escaped,
  "True" refused, the digit 9 refused, float_text's ".0" kept, prefixed
  attributes skipped, direct text trimmed) failed the helpers test at
  cases 8, 8, 1089, 45, 1, 98 and 110 of 3,000, and the derive test at
  151, 3, 4 and 4 for the four it reaches. xmlcodecfuzz_test.go and the
  xmlcodec, xmlderive and xml generators are removed (the xml decoder
  part was ported in the xml stage; xoFloat moves to strconv.go), both
  corpora frozen.

  Stage F, rsa (2026-11-24, task #816): std/native/crypto_test.xo's
  property test builds what rsafuzz_test.go built (no generator or corpus
  in scripts/stdcorpus) for a fixed 2048-bit key held by the test and by
  internal/goref/rsa (new): every ciphertext length from 0 to k + 2, OAEP
  (SHA-1, SHA-256, SHA-512, labels) and PKCS #1 v1.5 blocks made by hand
  with std/big, valid then changed or broken at each padding check, and
  ciphertexts at and around the modulus, plus a valid ciphertext plus the
  modulus. The harness drew a fresh key and Go's own randomized
  ciphertexts; the property test makes every valid ciphertext by hand
  from Gen draws so a failure replays. Planted bugs in
  native/llrt/rsa.xo (OAEP's first byte check, its label hash check, a
  nonzero byte before the separator, the message offset, the eight byte
  PKCS #1 padding minimum, the 0x02 head, the first zero) failed it at
  cases 18, 104, 19, 7, 306, 44 and 1 of 3,000. Two planted bugs are
  equivalent and pass: dropping ciphertext_in's below-the-modulus check
  (private_op's m^e = c check refuses it) and allowing one byte past k
  (bigmod.from_bytes refuses it). rsafuzz_test.go is removed.

  Stage F, multipart (2026-11-24, task #816): the property test is in
  std/testing_test.xo, since std/testing uses std/multipart and a
  multipart test cannot use std/testing (XO0604). It ports the harness's
  generator (boundaries, a preamble, 0 to 4 parts of odd, folded,
  repeated or broken headers in LF or CRLF with dispositions, names and
  file names plain, quoted, RFC 2231 encoded or hostile, quoted-printable
  and plain data around the 4,096 byte buffer, an epilogue, cut or a byte
  changed) and TestMultipartSkipQP's body, plus forms of 999 to 1,002
  parts in one newline (either side of ReadForm's limit), header values
  ending in tabs and file names ending in a slash, which the harness
  lacked, and asks internal/goref/multipart (new) for Go's
  Reader.NextPart and ReadForm answers; a form whose disposition is not
  UTF-8 goes as a parse (Go's FormName keeps the bytes, std/mime drops
  the value). Planted bugs (1,001 parts accepted, tabs not trimmed from
  a header value, quoted-printable matched by case, trailing slashes kept
  in a file name, every disposition taken as form-data, a 4,095 byte
  buffer) failed it at cases 1535 (of 20,000), 18, 2, 21, 2 and 258 of
  3,000. multipartfuzz_test.go (517 lines) and its Xo side
  scripts/multipartdiff are removed; the harness kept no corpus.


  Stage F, ui (2026-11-24, task #816): std/ui_test.xo's property test
  ports the harness's generator (views to depth 3 of text and elements
  over 19 tags, void ones among them, whose text and attribute values
  join 0 to 5 hostile pieces: markup, quotes, entities, schemes in every
  case, tabs and newlines inside "javascript", C0 controls, Unicode
  spaces, ':' '/' '?' '#'; schedules of 2 or 3 clients over a server
  with max_batch 1 to 5: sends, syncs, replies lost, reloads,
  compactions, a sent value 1 in 4 a hostile int) and asks
  internal/goref/ui (new) for the HTML Go's html.EscapeString and std/ui's
  URL rule give, the rule itself checked against the scheme a browser
  reads (WHATWG: C0 and space trimmed, tabs and newlines removed), and
  for the model replaying every client's Msgs once in the order the
  server took them. Planted bugs in std/ui.xo (javascript allowed,
  the '/?#' before ':' test flipped, no trim before the scheme, br not
  void, text unescaped, the server's next-seq check loosened, compaction
  counting one entry short) failed it at cases 717, 91, 294, 105, 8, 1
  and 1 of 3,000. A plain test renders views nested to
  testing.hostile_depths(). uifuzz_test.go is removed; it had no corpus.

  Stage F, cbor (2026-11-24, task #816): std/cbor_test.xo's property test
  ports the harness's byte level generator (heads one time in four wider
  than the shortest, indefinite lengths, floats of every width with their
  specials, tags, simple values, repeated map keys, text that is not
  UTF-8; one in three mutated; the hostile lengths and depths) plus lone
  heads with a reserved or indefinite additional information of every
  major type, which the harness reached only by chance. fxamacker's
  answers are not all exact (no diagnostic for an indefinite item, no
  deterministic encoding when a tag, undefined or NaN changes meaning, no
  repeated key answer for such keys), so internal/goref/cbor (new, its
  own module for fxamacker/cbor/v2) takes std's answers with the item and
  checks them by the harness's rules; the round trip is std's own check.
  internal/stdtest/cborref stays for scripts/stdcorpus. Planted bugs
  (0x3f well formed, repeated keys not refused, text not checked as
  UTF-8, Infinity's sign swapped, trailing bytes taken by well_formed, a
  head of 23 not in its shortest form) failed it at cases 496, 108, 136,
  140, 8 and 39 of 3,000. cborfuzz_test.go (567 lines) is removed, its
  seed 1 corpus frozen.

  Stage F, jpeg (2026-11-24, task #816): std/jpeg_test.xo's property test
  ports the harness's segment level mutator (bits flipped, cut, segments
  dropped, repeated or swapped, frame sampling factors, ids and table
  selectors, the scan's spectral selection and successive approximation,
  restart intervals and markers, segment lengths, Huffman counts,
  quantization entries, Adobe and JFIF bytes, garbage between segments)
  over Go's image/testdata images and images encode writes as Go does,
  plus scan component bytes one time in two at the edges of the table
  selector ranges, and internal/goref/jpeg's new dec kind checks decode
  and decode_config against Go's Decode and DecodeConfig. The seeds are
  in std/testdata/jpeg (Go's 26 images, BSD, with Go's LICENSE): std test
  files could not embed before, as load_std never expanded embed
  constants, so compiler/check now expands the std module under test's
  test file's embeds, relative to the std library directory. Planted bugs
  in std/jpeg.xo (a Huffman table of 257 codes, a Ta of 4, successive
  approximation Ah past Al + 1, spectral selection to 64, the Adobe
  transform's test, the restart interval's low byte, repeated component
  ids) failed it at cases 1756, 2153, 155, 1505, 1068, 1 and 93 of 3,000;
  without the selector bias the Ta mutant passed. A sampling factor sum
  of 11 is not reachable past Go's SOF checks (that mutant is
  equivalent). jpegfuzz_test.go (559 lines) is removed, its seed 1 corpus
  frozen.

  Stage F, json (2026-11-24, task #816): std/testing_test.xo's json test
  (there, as std/testing reaches std/json through std/http) ports the
  harness's generator (numbers, strings with escapes, surrogates and
  hostile UTF-8, white space, nesting to 120 and the hostile depths
  around 10,000, cut, a byte changed, trailing data), its typed records
  (a record of three Option fields, one of one, Map[Str, Int]) and its
  Time, Bytes and Duration record, and asks internal/goref/json (new) for
  encoding/json's Unmarshal, Compact and typed answers. The typed checks
  use decode_go, Go's null and missing field rules (decision 0553); the
  strict decode must agree wherever the text holds no null. Two fixes to
  the reference came out of the port: an upper case key is left out of
  the typed keys (exact match is the default, decision 0550, covered by
  jsonfold_test.go), and the Time range is Int nanoseconds to the
  nanosecond (decision 0364), not the harness's 1678 to 2261 years,
  which a 1677-10-01 time fell outside. The duration units gained U+03BC
  and refused units. Planted bugs (control byte 31 taken in a string, the
  depth limit two over, a low surrogate's end, `\/` refused, -2^63 - 1
  read as an Int, an hour of one nanosecond more, U+03BC refused) failed
  it at cases 2399, 58, 85, 43, 27, 155 and 393 of 3,000; a lone low
  surrogate's U+FFFD is equivalent (push_rune maps every surrogate). The
  harness's coverage floors (jfCoverage) have no property test form.
  jsonfuzz_test.go (737 lines) is removed (runFuzzDir and jfPick moved to
  fuzzdir_test.go), its seed 1 corpus frozen.

- **G** third-party references (13 harnesses whose oracle dir is in
  scripts/stdcorpus): each oracle dir shrinks to an `internal/goref`
  program within item 7's target, the generation half moves to the Xo
  target.
- **H** peer references (17 harnesses, item 9), after std/net's loopback
  listener serves drawn bytes.
- std/go's harness (gofuzz) is not ported: std/go builds only on the Go
  backend (0248) and goes with ADR 0746.

At the end, of the about 100,800 lines above, the Go left is the
reference programs: at most 150 lines for each of about 70 modules
(10,500 at most), plus internal/hostile until stage H removes its last
user.

Every harness (Go lines at c3dad9607a; "Go package" lists the imports
the harness compares against; an oracle or generator in scripts/stdcorpus
counts in its own row above):

| Harness (internal/stdtest) | Go lines | Kind | Expected values from | Stage |
|---|---|---|---|---|
| amqptestfuzz | 453 | Xo | invariants of the fake broker | E (done) |
| backofffuzz | 203 | Xo | a model of the documented delays | E (done) |
| bufiofuzz | 366 | Xo | a model reader written in the harness | EE (done) |
| clifuzz | 292 | Xo | parse invariants and a model | E (done) |
| debugfuzz | 123 | Xo | the documented profile routing rules | E (done) |
| dequefuzz | 240 | Xo | a List model | D (proof) |
| float16fuzz | 352 | Xo | bit rules from IEEE 754 (std/float16 doc) | EE (done) |
| gguffuzz | 730 | Xo | its reference parser (ggParse) ports to Xo; mutated half is invariants | E (done) |
| logfuzz | 329 | Xo | an Xo model of encoding/json (std/json is the code under test) | E (done) |
| pathfuzz | 179 | Xo | a model of the documented rules | E (done) |
| ptyfuzz | 267 | Xo | invariants of the fake terminal | E |
| regionfuzz | 290 | Xo | byte reads via std/binary | E (done) |
| safetensorsfuzz | 573 | Xo | its reference parser ports to Xo (std/json for the header) | E (done) |
| ssefuzz | 441 | Xo | a model of the event stream rules | | E (done) |
| taskfuzz | 305 | Xo | a scheduler model | E (done) |
| timefuzz | 346 | Xo | calendar arithmetic model | E (done) |
| tlsfuzz_change | 21 | Go ref | helper of tlsfuzz (goes with it) | H (peer) |
| tracefuzz | 646 | Xo | a model of the documented ring (no Go counterpart) | E (done) |
| uniclassfuzz | 300 | Xo | Unicode tables already in std | E (done) |
| tomlfuzz | 510 | data | the official toml-test suite is data: its cases become corpus files, no Go program | E (done) |
| adler32fuzz | 230 | Go ref | Go package encoding, encoding/binary, hash/adler32 | D (proof) |
| amqpfuzz | 155 | Go ref | oracle program amqporacle (scripts/stdcorpus) shrinks to a reference program | H (peer) |
| archivefuzz | 581 | Go ref | Go package archive/tar, archive/zip, compress/gzip, encoding/binary | F |
| asn1fuzz | 43 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers ||  F (done) |
| base32fuzz | 123 | Go ref | Go package encoding/base32 | F (done) |
| base64fuzz | 327 | Go ref | Go package encoding/base64 | F (done) |
| bcryptfuzz | 32 | Go ref | oracle program bcryptoracle (scripts/stdcorpus) shrinks to a reference program | G |
| bigfuzz | 45 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | F (done) |
| binaryfuzz | 277 | Go ref | Go package encoding/binary | F (done) |
| cborfuzz | 567 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | F (done) |
| compressfuzz | 585 | Go ref | Go package compress/flate, compress/gzip, compress/zlib, encoding/binary, hash/adler32, hash/crc32 | F |
| cookiejarfuzz | 45 | Go ref | oracle program psloracle (scripts/stdcorpus) shrinks to a reference program | G |
| corpusfuzz | 134 | Go ref | oracle program brotlioracle,charsetoracle,embedoracle,fakenetoracle,htmlparseoracle,htmltokoracle,metricsoracle,migrateoracle,protodescoracle,protoparseoracle,prototextoracle,protowktoracle,psloracle,sqliteoracle,termoracle (scripts/stdcorpus) shrinks to a reference program | G |
| crc32fuzz | 240 | Go ref | Go package hash/crc32 | F (done) |
| crc64fuzz | 223 | Go ref | Go package hash/crc64 | F (done) |
| cronfuzz | 41 | Go ref | oracle program cronoracle (scripts/stdcorpus) shrinks to a reference program | G |
| csvfuzz | 283 | Go ref | Go package encoding/csv | F (done) |
| dnsfuzz | 728 | Go ref | Go package encoding/binary, net | H (peer) |
| fnvfuzz | 283 | Go ref | Go package encoding, encoding/binary, hash | F (done) |
| giffuzz | 407 | Go ref | Go package image, image/color, image/gif | F (done) |
| grpcfuzz | 417 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | H (peer) |
| grpchealthfuzz | 45 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | H (peer) |
| grpcreflectfuzz | 46 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | H (peer) |
| heapfuzz | 298 | Go ref | Go package container/heap | F (done) |
| hpkefuzz | 249 | Go ref | Go package crypto/hpke, testing/cryptotest | F (done) |
| htmlfuzz | 224 | Go ref | Go package html | F (done) |
| htmlentfuzz | 275 | Go ref | Go package html | F (done) |
| httpheadfuzz | 257 | Go ref | Go package net/http | F |
| httpproxyfuzz | 124 | Go ref | oracle program httpproxyoracle (scripts/stdcorpus) shrinks to a reference program | H (peer) |
| httprespfuzz | 280 | Go ref | Go package net/http, net/textproto | F |
| httpurlfuzz | 377 | Go ref | Go package net/url | F |
| idnafuzz | 35 | Go ref | oracle program idnaoracle (scripts/stdcorpus) shrinks to a reference program | G |
| imagefuzz | 44 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | F (done) |
| jpegfuzz | 559 | Go ref | Go package hash/crc32, image, image/color, image/draw, image/jpeg | F (done) |
| jpegencfuzz | 205 | Go ref | Go package hash/crc32, image, image/jpeg | F (done) |
| jsonfuzz | 737 | Go ref | Go package encoding/base64, encoding/json | F |
| jsonrpcfuzz | 336 | Go ref | oracle program jsonrpcoracle (scripts/stdcorpus) shrinks to a reference program | H (peer) |
| jwtfuzz | 32 | Go ref | oracle program jwtoracle (scripts/stdcorpus) shrinks to a reference program | G |
| lzwfuzz | 335 | Go ref | Go package compress/lzw | F (done) |
| mailfuzz | 430 | Go ref | Go package net/mail | F (done) |
| mimefuzz | 332 | Go ref | Go package mime, net/http | F (done) |
| multipartfuzz | 517 | Go ref | Go package mime, mime/multipart | F (done) |
| mysqlfuzz | 771 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | H (peer) |
| netipfuzz | 437 | Go ref | Go package net, net/netip | F (done) |
| normfuzz | 34 | Go ref | oracle program normoracle (scripts/stdcorpus) shrinks to a reference program | G |
| otlpfuzz | 120 | Go ref | oracle program otlporacle (scripts/stdcorpus) shrinks to a reference program | H (peer) |
| otpfuzz | 126 | Go ref | oracle program otporacle (scripts/stdcorpus) shrinks to a reference program | G |
| pemfuzz | 293 | Go ref | Go package crypto/ed25519, crypto/x509, crypto/x509/pkix, encoding/base64, encoding/pem, math/big | F (done) |
| pgfuzz | 641 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | H (peer) |
| pngfuzz | 489 | Go ref | Go package compress/zlib, encoding/binary, hash/crc32, image, image/color, image/png |  F (done) |
| protobuffuzz | 41 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | F (done) |
| protojsonfuzz | 49 | Go ref | oracle program protojsonoracle (scripts/stdcorpus) shrinks to a reference program | G |
| protowirefuzz | 65 | Go ref | oracle program protowireoracle (scripts/stdcorpus) shrinks to a reference program | G |
| ratefuzz | 38 | Go ref | oracle program rateoracle (scripts/stdcorpus) shrinks to a reference program | G |
| regexpfuzz | 253 | Go ref | Go package regexp/syntax | F (done) |
| rsafuzz | 315 | Go ref | Go package crypto/rand, crypto/rsa, crypto/sha1, crypto/sha256, crypto/sha512, crypto/x509, hash, math/big | F (done) |
| smtpfuzz | 731 | Go ref | Go package encoding/base64, net, net/smtp | H (peer) |
| tabwriterfuzz | 191 | Go ref | Go package text/tabwriter | F (done) |
| templatefuzz | 46 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | F (done) |
| textprotofuzz | 470 | Go ref | Go package net/textproto | H (peer) |
| timegofuzz | 41 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers |  F (done) |
| tlsfuzz | 652 | Go ref | Go package crypto/ecdsa, crypto/elliptic, crypto/tls, crypto/x509, crypto/x509/pkix, encoding/binary, encoding/pem, math/big, net, syscall | H (peer) |
| tlsfuzz_dial | 49 | Go ref | Go package net, syscall | H (peer) |
| udpfuzz | 271 | Go ref | Go package net | H (peer) |
| uifuzz | 333 | Go ref | Go package html | F (done) |
| urlfuzz | 393 | Go ref | Go package net/url | F (done) |
| urltypefuzz | 337 | Go ref | Go package net/url | F (done) |
| uuidfuzz | 37 | Go ref | oracle program uuidoracle (scripts/stdcorpus) shrinks to a reference program | G |
| wsfuzz | 571 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | H (peer) |
| x509fuzz | 598 | Go ref | Go package crypto/ecdsa, crypto/ed25519, crypto/elliptic, crypto/rsa, crypto/x509, crypto/x509/pkix, encoding/asn1, encoding/pem, math/big, net, net/netip, net/url | F |
| xmlfuzz | 372 | Go ref | Go package encoding/xml | F (done) |
| xmlcodecfuzz | 52 | Go ref | scripts/stdcorpus generator: generation moves to Xo, Go keeps the answers | F (done) |
| yamlfuzz | 40 | Go ref | oracle program yamloracle (scripts/stdcorpus) shrinks to a reference program | G |
| gofuzz | 389 | Go backend | std/go is Go backend only (0248): stays with the Go backend | none (ends with std/go) |

The wasm backend runs property tests through its own driver and gets
the corpus replay only (no `--fuzz`) until a task asks.

Status (2026-12-06, tasks #1594 and #1603): stage F closes. The Go fuzz
harnesses still in internal/stdtest are mysqlfuzz, pgfuzz and ptyfuzz
(sql and pty: the two sql corpora and the fake terminal's invariants).
The peer migrations noted `H (peer)` above go on: #1539 built the fakenet
reference and #1519 the peer fixture with std/websocket as its first user;
grpchealth, grpcreflect, mysql, pg, grpc and tls follow, each a message
decode or a replay against the same bytes (see #1519's addendum).

## Consequences

- A fuzz harness is one `_test.xo` file in one language; the expected
  answer comes from invariants, round trips, a reference written in Xo,
  or Go's package through a reference program of at most 150 lines that
  only a fresh `--ref` run starts. Plain `xo test` needs no Go.
- internal/stdtest loses its 94 harnesses, scripts/stdcorpus its
  generators and oracle dirs, scripts/stdfuzz goes; TestStdCorpora keeps
  replaying the frozen corpora.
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

- Store every case's Go answer (not only mismatches): replays more, but
  a 1,000,000 case evidence run would commit its answers; the seeds
  reproduce any of them through `--ref`.
- Keep the Go harnesses as drivers and move only generation: still two
  languages per module and the Go test binary per run.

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

## Addendum (task #2396, 2026-12-17): answers per architecture

A stored answer can depend on the architecture: Go's reference gives an
invalid operation's default NaN with the hardware's sign (negative on
x86_64, positive on arm64), and std/metrics' protobuf exposition writes a
summary sum's bits, so its corpus file recorded on arm64 failed on the
amd64 host. A corpus file may hold `want@ARCH KIND HEX ANSWER` lines
(ARCH amd64, arm64, riscv64 or wasm, the test binary's): on ARCH they
replace the plain `want` lines, and other architectures' lines are
skipped. `--ref` still writes plain lines; the per-architecture lines are
added by hand from the reference run on that architecture.

