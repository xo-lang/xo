# 0803: std/http's HTTP/2 client multiplexes streams on one connection

Status: Accepted (owner 2026-12-08, xw decision #791; proposed by xo-lang-1, task #1724, found by #1721 item 6 of decision 0802)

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
2. **An elected I/O owner instead of a read goroutine.** A stream that
   needs input (its head, body bytes, window, or the end) becomes the I/O
   owner if no stream holds the role: it sends every stream's queued
   frames and reads frames. It dispatches each frame as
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

## As built (stages (a) to (b2), task #1724, 2026-12-08)

- The shared state is `H2Sh` (std/native/llrt/http1.xo) in a
  `Mutex[H2Sh]` the pooled connection holds. It is only taken through
  `sh_with`: the connection's lock word (hclient P_SMU) around
  `try_with`. `Mutex.with` is a cancellation point, and a canceled owner
  unwound there left the connection with no owner
  (gotchas/mutex-with-cancel-drops-handoff-role.md).
- The owner sends `sh.out` (every stream's queued frames), reads one whole
  frame (h2_read never splits one between owners), and gives it to its
  stream (`sh_frame`), waking that stream's park. Its stream ending, its
  deadline passing, or its task being canceled passes the role to the
  first waiting stream (`sh_handoff`). The connection's deadline word
  belongs to the owner; each stream keeps its own deadline (X_DL), and a
  kick (another stream queued output, or a source has data) ends the
  owner's read.
- A dial per key is single flight, as Go's clientConnPool.dialing: a
  request waits for a dial in progress and joins its connection. A waiter
  that times out or is canceled fails with that, not with a dial of its own.
- (b1) A streamed response's DATA is credited to its stream's window when
  its reader takes the bytes (x/net's bufPipe), not when the owner reads
  them, so an unread stream holds only its own window.
- (b2) A request body source (http.pipe, a duplex body, grpc's sends)
  stays with its stream's task, which pulls it outside the lock and arms
  it around a wait or read: the feeder's wake also wakes a parked stream
  (X_WPARK). After a pulled piece is sent the stream pulls again rather
  than reading. A shared stream that ended while it waited for its head
  (the owner read its whole response) is still returned open, so its
  trailers reach the caller (a whole response carries none).
- (c) Keepalive PINGs (send_ping_timeout) are the connection's: the owner
  sends one after send_ping_timeout of read silence (`H2Sh.rd_at`), and
  no ack within ping_timeout fails every stream with "http2: client
  connection lost", which is not sent again (x/net's healthCheck,
  closeForLostPing, canRetryError), except by a request that took the
  connection while it had no stream open: a connection that died idle
  is found dead by the request, which goes again on a new connection
  (net/http's retry on a reused connection; golden http_idle_pings,
  "a dead connection without idle pings"). A stream reset REFUSED_STREAM or
  PROTOCOL_ERROR by the peer before its response, or past a GOAWAY's
  last stream id, is sent again, as canRetryError (golang/go#47635), on
  any connection (its own dial's too), once, on a new connection (Go's
  Transport tries up to 6 times with a backoff; x/net
  TestTransportRetryHasLimit and TestTransportRetryAfterGOAWAY's cases
  are ported).
- Contention (measured with bench/perf/h2many, 8000 small GETs over one
  connection; host 1 C=32 went 207 to 124 ms, a Go twin 117 ms):
  - the owner handles every frame already buffered in one hold of the
    lock (`h2_read_buffered`), until its own stream ends (a frame for it
    after its end, such as a server's RST_STREAM NO_ERROR after the
    response, is the next owner's);
  - a whole exchange takes the lock about twice: `sh_begin` queues its
    HEADERS and, with an owner there, parks it in the same hold; the step
    that sees it end also takes it out of the table (`sh_take`). A parked
    whole-response stream is woken at its end only (`sh_wakes`), and the
    header checks and HPACK state allocation stay outside the lock;
  - P_SMU spins, then yields its task up to SH_YIELDS (128) times before
    it sleeps on the word: a worker thread asleep on it left its other
    tasks (the owner among them) unrun, and once one slept, every unlock
    made a futex wake (25% of a Linux profile). A sleeper count beside the
    word, so an unlock wakes only with a sleeper, measured slower (169 ms
    against 147 ms at 32 yields) and was not kept.
- `H2Config.conns_per_host` (owner 2026-12-08, xw #797): a client may
  spread its concurrent requests to a host over up to that many
  connections. A request with no idle stream slot dials another while
  fewer connections and dials than that exist for the key (`shared_count`),
  else takes the least loaded connection (`shared_take`). The default, 1,
  is Go's one shared connection; many small concurrent requests on
  loopback or a fast network run faster spread (bench/perf/h2spread,
  host 1 --ab at C=32: 48.09 ms spread against 30.16 ms with a
  connection per request and 123.6 ms on one; each stream still takes
  the shared path's lock and owner election).
- Not shared yet: requests with declared request trailers, and clients
  with idle pings (Client.with_idle_pings, which the idle pinger takes
  from the idle pool).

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
- On loopback, many small concurrent requests run slower over one
  connection than over one connection each: h2many on host 1 (linux/arm64,
  12 CPUs) at 32 tasks took 30.7 ms with a connection per request in flight
  and 124 ms shared, where Go's Transport (one shared connection, as
  here) took 117 ms. Go pays the same; the shared connection serializes
  reads through one owner. The gain is on real networks (fewer handshakes
  and dials) and in the server's limits applying.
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
