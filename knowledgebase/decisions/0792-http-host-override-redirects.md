# 0792: a request Host override rides relative redirects only

Status: Accepted (lead, 2026-12-06; xo-lang-2, task #1652). Supersedes 0541 item 3.

## Context

Decision 0541 item 3 made `Request.with_host(host)` Go's `Request.Host`, sent "for the first host's requests". The
client read that as every hop whose URL host is the first one, so a redirect through an absolute `Location` back to the
first host still carried the override. Go's `Client.Do` decides per hop: it sends the initial request's Host only on a
redirect whose `Location` is relative (`url.URL.IsAbs` false), and an absolute `Location` gets its own host, even back
to the first one. net/http's TestClientCopyHostOnRedirect (go1.26.11) checks it: `/` and `/hop` (a relative redirect)
see the override, `/final` (an absolute one to the same server) sees the server's own host.

## Decision

`Request.with_host(host)` is the Host of HTTP/1.1 and the `:authority` of HTTP/2 on the request and on each redirect
whose `Location` has no scheme (a path, a relative reference, or `//host/...`); a redirect through an absolute
`Location` sends that URL's host. The rule is per hop, as Go's: a relative hop after an absolute one sends the override
again. The connection and the TLS name stay the URL's (0541 unchanged there).

## Consequences

- A program that set a virtual Host and was redirected through an absolute URL to the same server now sends the
  server's host there, as a Go client does; CHANGELOG says so, and std/changes/http.md has the fix entry.
- llrt http1's `client_do` keeps one flag, whether the Location followed had a scheme.
- Test: std/native/http_test.xo "a Host override rides relative redirects only, as Go's TestClientCopyHostOnRedirect"
  fails before the change and passes.

## Alternatives

- Keep 0541's first-host rule and note the difference from Go: rejected, std follows Go's net/http where it fits
  (decision 0276), and nothing in std relied on the old rule (no golden or corpus test redirects with `with_host`).
- Drop the override on every redirect: simpler, but differs from Go for relative redirects, which TestClientCopyHostOnRedirect
  checks.
