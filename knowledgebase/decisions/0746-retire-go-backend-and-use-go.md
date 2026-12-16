# 0746: Retire the Go backend and `use go`

Status: Accepted (owner, 2026-11-22, xw decision #283; task #721). The
stages below are the plan; each lands by its own change. Amended the
same day by the owner's two answers (xw decisions #287 and #288):
`--hybrid` goes at stage 1, `xo run --record` gets a native recorder as
a stage of its own, and stage 2 ships in 0.56.

## Context

Xo started as a compiler to Go. The Go backend (compiler/gen, with its
runtime std/rt) is what is left of that: the native backends are the
default since decisions 0248 and 0270, the Go compiler itself was
deleted by decision 0215, and std is Proven on the native backends.
`use go` (spec 4.4) lets an Xo program call a Go package; it works only
on the Go backend, through internal/gobind and cmd/xo-gobind.

Keeping the Go backend costs every std change a second implementation
or a second proof (decision 0312: the Go backend compiles the pure Xo
modules, and std/rt holds the rest in Go), a tier step, and a second
set of semantics to keep equal.

The owner's reason (2026-11-22): std is Proven, and an AI can port the
Go libraries people would reach for, which moves the ecosystem to Xo
instead of leaning on Go's. C interop (`use c`, spec 4.5) stays.

## Decision

The Go backend and `use go` are retired, in four stages. Until stage
1 lands, std work goes on as today, and no new feature is added that
only the Go backend has.

1. **std no longer needs a Go backend version.** The rule that a std
   feature works on the Go backend (decision 0312 and the goldens that
   run on `go`) is lifted. New std work targets the native backends and
   LLVM (decision 0745). `--hybrid` is removed with this stage
   (CHANGELOG Breaking: drop the flag; decision 0084 is superseded).
2. **`use go` and gobind are removed, in 0.56.** `use go` becomes an
   error with a message that names what to do: port the Go library to
   Xo, or call it over a process or network boundary (`use c` reaches
   a C library). internal/gobind, cmd/xo-gobind, the `go` effect of
   bindings and the vouch rules for Go packages leave the spec. The
   website's pages that teach `use go` change with it (xo-4c).
3. **A native recorder for `xo run --record`.** The native backends
   write the trace format std/rt/replay.go writes, so
   compiler/cli/servers/replay.xo replays native programs. It lands
   before stage 4, which removes the only recorder there is today.
4. **compiler/gen and std/rt are removed**, with `--backend=go` and
   the tier's gen step.

Each stage updates spec/core.md, CHANGELOG.md (Breaking, with what
users do) and the website's documentation in the same change.

## Progress

- Stage 1, `--hybrid`: removed (the flag is a usage error; decision
  0084 superseded; cmd/xo TestHybridRemoved).
- Stage 1, the std rule: lifted. The gate, the push queue and the
  tiers no longer run stdgen -check, the Go corpora, the nohttp build
  or Go parity (xw-1, 78308bd7fb, task #732; parity stays a diagnostic
  under XO_GATE_GO_PARITY=1). In the repository the two tests that
  demanded a Go version are gone: TestStdRuntimeCallsHaveGoLowering
  with its gaps list (an rt intrinsic a Go-compiled module calls needed
  a Go lowering) and TestStdGenCurrent (a changed std type declaration
  needed std/rt's generated file made again). Decision 0312 is
  superseded in its rule. From here std/rt's generated files and the
  Go backend's std may fall behind std.
- Kept until stage 4, against the first inventory: std/go_compiled.txt,
  go_optional.txt and go_proto_free.txt. compiler/check (load.xo) and
  compiler/gen read them, so the Go backend does not build without
  them. The checks of std/rt's own health also stay, since they run
  only when std/rt is edited: TestStdRTBuildTags, TestStdRTNoHTTPDeps,
  TestRtProtoMarked.
- Stage 3, the native recorder (task #725): part 1 is in, opt in with
  `--backend=native` (decision 0350 "Stage 4, part 1 as built": 41
  effect operations recorded and replayed natively on darwin/arm64 and
  linux/arm64, open files among them since part 2). The default stayed
  the Go backend until Net, Proc, sleeps and the picks were recorded;
  it is native on linux and darwin since 2026-11-23 for a program with
  no `use go` (decision 0350 stage 5; owner, xw decision #321).
- Missing from this decision's list until 2026-11-22, and needed before
  stage 4: native programs write no crash bundle (toolchain 11.2, decision
  0085), and XO_RING's effect rings, `xo replay FILE.xocrash` and `xo
  why` exist only on the Go backend (task #738). Stage 1 (38e69ee63c) writes native bundles;
  stage 2 (2026-11-24) puts a recorded native run's effect trace in its
  bundle and replays a native `.xocrash`. `xo why` is built on neither
  backend (core 3577: [P2], not implemented), so it is no parity gap.
  Left: XO_RING's ring buffers and an isolated server fault's bundle,
  which the native recorder cannot keep without request boundaries
  (the Go recorder's per request rings).
  XO_RING (task #844, 2026-11-24): a native binary keeps rings only
  when built with `xo build --ring` (toolchain 11.3), one for main and one
  per accepted connection (the Go recorder's were per request); stage
  4 (task #821) lands with XO_RING still open, and #844 closes it
  before the release tag (lead decision #370). Left: an isolated
  server fault's bundle.
- Stage 2, part 1 (task #820): `use go` is XO1108 in the checker
  (compiler/check load.xo, cimport.xo go_removed; check_test.xo), the
  spec's section 4.4 says it was removed in 0.56, and the repository's
  users listed above are gone: bench/usego-workflows with its script,
  bench/perf/gobridge, std/evidence/go/stress, stdtest's gofuzz corpus,
  internal/selfhost's hatches fixture, the go-const-called habit,
  internal/gen's 19 `use go` goldens and its gocallback and gocalls
  replays, and cmd/xo's tests that built `use go` programs (vouch and
  audit tests use a `use c` dependency now). Part 2 removes the
  binding: internal/gobind, cmd/xo-gobind, `xo bind`'s Go form, the
  release scripts' gobind step and the checker's dead `use go` code
  (vet's XO1103 among it).
- Stage 2, part 2 (task #820): the binding is gone. internal/gobind and
  cmd/xo-gobind are deleted; `xo bind` without `--c` is a usage error
  (exit 2) naming `--c` and this decision (cmd/xo TestBindGoRemoved);
  compiler/cli/bind's Go helper (gobind_helper, helper_source_key,
  bind_go_package) and the checker's binding reader (goimport.xo down to
  go_target, go_pure_package and go_bind_root; bindmiss.xo's Go branch,
  go_miss, go_skipped) and vet's XO1103 report are removed. The release
  archives carry no bin/xo-gobind or its source (release.sh,
  release-verify.sh, ci/release-smoke.sh, releaseverify_test.go), and
  scripts/docker-newest-go.sh, its tier.sh step and go-version-check.sh's
  usego step are gone. What still reads a module's go_path or the
  checker's gobind_dir (goany.xo's XO1107, the ssa guards, the Go
  backend's gen) is never set now and is removed with the Go backend at
  stage 4 (task #821). scripts/stdproven no longer sends a module whose
  source or stress program has a `use go` line to the Go backend (#152's
  goOnly path under decision 0248): every backend refuses `use go` with
  XO1108, so only std/go is Go-only; TestGoOnlyModule checks the XO1108
  refusal (it expected the native XO1201 and failed on main from
  0409e45836 with a bin/xo present, 2026-11-24).
- Stage 4, part 1 (task #821): the Go backend is gone. compiler/gen,
  std/rt, internal/gen, internal/stdgen, scripts/stdgen, scripts/gentuples,
  scripts/gomath, scripts/gen-rt-sized.py and scripts/golden-rt-strings.py
  are deleted, with repotest's std/rt checks (rttags, rtproto, tuples,
  stdgen, the outside_bytes rows) and gate.sh's `gen` step.
  `--backend=go` on build, run, test and check is a usage error (exit 2)
  naming this decision; `xo replay` refuses a trace a Go backend build
  recorded. LLVM (or the host's native backend) is the reference of the
  diff tests that compared against Go; the Go references the tests still
  need (Argon2id, BLAKE2b and pkcs12 vendored from x/crypto, ChaCha20-
  Poly1305, verify_password, the LZ4 block codec) moved to internal/goref,
  and the archive fuzz's reference to internal/stdtest. Part 2 removes
  what only the Go backend read: the checker's non-native mode
  (go_compiled.txt, go_optional.txt, go_proto_free.txt, std/go.xo),
  goany.xo and the go_path guards.
- Stage 4, part 2 (task #838): std/go, std/go_compiled.txt,
  go_optional.txt, go_proto_free.txt, compiler/check goany.xo and
  goreads.xo are deleted, with the Go backend's text in `xo help` (clean,
  build, run, test) and `xo check --backend`. The checker's non-native
  mode stays under a new meaning: it no longer applies any Go backend
  rule, it only leaves the std implementation modules (std/native)
  unloaded, which the lookups (xo def, refs, the agent) need so they name
  no std/native declaration (2a2c8f9ab); `xo check` and builds check
  natively as before. Removing it, as part 2's list above first said,
  was declined (xw decision #373, lead for the owner, 2026-11-24): its
  last user is the lookups, not the Go backend, and without it every
  lookup also loads and checks std/native, so lookups get slower and
  name std/native declarations.
- The scripts each stage touches are listed by xw-1 in
  ~/xo-lead/notes/xw-1/go-retire-tooling.md (task #726).

## Inventory (origin/main, 2026-11-22; counted with git ls-files and git grep)

What goes:

| Piece | Size |
|---|---|
| std/rt (the Go backend's runtime) | 153,250 lines of Go in 360 files |
| compiler/gen (the Go emitter) | 16,978 lines of Xo |
| internal/gobind and cmd/xo-gobind | 5,859 lines of Go |
| internal/gen's goldens | 168 programs |
| std/go.xo (the values that cross the Go boundary) and the lists std/go_compiled.txt, go_optional.txt, go_proto_free.txt (which std modules the Go backend compiles, decision 0312) | 1 module, 3 lists |

Only the Go backend has today (compiler/xo main.xo, the choice of the
backend): `--hybrid` (dropped at stage 1), `xo run --record` (made
native at stage 3), and `use go` (removed at stage 2).

`use go` in this repository, outside internal/gen's own goldens (22
files there): bench/usego-workflows (aws, chi, pgx, toml, yaml, zap),
bench/perf/gobridge, std/evidence/go/stress, internal/stdtest's gofuzz
corpus, internal/selfhost's hatches test data, and cmd/xo's
go-const-called habit. Each is removed or rewritten at stage 2.

Not counted here, to be listed before the stage that needs it:

- Targets a user builds with `--backend=go` that no native backend or
  LLVM serves (Go cross compiles to every GOOS and GOARCH).
- Outside users of `use go`: it has been public since the 0.x
  releases, so stage 2 is a breaking change. The owner ships it in
  0.56 without a release of notice (xw decision #288); the CHANGELOG's
  Breaking entry, the release notes and the website say what users do.
- std modules or functions that exist only in std/rt.
- The checks that run through the Go backend: the tier's gen step
  (446 to 788 s by the lead's count), internal/gen's tests, the
  differential tests that compare `go` with the native backends
  (scripts/reduce-diff.py, progen), and what the Go backend's output
  is the oracle for.

What stays in Go: the test drivers and test infrastructure
(internal/xotool, progen, the Go tests that drive the xo binary). This
decision is about the backend and the interop, not about the language
the tests are written in.

## Consequences

- One runtime (std/native) and one set of semantics for std; a std
  change is proven on the native backends and on LLVM.
- A program that uses `use go` stops building at stage 2 (0.56). What
  its author does: port the Go package to Xo, or call it over a process
  or network boundary; use std where it has the
  module (of what bench/usego-workflows reached Go for, std has http,
  sql, sqlite, toml, yaml and log; a Postgres driver and the cloud
  SDKs are outside std), or reach a C library with `use c`.
- The differential oracle is lost with the Go backend: native against
  LLVM (decision 0745's reference) and Go's own test suites ported
  with std take its place.
- Decisions that the Go backend carries (0098, 0177, 0312, 0356, 0393,
  0412, 0415, 0416 among them) are marked superseded by this one at
  the stage that removes their subject.

## Alternatives

- Keep the Go backend as a third target: the cost above, for a backend
  that is no longer anyone's default.
- Keep `use go` on its own: it needs the Go backend, so it keeps all of
  it.
- Remove everything in one change: every breaking step at once, with
  `xo run --record` gone before its native recorder exists.
- Announce the removal of `use go` a release ahead: the owner chose
  0.56 (xw decision #288).
