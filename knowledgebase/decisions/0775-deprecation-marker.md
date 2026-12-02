# 0775: A deprecation marker in source, one diagnostic for every deprecated name

Status: Accepted (owner, 2026-12-01, xw decision #564; drafted by Xo Lang 1, task #1105; implemented in task #1106)

## Context

Decision 0567 rule 3 says a feature is deprecated in one minor release
and removed in a later one, and that the deprecation is a diagnostic
naming the replacement. Xo has no way to say "deprecated" in source, so
each deprecation so far was a check written by hand:

- XO0912 (decision 0387, 0.33.0): a vet pass matching `u.0` and
  `uuid.Uuid(s)`, retired in 0.34.0.
- XO0924 (decision 0578 step 6, task #1101, 0eb7d0bc4a): 54 lines in
  compiler/cli/core/vet.xo with a `match` over `(module path, name)`
  pairs for `png.Image`, `png.Model`, `jpeg.Image` and `jpeg.Model`, a
  new diagnostic code, an `xo explain` entry, a spec table row, and a
  checker change so that enum names in patterns are recorded. It has no
  fix, so `xo fix` cannot move a program to `image.Image`.

Each new deprecation costs a code, a compiler change and a seed-built
xo, which is why std authors avoid deprecating and remove instead. User
modules cannot deprecate at all. Rule 3 also has nothing to check it: a
`pub` std name can be removed with no warning first, and nothing
fails.

How other languages do it:

| | Go | Rust | Swift |
|---|---|---|---|
| Marker | a `Deprecated:` paragraph in the doc comment | `#[deprecated(since = "1.2", note = "...")]` | `@available(*, deprecated, renamed: "new", message: "...")` |
| Who reports | not the compiler: staticcheck SA1019, gopls, pkg.go.dev | the compiler, lint `deprecated`, a warning by default | the compiler, a warning |
| Automatic fix | `//go:fix inline` on a function or constant (Go 1.26 `go fix`) inlines its body at each call | none (the note is text) | `renamed:` gives a fix-it in the IDE |
| After removal | a plain "undefined" error | a plain "cannot find" error | `@available(*, unavailable, renamed:)` keeps the name as an error that names the replacement |

The table is from the languages' documentation as of mid 2026, not rechecked for this draft
(Go's `//go:fix inline` and `go fix` in 1.26 especially).

Xo already has `// xo:` comment directives (`// xo:allow CODE reason`,
spec 10.6; `// xo:params N`, spec 4), `derive` clauses after a
declaration, `///` doc comments that `xo doc` shows, check fixes that
`xo fix` applies (`Diag.fixes`, the `discard-reason` and
`map-get-or-fault` rewriters), and `xo fix --vet=CODES` for vet fixes
(decision 0653).

## The owner's answers (2026-12-01, xw decision #564)

- Warn everywhere: XO0925 is a checker warning in `xo check`, `xo
  build`, `xo vet` and the language server (as proposed; not vet only).
- Tombstones are dropped at 1.0's first frozen edition.
- `use inline` goes in the first implementation (section 3), not a
  later decision.

## Decision

### 1. The marker

A comment directive among the comment lines directly above a `pub`
declaration, the same placement as `// xo:params`:

```xo
/// A decoded PNG image.
// xo:deprecated 0.57 use image.Image: std/image's Image has the same fields
pub struct Image { ... }
```

The form is `// xo:deprecated SINCE [use NAME | use = NAME | use inline] [: MESSAGE]`:

- `SINCE`, required: the release that first reports it (`0.57` or
  `0.57.1`). An unparsable SINCE is XO0926 in the declaring module. In
  std a SINCE later than the minor after std/VERSION is XO0926 too (main
  keeps the last release's VERSION while the next minor is made, so a
  marker names at most that minor); a user module's versions are
  its own, so its SINCE is not compared with anything.
- `use NAME`, optional: the replacement, a name as a caller writes it
  (`image.Image`, `strings.cut`, `Model.Rgb`). When the replacement has
  the same shape (a renamed type, function, constant or variant, the
  same parameters), the marker can say `use = NAME`, and only then does
  the diagnostic carry a fix (section 3).
- `MESSAGE`, optional: free text after `:` for what `use` cannot say
  ("a `match` over it needs a `_ =>` arm").

It can mark a top level `fn`, a method, a `struct`, `enum`, `interface`,
`const` or type alias, a struct field, and an enum variant (on the
comment lines above the field or variant). It can also mark a whole
module with `// xo:deprecated module SINCE [use PATH] [: MESSAGE]` in
one of its files, which the checker reads once per module; each import
of the module from another module is then the warning.

A `use` NAME is a name of the declaring module (`twice`, `Model.Rgb`)
or `IMPORT.NAME` through one of the declaring file's imports
(`image.Image`); a first segment that is neither is XO0926.

A comment directive and not new syntax because the marker has no
meaning for the program: code builds the same with or without it, it
is a fact for the tools. This follows `// xo:allow` and keeps the
grammar, the formatter and every backend unchanged. `xo doc` shows the
marker as a "Deprecated since 0.57: use image.Image" line.

### 2. How it is reported

- **One new code** for every marked name, **XO0925**, a **checker
  warning**, so
  `xo check`, `xo build`, `xo vet` and the language server all show it,
  as Rust and Swift do. It never fails a build.
- Message: "`png.Image` is deprecated since 0.57" with a note per
  `use` and MESSAGE: "write `image.Image`: std/image's Image has the
  same fields".
- Reported where a name resolves to a marked declaration, read from the
  checker's name records (the pass XO0924 already makes): a type, a
  call, a literal, a pattern, a field access, a method call.
- **Not reported** inside the module that declares the name (std's own
  uses of a std name, a library's own uses), as Go does; the
  declaring module is changing on its own schedule. A use from another
  module of the same workspace is reported.
- `// xo:allow XO0925 reason` keeps a use, as for every vet and checker
  warning. A marked name used inside another marked declaration is not
  reported (a deprecated wrapper calling another deprecated name).
- `--json` output carries `deprecated_since` and `use` as fields, so an
  agent can sort its warnings by how soon they break.

### 3. How xo fix rewrites attach

- `use = NAME` (the same shape): the diagnostic's `fixes` replace the
  written name's span with NAME, adding the `use` line for NAME's module
  when the file lacks it. Plain `xo fix` applies it, like XO0206's fix:
  a check fix needs no `--from` (it is not a migration between drafts).
- `use NAME` without `=`: a note only, no fix (a different shape needs
  a person or an agent).
- `use inline` (Go's `//go:fix inline`, in the first implementation by
  the owner's answer): the marked function's body must be one expression
  (XO0926 otherwise). At each call written as `MOD.f(args)` or
  `recv.m(args)`, the fix writes the body in place of the call: each
  parameter replaced by its argument (in parentheses unless it is a name,
  a literal or a selector chain, or stands alone in an argument slot),
  the call's receiver for a method's receiver parameter, the declaring module's
  members qualified with the caller's import name, the declaring file's
  imports mapped to the caller's names, the whole in parentheses unless
  the body is a call, a name or a literal. There is no fix (the note
  alone) when an argument is missing, a parameter used twice gets an
  argument that is not a single token (its effects would repeat), the
  call is inside a string interpolation, or the body needs an import the
  caller lacks.

### 4. Removal, and how it fits decision 0567

- 0567 rule 3 becomes checkable. A removal of a `pub` declaration of
  std (apidiff's "removed" in compiler/xo/apidiff.xo) is allowed only
  when the base had the declaration marked with a SINCE older than the
  current minor; a TestStdChecks step compares against the last release
  tag and fails otherwise. A marker whose SINCE is two or more minors old
  is listed by `xo dev deprecations` (std only) as due for removal.
- The removal minor replaces the declaration with a tombstone:
  `// xo:removed 0.58 Image use image.Image [: MESSAGE]` (`// xo:removed
  SINCE NAME [use NAME2] [: MESSAGE]`; NAME is `Type.member` for a
  method or a variant) on a line where the declaration was. A use of the name then fails with the usual unknown-name error
  plus a note "removed in 0.58: write `image.Image`", Swift's
  `unavailable`. That note is 0567 rule 2's "diagnostic that names the
  replacement" with no extra code. Tombstones are dropped at 1.0's
  first frozen edition (owner, 2026-12-01).
- A deprecated form keeps its meaning (0567 rule 3); the marker changes
  nothing at run time.
- Diagnostic codes keep 0567 rule 4: XO0925's meaning is "a name marked
  deprecated", fixed once; XO0926 is a malformed marker. XO0924 moves
  onto the marker (std/png and std/jpeg mark their types) and is retired
  in the spec table like XO0912; new deprecations use the marker, not a
  new code.
- Flags and commands (`--hybrid`) are outside the marker: they are not
  names in Xo source. They keep the warning-on-use rule of spec 10.1.

### 5. What stays the same

CHANGELOG still records each deprecation and its removal (0567 rule
2); `std/changes/MODULE.md` records a std one (decision 0276); the spec's
"Changes in 0.N" lists a language-level one.

## Consequences

- A std deprecation becomes a one line change in std (plus CHANGELOG
  and std/changes), no compiler change and no new code. #1101's 54 lines
  and its checker change would have been four marker lines with
  `use = image.Image` on the two Model enums and `use image.Image` with a
  message on the two Image structs.
- User modules can deprecate their own API with the same tool, which
  matters for published modules on the proxy.
- Implementation size (estimate, unverified): the directive parse next
  to `// xo:params` in the checker (declarations, fields, variants,
  modules), one reporting pass over the name records, the fix, the
  tombstone note, `xo doc`'s line, the stdchecks step, `xo explain` and
  the spec. It changes compiler/check, so it gates on selfbuild plus
  seedbuild. A std module may use the marker only once the seed reads
  it: a seed that ignores the comment simply does not warn, so there is
  no seed cut.
- Risk: a checker warning in `xo build` output for every use is noisy
  for a large program on an old API; `xo build` prints at most 3
  XO0925 warnings per declaration and a count line for the rest, and
  `xo check`, `xo vet` and `--json` print all.

## Alternatives

1. **Go's doc paragraph (`/// Deprecated: ...`)**: no new form, but
   free text with no SINCE or replacement for tools to read, and Go needs
   separate tools to report it. Rejected: 0567 wants the diagnostic to
   name the replacement, which needs structure.
2. **New syntax, a `deprecated(since: "0.57", use: image.Image)` clause
   after the declaration like `derive`**: checked names in `use` at
   parse time. Rejected for now: a grammar, formatter and parser change
   for something that has no run time meaning; the directive's `use`
   is checked by the checker anyway (an unknown NAME is an error in the
   declaring module).
3. **Report in `xo vet` only (Go's model, and XO0912/XO0924's)**: quieter
   builds, but an agent that runs only `xo check` or `xo build` misses
   the warning until the removal breaks it. Rejected: the point of
   deprecating first is that the warning is seen.
4. **Keep writing one check per deprecation**: what #1101 did. Rejected:
   a compiler change and a code per deprecation, nothing for user
   modules, and no check of 0567 rule 3.

## Implementation (task #1106)

- compiler/parser/depmark.xo finds the marker lines (comment lines the
  lexer reports, so a marker's text inside a string literal is none) and
  puts them in the interface text, so a marker change re-checks the
  modules that use the name; the parse's binary form and std's export
  records carry them.
- compiler/check/deprecated.xo reads them (XO0926), reports each use
  (XO0925) from the checker's name records, and makes the `use =` and
  `use inline` fixes and the tombstone notes.
- compiler/xo/diag.xo caps a build's XO0925 lines (cap_deprecated).
- `xo dev deprecations` (compiler/xo/deprecations.xo) lists std's
  markers, `due` on one whose SINCE is two or more minors before the
  minor in development (the minor after std/VERSION); `--check REV`
  compares each std module that differs from REV (apidiff's `api_side`,
  which now records each declaration's marker SINCE) and exits 1 on a
  `pub` declaration removed or made not `pub` with no marker at REV (a
  method of a marked type and any part of a module with a module marker
  may go; an enum, struct or interface the work tree declares as a `pub`
  type alias of the same name keeps its name and is not a removal, task
  #1101, 2026-12-02: `jpeg.Subsample` became `pub type Subsample =
  image.Subsample`).
- TestStdChecks runs `--check` against the last release, the tag `v`
  plus std/VERSION (pushq runs it on each std push; about 10 s against
  v0.56.0), and skips with a log line in a checkout without that tag (an
  offload host's bundle may hold only an old tag such as v0.37.0, whose
  removals since were never marked).
- XO0924 moved onto the marker (std/png, std/jpeg) and is retired
  unreleased; while main holds the last release's std/VERSION, a std
  marker may name the minor after it.
