# 0616: The testing evidence for a Proven std module

Status: Accepted (owner, 2026-11-12); section 3's aging (90 days and one minor release) superseded by 0820 (owner, 2026-12-14, task #2192: the page reads the release check's 40-executed-line rule); amended by 0769 (interop, scaling and invariant evidence), 0708 (evidence may come from linux/amd64) and 0717 (stress mark at minutes 15 to 17, memory bar on 2 of 3 runs). Proposed by Xo Lang 3, 2026-11-12, at the lead's request; the owner set std maturity to Proven as the std track on 2026-11-12). Amended by 0813 (2026-12-11): a passing stress row never goes stale.

## Context

Decision 0461 grades each std module on three axes (features, testing,
performance) and makes its level the weakest of the three. The testing
axis reaches Proven with "`--race` and load stress clean, long fuzz runs,
security reviewed where it applies (crypto, tls, http, x509)". As of
2026-11-12 (main 26534b74e, website/scripts/gen-stdcov.py) the page reads
0 Proven, 25 Solid and 62 Early of 87 modules. Testing has no Proven module:
61 Solid, 26 Early. Performance has 17 Proven and features 37.

Three things block a Proven testing mark today:

1. Nothing defines the evidence. "Long fuzz runs" has no duration or case
   count, "load stress clean" names no load, and no file records a result.
