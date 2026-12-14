# 0769: Proven adds interop, scaling and invariant evidence, and a release evaluation

Status: Accepted (owner, 2026-11-24, in conversation with the lead after
the owner's v0.55.1 evaluations). Amends 0616.

## Context

The owner's v0.55.1 evaluation on darwin/amd64 (2026-11-23) found 68 new
bugs, 9 of them High, after std reached 96 Proven modules (0616's
evidence: Go's ported tests, fuzz, race, stress, review). The Windows
evaluation (same date) found 2 more and a security note. Most of these
bugs fall in four classes that 0616's evidence does not look for:

- Interop: Xo against the real peer library (grpc-go, go-sql-driver on
  MySQL 8.4, protobuf-go and protoc, andybalholm/brotli): b67, b68, b72,
  b73, b93 to b98. Several harnesses compared Xo with the Go backend's
  std/rt, Xo's own port, not with Go (21c3dddaca, std/mime).
- Adversarial inputs outside our generators' grammar: b58 (U+FEFF in a
  yaml scalar), b78 (mail date zone), b87 (v6 UUID time).
- Scaling: stress checks answers and memory, not time against input
  size, so quadratic paths passed: b79 (xml character references), b88
  (cookiejar), b65, b80.
- Cross-module security rules: b110 (std/ui state through json.encode
  sends `server` fields) holds only for ui and json together.

## Decision

Four additions. 1, 2 and 4 are new evidence kinds in 0616's
`std/evidence/MODULE/` layout and generator; 3 is a release step.

1. **interop** (`interop.md`): a module that ports a Go or third-party
   library has a property test that asks the real library for its answer
   (internal/goref, as 0764 stage F does for Go's std), and, for a
   protocol, runs Xo against the real peer in both roles (client and
   server) over the module's transports. Pass: no difference other than
   ones listed in the module's spec section. A module that ports nothing
   writes `kind: interop` with `result: n/a` and the reason.
2. **scaling** (`scaling.md`): each main operation timed at input sizes n
   and 10n (n chosen so the small run takes at least 10 ms), on hostile
   shapes as well as typical ones (long runs of one token, deep nesting,
   many keys, repeated references). Pass: the 10n time at most 15 times
   the n time, and peak memory at most 15 times. A test in the module's
   tests keeps the worst shape as a time budget guard. A guard asserts
   its time on a performance build, not under `xo test --race`, whose
   runtime slows the same work past a budget measured without it: the
   test processes see `XO_RACE=1` there and skip the assertion (tasks
   #1585, #1586).
3. **Release evaluation**: before each 0.x tag, the owner's evaluation
   stages (30 to 37 of the v0.55.1 round and their successors) run on an
   offload host against the release candidate. A failure with a High or
   security bug holds the tag. The stages live in the repo once the
   owner provides them.
4. **invariants** (`invariants.md`, for modules whose spec states a
   security or privacy rule): each rule (for example "a `server` field
   never leaves the server", decision 0719) has a whole-program test that
   uses the module together with the modules a real program combines it
   with (encoders, the http server, the store), attacked from a hostile
   client. Pass: no violation in the program's outputs.

Rollout: a module newly graded Proven needs 1, 2 and 4 from now. The 96
modules Proven today keep the grade and backfill by the 0.57 tag; the std
coverage page marks a module still missing them. Item 3 applies from the
first tag after the stages are in the repo.

## Implementation

- Stage 1 (xw-1, task #873, 2026-11-24): the tooling.
  - `go run ./scripts/stdproven scaling [-host H] MODULE` (it replaces
    0616's unused `scale` kind) builds std/evidence/MODULE/scaling/main.xo
    on the native backend. The program answers `list` with one line a
    case (`NAME n=N [stream] [guard]`) and `NAME N one|bytes` with
    `input=BYTES work_ns=T`. Each case runs at n and 10n, best of 3, and
    fails when the n run is under 10 ms, the 10n time or peak resident
    set is over 15 times the n run's, or a stream case's 1-byte writes
    take over 4 times its one write. At least one case is marked
    `guard`, and each guard case needs a test in the module's tests
    whose name contains `scaling guard: NAME`.
    TestScalingPlantedQuadraticFails: a planted quadratic case fails at
    93.6x while two linear cases pass at 10.1x (Mac, 2026-11-24).
  - `stdproven interop [-host H] MODULE` and `stdproven invariants [-host
    H] MODULE` run std/evidence/MODULE/KIND/run.sh from the checkout's
    root with `XO_CLI` and `MODULE` set. Exit 0 is a pass; the script
    prints one `measure: WHAT WAS CHECKED` line (a pass without it
    fails); the last 40 lines of output are the body.
    `stdproven interop -na REASON MODULE` writes `result: n/a` with the
    reason as its measure.
  - scripts/stdcov: a module newly graded Proven needs interop.md and
    scaling.md, plus invariants.md when it has one or is listed in
    invariantModules (ui). The 100 modules Proven when the kinds landed
    (scripts/stdcov/proven-0769.txt) keep the grade, and the page names
    the kinds each still lacks ("decision 0769 backfill by the 0.57
    tag: ..."). From a v0.57.0 tag, or a `-release -minor` of v0.56.0 or
    later, every module needs them, so the release check holds 0.57
    for a module that has not backfilled. (Decision 0820, 2026-12-14:
    the window and proven-0769.txt are gone; every module needs them.)


- More evidence per module; interop stages need peers on a host
  (MySQL, grpc-go), run on the offload hosts, never the OCI host.
- Quadratic paths get a guard test instead of an evaluation finding.
- The owner's evaluations should find new classes of bug, not these.

## Alternatives

- Rely on the owner's evaluation after each release: finds the bugs
  after users can hit them.
- Make interop part of fuzz: fuzz evidence is about volume; interop is
  about the reference, and needs the peer running, so it is its own kind.
