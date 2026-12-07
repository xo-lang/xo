# 0791: a std `use c` binding std does not ship goes under the user cache

Status: Accepted 2026-12-06 (lead, task #1648: "give it a home outside std,
not just a private copy in the test"). Refines decision 0534's consequence
"std's binding cache is std/native/.xo/cbind, inside the std tree".

## Context

A `use c` binding is cached in `<module root>/.xo/cbind` unless
`XO_CBIND_DIR` is set, and std's module root is std itself. A checkout's
first build of a std module with `use c` (std/sqlite) therefore wrote
`std/native/.xo/cbind/...`, changing std/native's modification time and
listing. A build beside it that held std's record (`XO_STD_EXPORT`) then
saw the record's header fail (`cache stdx header failed`): the 0.59.1
cut's cmd recheck failed TestStdRecordKeepsCBinding this way on
2026-12-06. Earlier the same writes changed std's tree key and the run
cache's directory listing (gotchas/cbind-writes-into-std.md, 2026-11-08
and 2026-11-11); the fixes then were test-side (a shared test
XO_CBIND_DIR, a binding written before any test).

## Decision

- A std binding (one bind.std_key names: a header under std) is read from
  std's `.xo/cbind` when std has it there: a release ships std/sqlite's
  (0534 stage 2), and its std may be read only.
- Otherwise it is written to and read from `<user cache>/xo/cbind-std`
  (XO_CACHE_HOME, else XDG_CACHE_HOME, else ~/Library/Caches on macOS,
  else ~/.cache: the module cache's base). Its name is bind.std_key's (std
  relative paths and the header's bytes), so every std and every xo on the
  machine can share the directory.
- `XO_CBIND_DIR` still wins over both. A step that must put the binding in
  std names it: scripts/sqlite-prebuilt.sh (the binding release.sh ships)
  and internal/xotool EnsureStdBinding set
  `XO_CBIND_DIR=<std>/native/.xo/cbind`.
- A user module's binding stays in `<module root>/.xo/cbind`.

## Consequences

- No build writes into std's tree, so concurrent builds no longer race on
  std/native's stamps, and a read only checkout std builds std/sqlite.
- A checkout's std/sqlite binding is made once per user cache, not once
  per checkout.
- `cache stdx header failed` now names the stamp that failed (`file P`,
  `dir P`, or `no stamps`), for the next such report.
- Test: cmd/xo TestStdModuleUseC checks that a build of a std `use c`
  module writes nothing under std and puts the binding under the user
  cache (both fail at the base).

## Alternatives

- A private XO_CBIND_DIR in each test: hides the race from the tests and
  leaves users' concurrent builds (an editor's check beside a build)
  exposed.
- Leaving std/native/.xo out of the header's directory stamps: the stamp
  is std/native's own mtime, which any added entry changes; the header
  would have to compare names, and the run cache's listing has the same
  problem.
- The binding in the module cache: a different lifetime and layout
  (module@version paths); a sibling directory of the user cache is
  simpler.
