# A std/http connection change gated on stdfast alone left a network golden stale

Status: Observed (2026-12-08, task #1712).

## Symptom

The amd64 hourly at ad7cd2d959 failed the golden http_client_keepalive:
`after request close: 200 conns=6`, want `conns=5`. It fails the same
way on arm64 (`TestGoldenRun/http_client_keepalive`), every run: not a
flake, though the amd64 hourly fails a different network golden most
days.

## Cause

eab3e3f1d6 (task #1652) stopped a connection that carried a request
with `Connection: close` from going back to the client's pool, as
net/http does. The golden's own comment says the next request dials,
but its want.txt had recorded the old reuse. The push gated on what
`pushq --needs` asked for (stdfast: the module's tests and corpora),
which runs no golden, so the stale want.txt reached main.

## Fix

e490da9df1 updated want.txt (conns=6). For a std/http, std/net or
llrt http change that alters connection behavior (pooling, keep-alive,
close, timeouts, head or body limits), also run the network goldens
that exercise it before the push, on arm64:
`XO_CLI=$PWD/bin/xo go test -count=1 ./internal/arm64/ -run 'TestGoldenRun/http_' -v`
(lead, 2026-12-08), and read that the subtests ran.
