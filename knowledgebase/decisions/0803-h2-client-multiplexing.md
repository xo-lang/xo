# 0803: std/http's HTTP/2 client multiplexes streams on one connection

Status: Proposed (xo-lang-1, 2026-12-08; task #1724, found by #1721 item 6 of decision 0802)

## Context

std/http's HTTP/2 client (std/native/llrt/hclient.xo, http1.xo h2_*) uses a
connection for one request at a time. `pool_take` hands an idle connection
to a request and `pool_put` takes it back when the exchange ends. The
connection's protocol state (`http1.H2State`: HPACK, windows, the server's
settings, the next stream id) is moved out to that one exchange (`H2X`),
whose own task pumps the socket (`h2_pump`). Concurrent requests to one
host therefore each dial their own connection (measured 2026-12-08: two
concurrent GETs, two connections; ~/xo-lead/notes/xo-lang-1/t1721-item6.md).

Go's http2 Transport (golang.org/x/net/http2 transport.go, bundled in
net/http) multiplexes. A ClientConn carries many streams up to the peer's
SETTINGS_MAX_CONCURRENT_STREAMS, and past that cap it dials another
connection (StrictMaxConcurrentStreams false) or the request waits for a
stream slot (true). grpc-go's transport behaves like the strict mode. One
goroutine per connection (clientConnReadLoop) reads every frame and hands
each to its stream. Senders share the connection under cc.wmu (frames)
and cc.mu (state, stream ids, flow control).

Xo's client runs no background tasks of its own: every task belongs to a
scope the program owns (core 7; decision 0711 states it for std/grpc; the
idle pinger takes a task.Group from the program). A read loop per
connection would be such a task.

## Decision (proposed)

Port x/net's transport model, except for its read goroutine:

1. **A shared connection.** A pooled HTTP/2 connection has a shared state
   record (today's H2State plus Go's ClientConn fields: the stream table by
   id, the count of active streams, the peer's max concurrent streams,
   GOAWAY's last stream id, the connection's send and receive windows),
   guarded by a connection lock (cc.mu). Frames go out under a write lock
   (cc.wmu). A stream's HEADERS are HPACK encoded and its id assigned
   under the write lock, so ids rise in the order the frames go out
   (RFC 9113 5.1.1).
2. **Reader election instead of a read goroutine.** A stream that needs
   input (its head, body bytes, window, or the end) becomes the reader if
   no stream holds the role, and reads frames. It dispatches each frame as
   clientConnReadLoop does: HEADERS and CONTINUATION decoded with the
   shared HPACK decoder in frame order; DATA into the stream's buffer, with
   flow control; WINDOW_UPDATE, RST_STREAM, SETTINGS (acked), PING (acked;
   the keepalive and idle pinger's acks), GOAWAY. It wakes the stream each
   frame is for. When its own stream has what it waited for, it gives up
   the role and wakes one stream that still waits, which takes it over. A
   stream whose task is canceled sends RST_STREAM, leaves the table, and
   hands the role on if it held it. No task outlives the requests that
   use the connection, and a connection with no streams has no reader,
   as today's idle pooled connection (the idle pinger reads its PING ack
   as it does now).
3. **The pool hands out shares.** `pool_take` returns a connection with a
   free stream slot (active < the peer's cap, not GOAWAY, not broken) and
   counts the stream. `pool_put` uncounts it, and a connection with no
   stream stays pooled for the idle limits as today. With every connection
   at its cap, a request dials another (Go's default). With the new
   `http.H2Config.strict_max_concurrent_streams` it waits for a slot
   (x/net's StrictMaxConcurrentStreams). std/grpc's client turns strict on,
   as grpc-go's transport behaves (decision 0802 item 6, which this
   replaces).
4. **Failure modes as Go's.** A stream above GOAWAY's last id is retried on
   a new connection (canRetryRequest). REFUSED_STREAM is retried. A
   connection error fails every stream on it. A request body's stream
   resets alone without breaking the connection (today's behavior).
5. **Stages**, each with its tests and pushes after the 0.60.0 seed:
   (a) the shared record and the reader election for buffered requests
   and responses; (b) streamed request and response bodies and duplex
   (decision 0404) on it; (c) the cap, strict mode, std/grpc's strict
   client and TestServer_MaxHandlers; then decision 0802 item 4 (connect
   and backoff) on the shared connection. x/net/http2's transport_test.go
   tests that apply are ported by stage. The speed claim carries an
   `xo bench --ab` result on a many-small-requests HTTP/2 benchmark
   (concurrent GETs to one host), run on host 1.

## Consequences

- Concurrent requests to one host share a connection: fewer dials and TLS
  handshakes, and a server's per-connection limits now apply to them (the
  grpc-go behavior TestServer_MaxHandlers checks).
- One stream's slow consumer no longer has the connection to itself: its
  buffered DATA counts against the connection window as in Go (Go's
  transport has the same coupling; stream windows bound it).
- The handoff adds a wakeup on the path where the reader's own stream
  finishes while others wait. A single request on a connection reads as
  today (it is the only reader).
- hclient's exchange record (X_*) splits into a connection share and a
  stream; http1's H2X keeps its stream fields and points at the shared
  state.

## Alternatives

- A read loop per connection in a runtime owned scope (the server's
  hserve.srv_group model): Go's shape, but a client background task no
  program scope owns, against core 7 and decision 0711.
- A read loop in a task.Group the program passes (with_idle_pings' model):
  multiplexing would then need an opt-in on every client, and a client
  without the group would keep one request per connection.
- Strict mode alone on today's pool (one connection per host, requests
  wait): serializes every call, and a long stream blocks the others
  (rejected in #1721).