2. The generator cannot read evidence. The testing axis is a table typed
   into gen-stdcov.py (the FUZZ dict of harness paths and descriptions,
   website repository), so a mark moves by editing the generator, which
   decision 0461 rules out ("moving a mark means adding evidence, not
   editing the page").
3. The tools exist one by one but not as a run. The harnesses are the
   differential fuzz tests of internal/stdtest (18 files: json, xml, csv,
   toml, png, jpeg, cbor, compress, archive, mime, mail, http head,
   response and URL, protobuf, yaml, time), seeded generators compared
   against Go's package, with `XO_<NAME>_SEED` and `XO_<NAME>_N` for longer
   runs. `--race` is native ThreadSanitizer (decision 0273). The offload
   hosts (infrastructure/offload.md) can run hours of either. No security
   review of a std module has been written.

## Decision

### 1. Evidence files

Each module's testing evidence is committed under `std/evidence/MODULE/`,
one file per kind, named by kind: `race.md`, `stress.md`, `fuzz.md`,
`review.md`. Each starts with a header the generator parses, one
`key: value` a line, then free text:

```
kind: fuzz
module: json
result: pass
commit: 26534b74e            # the main commit the run built
source: 3f2a...              # the module's source hash at that commit (section 3)
date: 2026-11-12
host: linux/arm64 host 2
command: scripts/stdproven/run.sh json fuzz
measure: 1000000 cases, 8.0 h, 2 backends (arm64, llvm), 0 mismatches
```

A failing run is not committed as evidence: it becomes a fix with a
regression case, then a new run.

### 2. What each kind requires

- **race**: the module's own tests (`xo test --std-module=M`) and its corpus
  test (`TestStdCorpora/arm64/M`) under `--race` on linux/arm64, plus the
  stress program of the next item under `--race` for 10 minutes. Pass: no
  data race report, no fault. Modules with no concurrency of their own
  (pure parsers, codecs) still run it: their callers share values across
  tasks.
- **stress**: a program per module under `std/evidence/MODULE/stress/`
  (its main.xo in the module's evidence directory, built by the runner)
  that runs the module's main operations from 64 tasks for 30 minutes on
  host 2. Each task checks every result against a precomputed answer. It
  samples resident memory every 10 s. Pass: no mismatch, no fault, and
  resident memory after the first 5 minutes grows by under 10% (no leak
  under load; amended 2026-11-17, owner, xw answer 68: the growth is
  the median of the samples of minutes 5 to 7 (minutes 15 to 17 and 2 of 3 runs since 0717) against the median of the
  last 3 minutes' samples, the same 10% bar, so one dip or spike does not
  decide: amqp's llvm run failed on a single dip at the mark, 211 MB
  against a 217 to 230 MB plateau; internal/stdtest TestStressRssMedians),
  and (amended 2026-11-14) a further 5 minute arm64 run of
  the program built with `--check=all` (decision 0638) ends with no
  fault and `xo leakcheck: 0 live`. For servers (http, tls, websocket, grpc, smtp): 64
  concurrent clients against the module's server over loopback, with
  hostile clients mixed in (slow readers, half sent heads, resets).
- **fuzz** ("long"): every fuzz harness that names the module runs on
  its native backend and LLVM for at least 1,000,000 generated cases per
  backend, or 8 hours, whichever ends first (the hours bound the slow
  harnesses, such as the image decoders). Pass: 0 mismatches
  against Go and 0 faults or hangs (a case over 10 s is a hang). Each case
  that found a defect during the run is shrunk and appended to the module's
  committed corpus (`testdata/corpus/MODULEfuzz/`) with the fix. The run
  records the seeds it used, so a later run starts past them. A module
  that parses untrusted input and has no harness writes one first: that
  is already its Solid requirement (0461).
- **review** (crypto, tls, http, x509, and any module 0461 lists as
  parsing untrusted input that opts in): an agent-written security review
  against `knowledgebase/infrastructure/std-security-checklist.md`, a
  checklist this decision adds:
  1. Go's CVE history for the package (the Go vulnerability database
     entries for its import path): for each, whether Xo's code shares the
     defect, with a test that reproduces the CVE's input and shows Xo's
     answer.
  2. Limits on hostile input: every length, count, depth and time a peer
     controls (header bytes, header count, nesting depth, decompression
     ratio, handshake messages, certificate chain length), the limit
     applied, and a test at the limit and one past it.
  3. Constant time (crypto, tls): the operations on secrets (MAC compare,
     padding checks, scalar multiplication, RSA private operations, AEAD
     tag checks), how each avoids data dependent branches and memory
     indexes, verified by reading the code and by a timing test
     (dudect-style: two input classes, a t-test over at least 10^6
     measurements per operation, |t| < 4.5).
  4. Fault behaviour: no input a peer sends makes the module fault (a
     fault is a crash of the server); each fault site reachable from
     input is listed with the error it returns instead.
  5. Defaults: insecure options off by default (TLS versions, cipher
     suites, redirects across schemes, cookie scope).
  A second agent reads the review against the code and signs its last
  section. Findings become fixes before the review is committed. A review
  goes stale with the module (source hash) and is redone when its module
  changes in a security relevant file.

### 2a. Servers (addendum, 2026-11-13)

A module whose Go twins are servers (http first; tls, websocket and
grpc after it) has no twincheck case, so its perf.md comes from
`stdproven serverperf MODULE`, which runs bench/perf/MODULE/proven.sh.
That script runs each twin against Go on the native backends and prints
`row WORKLOAD BACKEND METRIC GO XO`. Each judged metric is a cost ratio
of Xo to Go: Go's requests per second over Xo's, and Xo's CPU time per
request or wall time over Go's. A workload's figure on a backend is the
worse of its throughput and CPU (or wall) ratios, and the module meets
the 1.05 threshold when every figure does. Latency percentiles are shown
beside them and not judged. The runs take a whole host (an exclusive
lease), with REPS 5 by default, the medians of run.sh for load and the
best of 5 for a single transfer.

Memory under `--race` (lead, 2026-11-13). A server spawns a task per
connection, and ThreadSanitizer keeps state for every finished task, as
Go's race runtime does for every finished goroutine (about 250 B each on
linux/arm64, never reclaimed). So a server's stress program grows under
`--race` with no leak, and Go's own server would fail the 10% rule there
too. The race kind therefore judges races, not the stress program's
memory: a stress run under `--race` whose only failure is memory growth,
with 0 mismatches, counts as clean, and its line says memory was not
judged, but only in a run whose task churn (below) passes: a
memory-only failure with the churn skipped or failing fails the kind,
so a real race-build leak cannot pass unseen. Memory stays the stress
kind's, without `--race`. What the race
kind judges instead is the cost per task: a task churn (10 million
tasks spawned and awaited, scripts/stdproven/racechurn, and its Go twin
under `-race`) whose growth per finished task over the last 4 million
must be within 1.25 times Go's. The first 6 million are a warm-up: Xo's
C-flavor ThreadSanitizer fills a pool of 256 KB trace parts (Go's flavor
uses 128 KB parts) to about 1.8 GB before it recycles them. That
resident set is shown in race.md and not judged; race.md's header names
the Go version of the twin (`go:`). Measured on host 2:
Xo 296 B per task after the pool is full, Go 255 B (1.16).

