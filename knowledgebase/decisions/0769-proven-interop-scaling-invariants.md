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
   tests keeps the worst shape as a time budget guard.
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

## Consequences

- More evidence per module; interop stages need peers on a host
  (MySQL, grpc-go), run on the offload hosts, never the OCI host.
- Quadratic paths get a guard test instead of an evaluation finding.
- The owner's evaluations should find new classes of bug, not these.

## Alternatives

- Rely on the owner's evaluation after each release: finds the bugs
  after users can hit them.
- Make interop part of fuzz: fuzz evidence is about volume; interop is
  about the reference, and needs the peer running, so it is its own kind.
