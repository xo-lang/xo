# What mature languages have that Xo does not (yet)

Status: a list for the owner to revisit (owner, 2026-10-27: "Document
them, I'll bring them up again later"; restructured 2026-11-15 at the
owner's request into Remaining and Done, each item with the check that
proves it). A larger standard library is tracked separately
(knowledgebase/infrastructure/std-coverage.md) and left out here.

## Keeping it current

Every item names its evidence as `Probe:` lines that
`scripts/lead/maturity-probes.sh` runs against what is live (the
registries, the services, the release archives, the published site) and
the checkout's HEAD. A Remaining item's probes pass while the gap is
there, so a DRIFT on one means the gap may be closed; a Done item's
DRIFT means it broke or moved. Run it at each release (release
CHECKLIST) and before editing this file:

    XO_CLI=bin/xo scripts/lead/maturity-probes.sh

Check what is live, never only code or older notes. Each item carries
the date its probes last passed.

## Remaining

1. **Native riscv64.** linux/riscv64 builds with the LLVM backend only
   (decision 0571); no native backend. ADR 0645 is Proposed again with
   the evidence (task #643, 2026-12-02); the owner decides. Last verified
   2026-12-02.
   Probe: `xo no[[:space:]]native[[:space:]]backend[[:space:]]builds[[:space:]]linux/riscv64 build --targets=linux/riscv64 -o out .`
2. **Editor lists for the tree-sitter grammar.** The grammar is
   published (Done, below); Helix's pull request is open (#16461,
   2026-11-09); nothing is submitted to nvim-treesitter, Zed's
   extensions or GitHub Linguist. Last verified 2026-12-01.
   Probe: `body "state":[[:space:]]*"open" https://api.github.com/repos/helix-editor/helix/pulls/16461`
   Probe: `body "total_count":[[:space:]]*0, https://api.github.com/search/issues?q=tree-sitter-xo+repo:nvim-treesitter/nvim-treesitter`
   Probe: `body "total_count":[[:space:]]*0, https://api.github.com/search/issues?q=tree-sitter-xo+repo:zed-industries/extensions`
   Probe: `body "total_count":[[:space:]]*0, https://api.github.com/search/issues?q=tree-sitter-xo+repo:github-linguist/linguist`
3. **A public process:** a front door for language proposals (the ADRs
   are the process, but outsiders can only send issues and patches,
   CONTRIBUTING.md "Code: as a proposal, not a merge"), a stated release
   cadence, and possibly a long-term-support line. Last verified
   2026-12-01.
   Probe: `repo as[[:space:]]a[[:space:]]proposal,[[:space:]]not[[:space:]]a[[:space:]]merge CONTRIBUTING.md`
   Probe: `!repo [Cc]adence CONTRIBUTING.md`
4. **The 1.0 compatibility freeze.** Decision 0567 states what 0.x
   promises and what 1.0 will; the freeze is the owner's, when the owner
   declares 1.0. Last verified 2026-12-01.
   Probe: `repo we[[:space:]]will[[:space:]]freeze[[:space:]]later knowledgebase/decisions/0567-compatibility-policy.md`

## Done

