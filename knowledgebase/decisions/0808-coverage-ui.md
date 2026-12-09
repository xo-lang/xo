# 0808: coverage UI, `xo cover --html` and `xo cover --func`

Status: Accepted 2026-12-09 by the owner (xw decision #822; xo-lang-2, task #1875). Amends 0790.

## Context

Decision 0790 gave Xo coverage profiles: `--cover=func` (`mode: func`,
the functions that ran) and, under task #1628, `--cover=block` (Go's
`mode: set` format, `PATH:L0.C0,L1.C1 STMTS COUNT`). `xo test --cover`
prints one percentage per directory. Nothing showed which lines or
functions a profile left out: an agent read the raw lines, a person had
nothing to open. The owner (2026-12-09) asked for the view go tool cover
gives Go: `-html` for a page, `-func` for a table.

The profile is Go's format, so the first question was whether go tool
cover already reads it. Measured on host 2 (2026-12-09, xo at 7b670e85ad,
go 1.26, the 22 line program of cmd/xo/testdata/cover, its profile
written by `xo build --cover=block`; log
~/xo-lead/scratch/l2-1875-gocover.out):

| invocation | result |
|---|---|
| `go tool cover -func=block.out`, in the module root | fails: `cannot run go list`, no go.mod |
| `go tool cover -html=block.out`, same | fails the same way |
| both, with a stray `go.mod` (`module c`) added | `-func` fails: `main.xo:1:1: expected 'package', found fn` (it parses the file as Go to find functions); `-html` writes a page (2,742 bytes, 12 spans marked) |
| both, file names rewritten to import paths (`c/main.xo`) | fail: `package c is not in std` |

So `-func` cannot work (it needs Go's parser for function extents), and
`-html` works only by planting a go.mod in the user's module, gives no
per-function figures, and knows nothing of std's `std/` names or func
profiles.

## Decision

1. `xo cover --func=PROFILE [--dir=DIR] [-o FILE]` prints a table, one
   line a function, `FILE:LINE: NAME PERCENT`, columns aligned, then
   `total: (statements) PERCENT`, as go tool cover -func does. A block
   belongs to the function whose lines hold its first line. A func
   profile gives `ran` or `not run` for every function its files
   declare, and `total: (functions)` the share that ran. Functions are
   found with Xo's own parser; a method is `Type.name`.
2. `xo cover --html=PROFILE [--dir=DIR] [-o FILE]` writes one
   self-contained HTML page (its style and a few lines of script inline,
   nothing fetched; a light and a dark scheme), default PROFILE's name
   with `.html` for its `.out`: a picker over the profile's files, each
   with its percentage; per file, its functions with theirs, linked to
   their lines; the source with each line covered (a block that ran
   spans it and no block that did not), not covered, or not tracked. A
   func profile marks whole functions ran or not.
3. Files: the program's are read under `--dir` (default the working
   directory), as the profile names them relative to the module root;
   std's (`std/...`) from the std the xo uses. A file not there is
   `XO1533` (error), reported for every missing file before anything is
   written.
4. Merged or repeated blocks keep the larger count, as `xo test` merges.

## Consequences

- An agent gets the per-function table in one command; a person gets a
  page to open from disk or an artifact store, with no server.
- Function extents come from the parser, so a closure counts toward the
  function it is written in, and a block spanning two functions (none
  today) would count toward the first.
- `go tool cover` stays unsupported for Xo profiles; the ADR records
  why, so nobody adds a go.mod shim.
- Tests: cmd/xo coverui_test.go (block and func goldens for the table
  and the page, the page loads nothing from outside, XO1533 with no
  page written, the wrong --dir); `xo help cover` in the clihelp goldens.

## Alternatives

- Document `go tool cover -html` with a temporary go.mod: rejected, it
  writes into the user's module, has no per-function view and no
  `-func`.
- Emit a Go-shaped tree (a fake package per directory) for go tool
  cover: rejected, more moving parts than the page itself.
- A served page (`xo cover --serve`): not needed; one file opens
  anywhere. It can come later on the same report.
