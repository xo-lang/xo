# Std tooling: sync, audit, coverage, fuzz, probes

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## Generators and sync

- `go run ./scripts/stdsync [-check]` after changing std/prelude.xo
  regenerates everything a prelude change derives: spec/std.md's
  Appendix A index (internal/stdindex), the habit goldens (regenerated
  only when the prelude's declarations changed, checked against
  cmd/xo/testdata/habits/prelude.sha256) and std/rt's generated files.
  `-check` names each stale artifact and the one fixing command, as do
  TestStdIndexCurrent and stdgen -check.
- `go run ./scripts/protocdesc`: protoc is the oracle for
  `protodesc.build`. Compiles scripts/protocdesc/testdata/*.proto and
  every protoparse corpus file protoc accepts and rewrites the
  generated block of std/protodesc_test.xo. Needs protoc (Homebrew on
  the Mac, none on the hosts), so it is not a stdcorpus generator
  (whose `-check` runs in gates): run it by hand after changing those
  .proto files.

## Go-reference properties for http and URL parsing

- The request and response head parsers and the runtime URL parser are
  Go-reference properties (decision 0764) in
  std/native/llrt/http1_test.xo and std/native/llrt/neturl_test.xo.
  Run `xo test --std-module=native/llrt/http1 --fuzz --ref --seed=N
  --cases=5000` (neturl the same); Go answers through
  internal/goref/http and internal/goref/neturl. ReadRequest is still
  not the server layer (gotchas/readrequest-not-the-server-layer.md).

## Advisories and audit

- `go run ./scripts/stdadvisories [-db DIR] [-since 1.26.0]` lists Go
  vulnerability database std advisories fixed after std's Go release
  that no change log (`std/changes/MODULE.md`) or decision 0616 review
  (`std/evidence/MODULE/review.md`) of the porting modules names by ID.
  Packages map to modules through std-coverage.md's "Go packages"
  table (`net/http/internal/http2` counts as net/http). Prints `ID
  PACKAGE MODULES SUMMARY`, exit 1 when any; fetches vuln.go.dev into
  the user cache (xo/vulndb) unless `-db` names a local copy. Answer
  each ID with a change log entry: affected (fix ported with its test)
  or not affected (why). Last verified: 2026-11-19.
- `go run ./scripts/stdaudit`: function level audit of Go's std
  against Xo. `-go` lists the std-coverage.md packages' exported
  symbols (linux/arm64); `-xo BIN -std DIR` lists Xo's surface;
  `-report -go-file F -xo-file F -map scripts/stdaudit/map.txt` joins
  them (doc-named, seeded by snake_case name, mapped, skipped, gap,
  stale, unmapped); `-rank REPORT DIRS...` counts uses in GOROOT/src
  and scripts/stdaudit/corpus.txt's modules (`-rank REPORT -status gap
  DIRS...` ranks the gaps).
  - map.txt takes `go.Symbol = xo name`, `= not planned: why` or `=
    gap: what`; add a line per reviewed symbol (`pkg.*` and
    `pkg.Type.*` cover the rest; a key written twice is an error).
  - Results: bench/results/std-audit-2026-11-10.md and -10b.md,
    std-coverage.md "Function level gaps".
  - Outside Go's std (decision 0655): scripts/stdaudit/outside.txt pins
    each row's reference module (`NEED | XO MODULE | MODULE VERSION |
    PACKAGES`); `-go` lists them from the module cache (`go mod
    download`); map.txt keys them by the import path's last element
    (`/vN` skipped: `jwt.Parse`, `go-amqp.Dial`) and
    `PKG.behavior.ITEM = gap: what` lines hold the behavior checklist.
    A module with no Go reference pins `spec/std.md -` with one
    checklist key (sse, go, amqptest, deque).
  - scripts/stdcov reads both: features Proven needs no open gap and no
    done outside row left unpinned.

## Proven check (stdcov)

- `go run ./scripts/stdcov -release [-mode=hash]` (decisions 0760,
  0774, 0801; a report, not a release-notes label): each module short
  of Proven (missing kind, failed result, stale evidence, a used module
  short); exit 1 while any remain. No `-minor`, no age-based staleness
  (`-today` is ignored); the stdcov page counts the same way.
  `-mode=hash`: any `source:` hash other than `go run
  ./scripts/stdproven hash MODULE`. Last verified: 2026-12-14.
- The modules stdcov measures (the page, `-release`, `-replay`) are
  `xo doc std`'s: std/NAME.xo, and a nested std/DIR/NAME.xo beside its
  parent std/DIR.xo (term/vt), by stdPublic, a Go copy of
  compiler/check/locate.xo's std_public; TestStdModulesMatchDoc fails
  when the two lists differ (task #2404). A nested module's evidence and
  changes are std/evidence/DIR/NAME/ and std/changes/DIR/NAME.md. Last
  verified: 2026-12-17.
- Stale (decision 0820): the executed code changed by more than 40
  lines since `commit:` (added plus deleted, without comments, blank
  lines, whitespace and `use` lines). Report: "executed code changed
  since C: N lines, over 40 (FILE N; rerun)". Stress never goes stale;
  race, fuzz, scaling and perf count own code, interop its own files;
  with `ran-scope: own` only the executed functions count.
- `go run ./scripts/stdcov -release -stale=rt|api|reach` (decision 0789): rt: any `// owner: rt` file of
  the closure; api: own code only (api-diff); reach (default): own code
  or an rt file the `reach:` header lists (none keeps rt). `go run
  ./scripts/stdproven reach MODULE KIND...` writes it (builds with
  XO_KEEP_ASM=1, reads function labels). Last verified: 2026-12-06.
- `ran:` header (decisions 0790, 0807): race, stress, fuzz, scaling,
  interop and invariants runs set `XO_COVER=func` with a private
  `XO_COVERPROFILE` (env form of `--cover=func`) and record the
  executed runtime and own functions (`ran-scope: rt, own`); a row
  without the scope counts all own code. Until xo writes the profile,
  rows keep `reach:`. Last verified: 2026-12-14.
- `go run ./scripts/stdproven landed [-n] [FILE...]` rewrites
  evidence `commit:` lines naming a branch commit to the equal main
  commit; run it after pushing evidence that ran on unpushed code.
  stdcov prints `ERROR commit X is not in this clone` otherwise. Last
  verified: 2026-12-06.

## API coverage (stdcoverage)

- `go run ./scripts/stdcoverage` prints every std function and method
  (std/*.xo, std/native/prelude.xo) no corpus or golden calls
  (internal/stdcoverage): internal/stdtest's corpora, internal/llvm,
  internal/arm64 and internal/gen goldens, cmd/xo testdata, bench/perf,
  scripts/, and std's tests (std/**/*_test.xo, so std/testing's hostile
  helpers and std/otlp's JSON writer count), following std's calls and
  the prelude lowering (decision 0074).
