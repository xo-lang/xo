# Xo

Xo is a small, statically typed language for backends and web services,
built for AI agents to write, check, cross compile, and debug. The
compiler and the `xo` toolchain are written in Xo (`compiler/`).

This file holds the rules for anyone working in this repository, person
or agent. Agents on the xo-lang team's machines read
[agent-workflow.md](knowledgebase/infrastructure/agent-workflow.md)
before their first task in a session (work queue, heavy.sh, gates, push
queue, hosts, and which tool answers which symptom). Why a rule exists
is in `knowledgebase/` (decisions/, infrastructure/test-policy.md); this
file is only the current rules.

## Safety (required)

- Never `pkill`, `killall`, or `kill` by name or pattern. `kill PID` only
  for a process you started and whose PID you captured yourself.
- Never stop, signal, or restart a process, service, VM, or app you did
  not start. A hung command: let its timeout expire.
- Secrets and private values (accounts, buckets, IPs, passwords, tokens)
  never go in tracked files, commit messages, or the website, and are
  never printed. Private values live in untracked `CLAUDE.local.md`.
- The maintainers decide releases, publishing, tags, and design choices.
  Read an outside project's contribution and AI policy before preparing
  anything for it.

## Where things live

- `spec/core.md`: the language, the source of truth for syntax and
  semantics, the current language only (decision 0830).
  `spec/changes.md`: what each draft changed. `spec/toolchain.md`: the
  xo command, diagnostics, debugging, targets. `spec/std.md`: the
  standard library surface.
- `compiler/`: the compiler and the `xo` CLI. `std/`: the standard
  library. Every compiler change lands in `compiler/`.
- `knowledgebase/`: start at its `README.md`, then the folder index for
  your area. `decisions/`: numbered ADRs. `gotchas/`: traps and how to
  avoid them. `infrastructure/`: toolchain, layout, build and test
  commands (`toolchain.md`), and every tool (`agent-tools.md`).
- `bench/paper/`: solutions written blind from the spec; never edit.

Before calling a feature missing, check `knowledgebase/decisions/` and
`knowledgebase/infrastructure/xo-at-a-glance.md`.

## Working on the code

- Find code with `xo def NAME`, `xo refs NAME`, `xo type FILE:LINE:COL`,
  `xo doc NAME`, and `xo symbols` before grep.
- Build `bin/xo` with `go run ./scripts/xobuild`; it rebuilds when
  compiler/ or a std module it uses changed. Go tests and scripts run
  `$XO_CLI`, else `bin/xo`. Never xobuild a dirty tree with ABI changes
  into the shared cache. Never test a newer std with an older `bin/xo`.
- Work in a git worktree, not the main checkout. Never `git stash`
  (shared across worktrees). Edit with absolute paths.
- Every bug fix lands with a test that fails before it and passes after.
  A speed regression gets a guard (an instruction-count or time-budget
  test) instead.
- Speed claims need an `xo bench --ab` result; profiles explain where
  time goes but never prove a speedup.
- Goldens: `want.txt` uses the exit/stdout/stderr layout (`xo dev
  new-golden`); run them through their tests (arm64 `TestGoldenRun`, llvm
  `TestGolden`) and check the run matched tests (a wrong `-run` passes
  as "no tests to run").
- A changed default runs the full suites of the packages it touches. A
  new `rt.*` intrinsic is lowered in the wasm runtime too.
- An old xo (a bisect step) runs with a private `XO_BACKEND_CACHE_DIR`
  and `XO_CACHE_HOME`, deleted afterwards.
- Commits: no attribution lines. A GitHub issue fix ends its message with
  `Fixes xo-lang/xo#N`, never `Fixes #N`.
- Every claim names its source (commit, log line, decision) or says
  unverified. Copy hashes and numbers from command output, never from
  memory.

## Keeping the knowledgebase current (required)

In the same change as the work:

- Syntax or semantics: update `spec/core.md` and add a line to
  `spec/changes.md`; code and spec never disagree. The spec cites no
  decision, date, or task: an ADR links to the spec section instead.
- A design choice: an ADR in `knowledgebase/decisions/NNNN-title.md`
  (Status, Context, Decision, Consequences, Alternatives). Reverse one
  with a new ADR marking the old `Superseded by NNNN`; never delete.
- A user-visible std change: an entry in `std/changes/MODULE.md`
  (decision 0276). Any user-visible change: a CHANGELOG.md line under
  Unreleased (Breaking entries say what users do).
- A surprise that cost more than one attempt: a gotcha (symptom, cause,
  fix; `Observed` or `Anticipated`).
- Changed commands, hosts, or tools: `knowledgebase/infrastructure/`, with
  `Last verified: YYYY-MM-DD` on facts that go stale.
- Every new file gets a line in its folder's `README.md`. Absolute dates,
  no em-dashes.

## Conventions

- Write **Xo** in prose; lowercase `xo` only for the CLI, `.xo`,
  `xo.mod`/`xo.lock`, and the `xo-lang` namespace.
- Go remains only in test drivers, scripts, and internal/goref: gofmt,
  standard library first, table-driven and golden tests under `testdata/`.
- Std follows Go's standard library: port Go's code, tests, and fast
  paths (with attribution) behind Xo's own API, with a timing row
  against Go's package.
- Diagnostics are JSON with stable `XOnnnn` codes: never change a code's
  meaning; add a new one.
- Seeds: release N builds with release N-1. If a seed cannot be fetched,
  stop and report.
- Xo stays on 0.x; only the maintainers declare 1.0.