- **A security page on xolang.dev** (owner priority 2026-11-15):
  xolang.dev/security/ (the docs page Security) gives how to report
  (GitHub private vulnerability reporting), response times (3 days,
  30 days), supported versions (the current release, point releases),
  the vuln.xolang.org database and `xo vuln`. Published 2026-12-01
  (website c750d8e56, owner OK; xo task #967). Moved from Remaining
  2026-12-01. Last verified 2026-12-01.
  Probe: `http 200 https://xolang.dev/security/`
  Probe: `http 200 https://raw.githubusercontent.com/xo-lang/xo/main/SECURITY.md`
- **A vulnerability database and `xo vuln`** (as vuln.go.dev and
  govulncheck; decision 0647): `xo vuln` (stage A, 2e68bfc705,
  2026-11-15) checks a program's toolchain, std modules and xo.lock
  against vuln.xolang.org, an OSV 1.6 feed; released in v0.55.0
  (2026-11-20). Moved from Remaining 2026-12-01. Last verified
  2026-12-01.
  Probe: `help --db= vuln`
  Probe: `body "modified" https://vuln.xolang.org/index/db.json`
- **A MySQL driver** in std/sql, written in Xo (decision 0648 stage A,
  c26e1fa8b8, 2026-11-15): `sql.open(net, "mysql", dsn)` with
  go-sql-driver's DSN format; released in v0.55.0. Moved from Remaining
  2026-12-01. Last verified 2026-12-01.
  Probe: `repo "mysql" std/sql.xo`
  Probe: `http 200 https://pkg.xolang.org/std/sql/`
- **The windows/arm64 release archive** (decision 0569; release.sh
  ccec6d7ec7): v0.55.0 and later ship xo-VERSION-windows-arm64.tar.gz.
  Moved from Remaining 2026-12-01. Last verified 2026-12-01.
  Probe: `body windows-arm64 https://github.com/xo-lang/xo/releases/latest/download/SHA256SUMS`
- **`xo help build` names every target and library mode** (f3c6aa49ef,
  2026-11-15; released in v0.55.0): windows/arm64 in `--targets=all`
  (native), freebsd/amd64 and freebsd/arm64, linux/riscv64 with
  `--backend=llvm`, and `--lib=shared|static`. The clihelp golden
  (cmd/xo/testdata/clihelp/build.txt) holds the text. Moved from
  Remaining 2026-12-01. Last verified 2026-12-01.
  Probe: `help --lib=shared build`
  Probe: `help freebsd/arm64 build`
  Probe: `help linux/riscv64 build`
  Probe: `!help needs[[:space:]]--backend=go build`

- **A stability promise.** Decision 0567 (Accepted, 2026-11-08), spec
  13, and the compatibility page. Last verified 2026-12-01.
  Probe: `repo ^Status:[[:space:]]Accepted knowledgebase/decisions/0567-compatibility-policy.md`
  Probe: `http 200 https://xolang.dev/docs/compatibility/`
- **A module proxy, checksum log and index** (decision 0568, Accepted
  2026-11-08): proxy.xolang.org, sum.xolang.org and index.xolang.org,
  with the client side in xo (`XO_PROXY`, `XO_SUMDB`; decisions 0124,
  0126). Last verified 2026-12-01.
  Probe: `body ^v0\.2\.1$ https://proxy.xolang.org/github.com/xo-lang/aws/@v/list`
  Probe: `body ^sum\.xolang\.org https://sum.xolang.org/latest`
  Probe: `body "Path":"github\.com/xo-lang/ https://index.xolang.org/index?limit=5`
  Probe: `body github\.com/xo-lang/aws[[:space:]]v0\.2\.1[[:space:]]h1: https://sum.xolang.org/lookup/github.com/xo-lang/aws@v0.2.1`
- **A security policy (how to report).** SECURITY.md, and each CHANGELOG
  security line names the affected versions. The database
  (vuln.xolang.org) and the checker are Done (above); the site page is
  Remaining item 1. Last verified 2026-12-01.
  Probe: `body [Rr]eport https://raw.githubusercontent.com/xo-lang/xo/main/SECURITY.md`
- **Documentation for newcomers.** A 12-page tour whose examples run in
  the playground, the book (2 of 7 chapters; 3 to 7 are tasks #1210 to
  #1214, 2026-12-03), and browsable API docs: pkg.xolang.org
  (decision 0589) for std and published modules, and xolang.dev's std
  reference. Last verified 2026-12-01.
  Probe: `http 200 https://xolang.dev/docs/tour/`
  Probe: `http 200 https://xolang.dev/docs/stdlib/`
  Probe: `http 200 https://pkg.xolang.org/std/sqlite/`
  Probe: `http 200 https://pkg.xolang.org/github.com/xo-lang/aws/`
- **A published VS Code extension** ("Xo Language", `xo-lang.xo`, an
  `xo lsp` client that debugs through `xo debug --dap`; decisions 0113,
  0516) on the VS Code Marketplace and Open VSX, repository
  xo-lang/vscode. Last verified 2026-12-01 (0.1.3 on both).
  Probe: `http 200 https://marketplace.visualstudio.com/items?itemName=xo-lang.xo`
  Probe: `body "version":[[:space:]]*"0\.[0-9]+\.[0-9]+" https://open-vsx.org/api/xo-lang/xo`
- **A tree-sitter grammar,** xo-lang/tree-sitter-xo
  (infrastructure/tree-sitter-xo.md), published 2026-11-09 as npm
  `@xo-lang/tree-sitter-xo` and crates.io `tree-sitter-xo` (0.1.1). The
  editor lists are Remaining item 3. Last verified 2026-12-01.
  Probe: `body "latest":"0\.[0-9]+\.[0-9]+" https://registry.npmjs.org/@xo-lang%2ftree-sitter-xo`
  Probe: `body "max_version":"0\.[0-9]+\.[0-9]+" https://crates.io/api/v1/crates/tree-sitter-xo`
- **More platforms:** FreeBSD amd64 and arm64 (decision 0573) and
  linux/riscv64 through LLVM (decision 0571), both in 0.51.1; windows/arm64
  with the native backend by default (decision 0569, 2026-11-09). Native
  riscv64 is Remaining item 2; the windows/arm64 archive is Done (above).
  Last verified 2026-12-01.
  Probe: `repo FreeBSD[[:space:]]\(decision[[:space:]]0573\) CHANGELOG.md`
  Probe: `repo riscv64 CHANGELOG.md`
  Probe: `repo windows/arm64[[:space:]]builds[[:space:]]with[[:space:]]the[[:space:]]native[[:space:]]arm64[[:space:]]backend[[:space:]]by[[:space:]]default CHANGELOG.md`
- **std docs on pkg.xolang.org at the release.** Refreshed to 0.51.1
  on 2026-11-15 (they were at v0.46.0); two commands per release
  (release CHECKLIST). Change the version in the probe at each release.
  Last verified 2026-12-01.
  Probe: `body std/json@v0\.51\.1 https://pkg.xolang.org/std/json/`
- **SQLite** (std/sqlite, decision 0534), beside Postgres. Last verified
  2026-12-01.
  Probe: `file std/sqlite.xo`
  Probe: `http 200 https://pkg.xolang.org/std/sqlite/`
- **Observability:** std/metrics (Prometheus exposition) and std/trace
  (decision 0325, spec 11.6), and OTLP export of both (std/otlp,
  decision 0539). Last verified 2026-12-01.
  Probe: `file std/otlp.xo`
  Probe: `http 200 https://pkg.xolang.org/std/otlp/`
- **Calling Xo from other languages:** `xo build --lib=shared|static`
  builds a C library (decision 0574), with a Windows DLL's import
  library. Last verified 2026-12-01.
  Probe: `repo xo[[:space:]]build[[:space:]]--lib=shared CHANGELOG.md`

## Related lessons from the 0.33.0 testers

Both testers' new bugs were in `use go` workflows (install, a fresh
clone, `mod tidy`, the newest Go), not the compiler. Tests of the
workflows a new user hits first (release smoke with `use go` and a
fresh-clone tidy, a newest-Go check) were milestone 0.34.0 work.
