# 0798: std/http Router host patterns and a non-faulting pattern check

Status: Accepted 2026-12-07 (owner, xw decisions #774 and #775 on ask #756: "yes to both, Go's semantics, as an ADR"; the API below proposed by xo-lang-2, task #1678).

## Context

std/http's `Router` follows Go 1.22's `ServeMux` patterns (`[METHOD ]/path`,
`{name}`, `{name...}`, `{$}`, decision 0238's successors and task #238),
with two gaps that Go's own tests show (task #1643, Go test parity):

- Go's patterns take an optional host, `[METHOD ][HOST]/[PATH]`
  (`example.com/path`). std has no host part: a pattern whose first
  character is not `/` is refused. 13 cases of Go's
  `TestServeWithSlashRedirectForHostPatterns` (and the host rows of the
  routing and conflict tests) cannot be ported.
- Go's `Handle` panics on a bad pattern and on a conflict; std's `handle`
  faults the same way (`check_pattern`, `check_conflicts`). A program that
  builds routes from configuration has no way to ask whether a pattern is
  good without faulting. Go's 21 `TestParsePatternError` rows test the
  parser's error text, which std computes (`pattern_error`) but does not
  expose.

## Decision

1. **Host patterns, Go's semantics.** A pattern is
   `[METHOD ][HOST]/[PATH]`: the text before the first `/` (after the
   method) is the host. A host may not contain `{` (Go's error `host
   contains '{' (missing initial '/'?)`), and a pattern with no `/` is
   Go's `host/path missing /`.
   - Matching: the request's host is `Request.host()` with any port
     removed (Go's `stripHostPort(r.Host)`), compared exactly with the
     pattern's host. A request first tries the patterns whose host is its
     host; only when none matches (path and method) does it try the
     patterns with no host (Go's `routingNode.match`).
   - Precedence and conflicts: a pattern with a host wins over one without
     (Go's rule 1 in `pattern.go`); two patterns with different hosts, or
     one with a host and one without, never conflict; two with the same
     host conflict as two without would.
   - Redirects: the `/tree` to `/tree/` redirect and the clean path
     redirect consider host patterns as Go's `matchOrRedirect` does
     (Go's `TestServeWithSlashRedirectForHostPatterns`), and the allowed
     methods of a 405 come from both sets (Go's `matchingMethods`).
2. **A non-faulting check.**
   - `http.check_pattern(pattern: Str) -> () ! http.PatternErr` returns
     Go's parse error (`PatternErr.msg` is Go's `parsing "P": REASON`
     text, as `handle` faults with today) or `Ok(())`.
   - `Router.try_handle(pattern, h) -> () ! http.PatternErr` (and
     `try_handle_stream`) checks the pattern and its conflicts with the
     routes already added, and adds the route only when both pass; a
     conflict's error carries Go's `pattern P1 conflicts with pattern P2:
     WHY` text.
   - `handle` and `handle_stream` keep faulting on a bad or conflicting
     pattern, as Go's `Handle` panics: a literal pattern in source is a
     programmer error, and every existing caller keeps its behavior.
3. spec/std.md section 4.1, std/changes/http.md and CHANGELOG.md say so in
   the same change as the code; Go's 13 host-pattern redirect rows and 21
   `TestParsePatternError` rows are ported as tests with it.

## Consequences

- A pattern that std refused because it did not start with `/` (after the
  method) now parses as a host pattern; one with no `/` at all keeps
  failing, with Go's text. No pattern that std accepted changes meaning.
- Routing does one more lookup for a request whose host has patterns; a
  router with no host patterns keeps its single pass.
- Programs that load routes from configuration use `try_handle` and report
  the error instead of faulting.

## Alternatives

- Only `check_pattern`, no `try_handle`: a caller would still fault on a
  conflict, which only the router can see. Rejected.
- `handle` returning a Result: every existing caller would change, and a
  literal bad pattern would become a value to ignore. Rejected; the owner
  asked to keep `handle`'s behavior defined.
- Case-insensitive host matching: Go compares the host exactly; std
  follows Go (owner: Go's semantics).
