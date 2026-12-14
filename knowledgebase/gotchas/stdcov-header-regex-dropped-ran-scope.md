# stdcov read no `ran-scope:` header: its key regex stopped at the hyphen

Status: Observed (2026-12-14, task #2190)

## Symptom

`stdcov -release` called std/evidence/debug/race.md stale for "own code
changed since 02975987d (91 lines)", though the row records
`ran-scope: rt, own` (decision 0807) and none of the functions its runs
executed had changed much. Every row with the header was judged as if
it had none.

## Cause

readHdr (scripts/stdcov/release.go) reads `KEY: VALUE` lines up to the
first line that does not match `reHdr`, and `reHdr` was
`^([a-z]+): (.*)$`. `ran-scope:` has a hyphen, so the header stopped
there: `ran-scope:` and every later key (`race runtime:`, `go:`,
`command:`, a `measure:` after them) went unread. 0807's scoping, which
reads `ran-scope`, never applied to a real row; its unit tests built the
header map directly and passed.

## Fix

`reHdr` takes a hyphen or a space in a key
(`^([a-z][a-z0-9 -]*): (.*)$`); the header still ends at the blank line.
TestReadHdrKeys reads a fixture file through readHdr. A test of a rule
that reads a header should read the header from a file, not build the
map.
