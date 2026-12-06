# A loopback test server must close its connection first

Status: Observed (2026-12-06, darwin/arm64, tasks #1582 and #1588)

## Symptom

A test or property that makes thousands of loopback TCP exchanges in one
process starts failing partway through, with no change to the code: the
first ~16,000 exchanges pass and every later one fails. std/dns's
truncated-answer retries reported "server misbehaving"; a plain dial
test would report a connect error. Running the same test with
`XO_THREADS=1` fails at the same point, so it is not a task race, and
Go's own net package doing the same dials can pass on the same machine.

## Cause

The test server answered each request and then kept the connection open
to read another. The client sent nothing more, closed first, and every
connection it closed left its local port in TIME_WAIT. Darwin's loopback
ephemeral range is about 16,384 ports, so once a burst of tests put that
many client sockets in TIME_WAIT, `connect` could not get a local port.
The system-wide count shows it: `netstat -an -p tcp | grep -c TIME_WAIT`
climbs by one per exchange and the failures start near 16,400. A run
started while the earlier run's TIME_WAIT entries are still draining
fails from its first case, which is why it looked like "about 1 process
run in 3".

## Fix

Have the server answer its one request and then close first: the reply
is already in the client's buffer, and the client sees EOF after it.
TIME_WAIT then belongs to the server's side, and the client's ports are
free for the next connection. A fresh listener port per case helps too:
a client port in TIME_WAIT conflicts only with the same server address,
so the next case's new server port lets the client reuse its ports even
while the old entries drain. std/dns's `dnf_serve_conn` and
internal/goref/dns's replay server now answer one query per connection
and close (task #1582); the std/testing peer fixture's `peer_serve`
takes the same shape for its client (task #1588).

Do not fix this by sleeping for TIME_WAIT to expire in the test, and do
not set SO_LINGER 0 just to force RST: the DNS client closes as Go's
resolver does, and the server side of a test is what is under the
test's control.