The pool was still filling over 6 to 10 million tasks with the stock
runtime (352 B per task, 1.41 of Go's, 2026-11-13), so Xo's runtime
now builds its trace parts at Go's 128 KB (scripts/race-runtime.sh
patches tsan_trace.h's kByteSize; nothing else depends on it, and Go's
flavor compiles the same source at 128 KB). Same churn, same host:
266 B per task against Go's 253 B (1.05), 2122 MB resident at 6
million tasks against 3136 MB. Detection is unchanged: the race
tests of internal/llvm (the race_sync table: every unsynchronized case
reports a race and no synchronized one does, on both backends) and
TestGoldenRace pass with the 128 KB runtime on linux/arm64 and
darwin/arm64. A release whose race runtimes were built before this
change rebuilds and re-signs them (darwin and linux; windows/amd64 is
the Go flavor, 128 KB already).

The race kind measures the runtime users get (lead, 2026-11-13): it
links xo's own runtime from lib/xo/race, and refuses to run without it
(`-stock-runtime` allows clang's, and race.md then says so). race.md's
`race runtime:` line names it: the hash of scripts/race-runtime.sh and
the trace part size. On an offload host, scripts/lead/race-rt.sh builds
that runtime once per race-runtime.sh (on the Mac, in Docker) and copies
it once per host, and race-rt-host.sh installs it in the checkout of
every gate, tier and stdproven job, failing the job if it is missing.

### 3. Staleness

A module's source hash is the SHA-256 the runner computes over the paths
and contents, sorted by path, of the module's std/MODULE.xo,
std/native/MODULE.xo (and its std/native/llrt files), std/native/MODULE_native.xo
(the native bodies of std/MODULE.xo's bodyless functions; added
2026-11-14, when the url review found url_native.xo's escaper outside the
hash) and the same files of every std module it imports, directly or not,
with std/internal.xo (the declarations), but not the runtime (amended
2026-11-14, below). Evidence counts while that
hash matches its header's `source`, or
for 90 days and one minor release after the run, whichever is later
(superseded by 0820: or while the code its run executed changed by 40
lines or fewer since its commit, whatever its age). The
page shows the evidence's commit and date. Stale evidence moves the mark
back to Solid until a new run lands. A reviewer can run any kind again
from its header's command.

**Amendment, 2026-11-14 (Xo Lang 3, lead's ruling): the hash stops at the
runtime.** One rule for every module: the walk follows std modules, each
module's own std/native files and the module specific std/native/llrt
files they reach (tzrules, jsontext, flate, sha256), and std/internal.xo,
but stops at the runtime: the entries std/native/rt.xo,
std/native/internal.xo, std/prelude.xo and std/native/prelude.xo; the
core std/native/llrt files alloc, obj, rc, pool, sched, tasks, poll,
sysio, layout and raw and every file they reach (49 files: the allocator,
scheduler, task, poll, I/O, thread local and OS layer); and every
std/native/llrt/sys_*.xo. scripts/stdproven's runtimeEntries and
runtimeCore name them. Reason: per-module evidence going stale on every
runtime commit would make Proven mean nothing; runtime changes are
covered by the runtime's own tests, the 2-hourly fixed point, the
8-hourly tier and this section's 90-day grace. Found when uuid's hash
(std/uuid.xo uses std/internal, whose native body reaches most of the
runtime) covered 105 files. Files hashed before and after:

| Module | Before | After |
|---|---|---|
| uuid | 105 | 2 (std/uuid.xo, std/internal.xo) |
| time | 50 | 9 (time, rttime, the tz llrt files, cabi_time, atexit) |
| json | 33 | 4 (json, native/json, rtjson, llrt/jsontext) |
| x509 | 93 | 44 |
| http | 158 | 109 |
| url | 5 | 2 |
| html | 6 | 3 |
| fnv | 2 | 1 |

Every module's hash changes once with it; the 90 days and one minor
release keep existing evidence counting.

### 4. One runner, built once

`scripts/stdproven/run.sh MODULE KIND` runs one kind on the offload host
the kind needs (race, stress and fuzz on host 2, linux/arm64; timing tests
on host 1). It writes the evidence file with its header into the worktree,
for review and commit. `scripts/stdproven/run.sh MODULE all` runs race,
stress and fuzz in sequence. The fuzz kind reads each harness's existing
`XO_<NAME>_SEED` and `XO_<NAME>_N` variables. Harnesses gain an
`XO_<NAME>_HOURS` limit and a shrink-and-append step for failures, in one
shared helper of internal/stdtest.

### 5. The page reads the files

The coverage generator moves into this repository as
`scripts/stdcov/main.go` (Go, like stdaudit). The website keeps a thin
wrapper that calls it. It reads the testing axis from committed files
only: Solid from the corpus and the fuzz harness (as now, from paths, not
a typed table), Proven from `std/evidence/MODULE/*.md` with `result: pass`
and not stale, with each kind's link. The FUZZ table of gen-stdcov.py goes
away.

### 6. Order

Build the runner, the checklist and the generator change once. Then run
module by module in the owner's order: json, http, time, tls, x509,
crypto; within it, a module that misses only the testing axis first.

## Consequences

- A Proven testing mark has a committed, rerunnable record, and the page
  stops depending on hand-typed tables.
- Each module costs at most about 10 offload host hours (fuzz capped at
  8 h, 30 min stress, the race runs, building); the first runs measure
  the real figure.
- Security reviews add documents that age. The source hash makes the age
  visible instead of silent.
- Stress programs are new code per module, about 100 to 300 lines each.
  They also serve as regression load tests.

## Alternatives

- **Coverage guided fuzzing** (libFuzzer over the native build, Go's
  `go test -fuzz` over Go's package as the oracle): finds deeper paths
  than seeded generators. Not chosen first: the differential harnesses
  already compare every case with Go and need no instrumented build. It
  can be added later as a fifth evidence kind without changing the format.
- **Time based "long" only** (8 hours for everything): a fast harness
  would run far past the point of new findings. A count bound with a
  time cap spends host time where it buys cases. Each harness's rate is
  measured in the runner's first run and recorded in its evidence header.
- **Evidence in bench/results**: results files hold measurements;
  evidence is a per-module, per-kind current state that is replaced, not
  appended. A directory per module keeps the latest one obvious.
- **Human security review only**: none is scheduled. The agent-written
  review against a fixed checklist, with a second agent signing it, gives
  a record now. An outside audit can replace it later under the same
  file name.

## Progress

- 2026-11-12 (Xo Lang 3): the runner's first kinds. `scripts/stdproven`
  is a Go command rather than section 4's run.sh: `hash MODULE` (section
  3's source hash: the module's std/MODULE.xo and std/native/MODULE.xo and
  every std file their use lines reach, tests left out) and `fuzz` (section
  2: fresh seeds of each harness's XO_<NAME>_SEED and _N, until 1,000,000
  cases per backend or 8 hours, stopping at the first failing seed; a later
  run starts past the seeds the module's fuzz.md records).
  `scripts/lead/stdproven-offload.sh` sends a run to host 2 outside the
  lane and copies the evidence file back. The checklist is
  knowledgebase/infrastructure/std-security-checklist.md. A 4,000 case
  json trial on host 2 wrote a correct fuzz.md (2,000 cases on arm64 and
  LLVM in about 30 s, so a full run is about 4 hours). Next: race and
  stress kinds, the generator into scripts/stdcov reading the evidence.
- 2026-11-13 (Xo Lang 3): the race kind also runs the module's stress
  program under --race (`-stress-minutes`, default 10), which section 2
  requires and the first race kind lacked; json's race.md is the first
  with it (10 minutes, 64 tasks, 0 races). A `perf` kind: `stdproven perf
  MODULE` runs `scripts/twincheck -time` over every bench/perf/MODULE*
  directory with a twin.txt and writes std/evidence/MODULE/perf.md (the
  medians, Xo over Go; result pass when every case above 5 ms is at most
  1.05, decision 0461's Proven), so the performance axis has a
  rerunnable record beside the testing kinds; the coverage generator
  reads it when it moves into the repository (section 5).
  Since 2026-11-20 (decision 0726) the Xo / Go column is the median of
  the per-round ratios over at least 30 interleaved rounds.
- 2026-11-13 (aws-43, lead's ruling): section 2a, servers. `stdproven
  serverperf MODULE` reads bench/perf/MODULE/proven.sh's rows; http's
  runs the CRUD server under loadgen (rps, CPU per request, p99 shown),
  the reverse proxy and the streaming client against Go's twins.
- 2026-11-14 (Xo Lang 2): section 5 done. `go run ./scripts/stdcov [-o
  FILE] [-today DATE]` writes the page; on main it reproduced
  gen-stdcov.py's page byte for byte before the two changes below, and
  the website's gen-stdcov.py becomes a wrapper that runs it. The FUZZ
  table is gone: a fuzz harness is found by its path
  (`internal/stdtest/STEMfuzz_test.go` names the longest module STEM
  starts with, and a module of three letters or more STEM ends with, so
  httpurlfuzz also names url); the same 15 parsers stay Solid and no mark
  changed, their notes naming the harness files. Section 3's "and one
  minor release" is now read too: evidence whose source hash no longer
  matches goes stale once it is over 90 days old and a vX.Y.0 tag dated
  after the run exists (TestFresh). The perf table (PERF) stays until each
  module has a perf.md; std-twin results files already override it.
- 2026-11-14 (Xo Lang 3): one batched job per round (lead's order for
  the fnv, uuid, idna, norm and jpeg queue): `stdproven-offload.sh WT NAME
  -- batch fuzz url + race url + stress url + ...` runs the groups in turn
  on one xo build on host 2 and copies every evidence file back; a failing
  run does not stop the others. The runner's "commit first" checks leave
  std/evidence out, so a written evidence file no longer stops the next
  run in the same worktree.
- 2026-11-14 (Xo Lang 3): the stress kind adds a run under decision
  0638's memory checks: after the plain runs, `stdproven stress` builds
  the program with `--check=all` on arm64 and runs it for
  `-check-minutes` (default 5; 0 skips it). Pass also needs no fault (a
  use after free or overrun faults) and `xo leakcheck: 0 live` at exit.
  The plain runs stay, since the resident set is not sampled under the
  check. uuid, fnv and html passed it on the Mac (1 minute each, 0 live
  of 1.7 to 8.5 billion allocations).
- 2026-11-14 (lead's ruling, amendment): the --check=all run is part of
  the stress kind's pass (section 2's stress bullet). A stress.md that
  passes at the current source hash but predates it gets the run alone:
  `stdproven stress -check-only [-check-minutes 5] MODULE` runs it and
  adds a `check:` line (command, commit, date), the measure's note and
  the run's line to the file. url, fnv, uuid, html, idna, norm and jpeg
  carry it from this batch; compress, json, time and x509 (and Lang 2's
  modules) at their next evidence refresh, until which their stress.md
  stands as written.
- Clarification 2026-11-17 (lead decision, confirmed by the owner 2026-11-17):
  stress programs skip their rss bar under --check=all,
  `XO_STRESS_CHECK=1`. The resident set was in fact
  sampled under the check, and std/udp's --check=all run failed on
  memory alone (25% growth, 0 mismatches) before its leak report ran.
  stdproven now runs the check build with `XO_STRESS_CHECK=1`, and every
  stress program's `rss_kib` (one body in all of them,
  TestStressProgramsSkipRSSUnderCheck) returns 0 under it, so the
  program's memory bar passes as "rss not sampled" and `xo leakcheck: 0
  live` alone judges memory there. A new stress program copies that
  rss_kib. TestStressCheckMemoryOnly (linux/arm64, bin/xo) shows a
  program whose resident set grows passes the check run with its leak
  line and fails without the flag.
- 2026-11-18 (xw-1, task #351, lead's class guard 3, owner OK): a
  `scale` kind. `stdproven scale [-host H] MODULE` builds
  std/evidence/MODULE/scale/main.xo on the native backend; the program
  answers `list` with one line a case (`NAME n=N mem=X [stream]`) and
  `NAME N one|bytes` with `input=BYTES work_ns=T` (T the work alone, not
  the input's generation). Each case runs at n and 8n (best of 3) and
  fails when the work grows over 12x (n log n headroom), when a stream
  case's 1-byte writes take over 4x its one write, or when the peak
  resident set (getrusage) grows past X times the input's growth plus
  4 MiB of page noise; it writes std/evidence/MODULE/scale.md. The
  fuzz kind flags only a case past 10 s, and every quadratic or
  count-sized allocation std fixed was found by a reviewer. Lang 3
  writes each module's scale program (deep JSON, one long CSV line,
  many duplicate keys, a zip entry that lies about its size).
  TestScalePlantedQuadraticFails runs scripts/stdproven/testdata/scaleplant,
  whose planted quadratic case fails at about 60x while its linear and
  stream cases pass. The coverage generator does not read scale.md yet.
  Replaced 2026-11-24 by decision 0769's `scaling` kind (task #873):
  no module had a scale program.
- 2026-11-19 (Xo Lang 3): a `gotests` kind (decision 0720): the input
  tables of Go's own tests run through Go and the module, every result
  equal (`stdproven gotests MODULE`; url, http and time first).