- The -short TestStdAPICovered fails for an uncovered declaration that
  internal/stdcoverage/allow.txt does not name with its reason, and for
  an allowlist line that matches nothing. A new std function or method
  needs a corpus, a golden, or such a line.
- `XO_CLI=bin/xo go run ./scripts/stdcoverage -since=BASE` runs it on
  modules a change since BASE edits, plus modules a changed or deleted
  program used: each declaration needs a resolved call from a program
  whose `xo build --list-inputs` reads a module file, or an allow.txt
  line. About a minute a module (XO_STDCOV_JOBS=8); an edit to
  std/native/prelude.xo reaches every program; the full sweep stays in
  the tier. Run it before pushing a new pub std declaration. pushq's
  pre-pass runs `XO_CLI=bin/xo go run ./scripts/stdcoverage
  -since=origin/main` when a push adds a `pub ` line to a std source
  (gatelib gate_adds_pub_std) and refuses an uncalled, unallowed one.

### Resolved-edge audit

- The name scan cannot tell receivers apart (`xs.map(f)`), so `xo dev
  edges` resolves calls (internal/stdcoverage UncoveredResolved;
  `-edges=DIR -dirs=FILE` compares both over the same programs; `go
  run ./scripts/stdcoverage -programs` prints the dirs file). The scan
  stays the gate (the safe direction). Scan-credited but unreached
  declarations come from interface dispatch (`<Type>Err.display`) and
  bare-name collisions (`prelude.Buf.push` vs `prelude.List.push`,
  `prelude.Bytes.contains` vs `prelude.Str.contains`,
  `prelude.Duration.abs` vs `prelude.Int.abs`; check with `xo refs`).
  Known cold paths: `sql.Driver.connect`, `sql.DriverConn`'s methods,
  `prelude.read_or`, `read_text_or`, `texts`, `llrt_concat_int`,
  `Stream.close`, `internal.SharedLock.unlock`,
  `metrics.latency_buckets`, `go.Error.message`, `go_type`,
  `http.StatusError.status`, `display`.
- Never record audit entries in allow.txt ("uncovered and accepted");
  document them in the audit's results.
- A sweep is hours and tens of GB, never a gate: shards of about 90
  programs (each `HEAVY_CLASS=gate`, about 2 minutes: decompress, one
  `-edges` run, delete), never one long job. Keep each shard's .tsv
  until the numbers are superseded. Re-sweep programs a later commit
  added or changed instead of counting ones the base predates.
- Merge: `-list=DIR` writes `uncovered.txt`, `over.txt`, `under.txt`
  with the `[impl]` mark. Intersect `uncovered.txt` across shards. Do
  NOT intersect `over.txt` (shards run with an empty dirs file, so
  `scanned` is everything): derive over as merged uncovered minus the
  name scan's uncovered from one `-dirs` run over all program dirs.
