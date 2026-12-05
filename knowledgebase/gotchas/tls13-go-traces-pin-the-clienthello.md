# The tls13_go golden's traces pin the client's ClientHello

Status: Observed 2026-12-05 (task #1460).

Symptom: after a change to the TLS 1.3 client's ClientHello (44ffb67b26,
task #1399: Go's makeClientHello order), the llvm golden tls13_go fails on
every backend: the first trace's flight goes on, every other ends in
"local error: tls: bad record MAC". The std/tls tests pass. The hourly
amd64 sample caught it first (2026-12-04 11:48pm); the arm64 llvm suite
runs every 12 hours.

Cause: the golden replays recorded Go crypto/tls server traces. The
server's Finished, CertificateVerify and traffic keys cover the
transcript, which holds the client's ClientHello; any change to its bytes
(an extension, its order, a length) invalidates every recorded server
flight.

Fix: re-record the traces with internal/llvm/testdata/tls13gen (a Go
crypto/tls server on loopback driven by the Xo client through
tls13.replay; command in its header), then refresh want.txt (the expired
and no root lines' alert records change). A ClientHello change runs
`go test ./internal/llvm -run 'TestGolden/tls13_go$'` before its push.