- The walk crosses front declarations into implementations:
  `implAliases` reads std/native/<module>.xo for positions and links
  same module, symbol and kind; body-only declarations (std/native/sql.xo's
  Pool) are unlisted walk nodes (`loadImplDecls`, also
  std/native/llrt/*.xo), so helper chains are followed (e.g.
  `sql.DriverConn.begin/commit/close/exec/is_broken/ping/query/rollback`,
  `prelude.Str.trim`, and via std/native/llrt/alloc.xo and asn1.xo
  `Int.wrapping_shl`, `Int.mul_hi_unsigned`, `Int.shr_logical`,
  `List.insert`, `prelude.fault`). An llrt file whose base name equals
  a front file's (std/native/llrt/trace.xo, std/trace.xo) never joins
  an alias pair.

### xo dev edges

- `xo dev edges [--out=FILE] [--impls] DIR` writes resolved
  references, tab separated: SRC_PATH SRC_LINE SRC_NAME TGT_PATH
  TGT_LINE TGT_NAME SITE_PATH SITE_LINE SITE_COL SITE_NAME (SRC the
  enclosing function, line 0 outside one; compiler/cli/servers/edges.xo).
  TestDevEdges runs it on the strwhere golden, 40 s budget.
- `--impls` adds edges from each interface method to every structurally
  matching type's method (as rename_iface_method), site column 0.
- It preloads `native/NAME` for each `std/NAME.xo` with a
  `std/native/NAME.xo`; that costs a full runtime check a program, so
  run sweeps in a bulk slot and sample when you can.
- Default std output is the import closure; `--std` prints the whole
  std graph, which the sweep reads with `--own`.
- A `use go` or `use c` program needs its binding or exits 1
  (TestDevEdgesMissingBinding): run `xo bind --dir=DIR <go
  imports...>` first or use a golden with `.xo/gobind`.

## Backend differential fuzzer (stdfuzz)

- `go run ./scripts/stdfuzz` generates a seeded program through pure
  std functions and runs it on arm64, LLVM and the Go backend (the
  oracle; at most three at a time), comparing lines. Areas: text and
  codecs (strings, bytes, strconv, json, runes, path, url,
  base64/base32/hex, time, regexp, csv, netip, big, compress, archive,
  mime, multipart, xml, sql, http, template), internal.crypto_op paths
  (cryptostream, x509, ECDSA P-256/P-384, ECDH, RSA), limits at chunk
  and buffer edges (to 1 MiB), runes edges, and maps (six key/value
  pairs, growth to 100,000, insertion order per core.md 2.4, decision
  0091).
- A divergence prints the case, source and a `-only=NAME` rerun:
  report it, never fix it in the tool. `-seed`, `-n` widen; `-area`
  narrows; `-keep=/DIR` keeps the program. `-release` builds with `xo
  build --release` and runs the binaries, covering release-only paths.

## Private-module probes (TestHttpSmuggle)

- TestHttpSmuggle sends 41 hand rows (CL duplicates and conflicts, CL
  with Transfer-Encoding, short and pipelined bodies, TE lists, folds,
  casing, bad chunks, Host shapes, name bytes, UTF-8 and obs-text
  values) to a Go net/http server on 127.0.0.1 that reports the
  framing its handler saw; the Xo side reads the same bytes
  (rt.cast[Bytes, Str]) with its own Head (clen, chunked) and reports
  short data as an error. It compares the framing line per request; it
  fails if Go accepts or rejects fewer than five rows or fewer than
  five carry framing. Non-Go field shapes and the folded Connection
  trap: gotchas/readrequest-not-the-server-layer.md.
- scripts/gate.sh: `fuzz` runs TestHttpSmuggle non -short in every
  tier; `corpora-all` runs TestStdCorpora (no /go/ suffix) on every
  backend, about 10 minutes, in the 12-hourly full tier.
- Report a divergence to the lead before std changes; never fix it in
  the probe.

## std/term/vt against vt v0.1.0 (TestTermVtDifferential)

Last verified: 2026-12-16

- `go test ./internal/stdtest -run TestTermVtDifferential` (outside
  -short): seeded random byte streams, written in chunks split at random
  bytes, go to charmbracelet/x/vt v0.1.0
  (bench/perf/termvt/govendor/vtdump, the vendored module) and to
  std/term/vt (internal/stdtest/testdata/vtdiff); cursor, alt screen,
  text, render, scrollback and every cell (content, width, link) must
  match. About 2 s for 1518 cases on the Mac.
- `XO_VTDIFF_SEED`, `XO_VTDIFF_N` pick other streams, `XO_VTDIFF_BACKENDS`
  ("arm64 llvm") the backends, `XO_VTDIFF_CASES=FILE` keeps the cases to
  replay one by hand (`go run -mod=vendor ./vtdump FILE` from the govendor
  module). A case vt panics on prints `panic`; std/term/vt must still
  return a screen (decision 0828).
- vtDiffKnown in internal/stdtest/termvtdiff_test.go lists the accepted
  differences: decision 0828's permanent ones, and temporary ones naming
  the task that removes them. A temporary entry that matches no differing
  case fails the test: its fix landed, delete the entry.
- TestTermVtCaptureOracle: `go run -mod=vendor ./vtref -check
  ../../../../std/term/testdata/term_vt` from the govendor module, each
  capture's .vt.json is what vt makes of it (vtref without -check
  regenerates them).
