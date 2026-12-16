# std/grpc changes

## 2026-12-16: feature: AuthInfo.spiffe_id, the peer's SPIFFE ID (task #2353)

- Kind: feature
- Commit: this push
- Found by: the field-level std audit (owner decision 931, task #2343): credentials.TLSInfo.SPIFFEID was a gap
- Go reference: google.golang.org/grpc v1.85.0 credentials/tls.go (TLSInfo.SPIFFEID), internal/credentials/spiffe.go SPIFFEIDFromState and SPIFFEIDFromCert
- Change: `AuthInfo.spiffe_id()` reads the spiffe:// URI SAN of the peer leaf in `tls` (the client's on a server, the server's on a client); `spiffe_id_from_uris` is grpc-go's SPIFFEIDFromCert: at most 2048 bytes, a trust domain of 1 to 255 bytes, a path, and the certificate's only URI SAN, else None. A URI SAN that does not parse gives None (Go's x509 refuses such a certificate).
- Test: grpc_test.xo "spiffe_id_from_uris as grpc-go's SPIFFEIDFromCert" (grpc-go's table) and "AuthInfo.spiffe_id reads the peer leaf as grpc-go's SPIFFEIDFromState" (grpc-go's three test certificates)
- Timing: none (computed on request from the TLS state)
- Shipped in: not yet released

## 2026-12-09: fix: concurrent HTTP/2 requests over one shared TLS connection no longer crash the client or lose a call (task #1858)

- Kind: fix
- Commit: this push
- Found by: releaseeval 32-grpc-proto on v0.60.1 (3eb2172857, with #1854's fix), 1 of 4 runs: "grpc tls xo client -> xo server: missing: concurrent.64"
- Go reference: x/net/http2's Transport reads in its own goroutine while it writes; crypto/tls's ConnectionState is fixed once the handshake ends
- Change: three defects of a shared TLS connection (ADR 0803). A stream reading the connection's TLS state (Response.TLS, hclient.tls_neg) loaded the record its owner was replacing and used it after it was freed (SIGSEGV); the handshake's state is now kept once in the handle and read from there. A TLS write that waited for room did not read, so the server's keepalive PING went unanswered and it closed the connection ("unexpected EOF"); the write now reads into the TLS engine between waits, as #1854 made the plain write do. A kick (another stream's wake) ended a TLS write partway and failed every later write; a write now keeps its own deadlines only
- Test: grpc_test.xo `64 concurrent unary calls over TLS share a connection to an Xo server, round after round (task #1858)` fails 5 of 8 runs at the base (unexpected EOF, one crash) and passes 8 of 8

## 2026-12-09: fix: concurrent HTTP/2 requests on one shared connection no longer stall or corrupt the connection when its socket buffers fill (task #1854)

- Kind: fix
- Commit: this push
- Found by: releaseeval 32-grpc-proto on v0.60.1 (6bd6084dd0): "grpc unix xo client -> xo server: concurrent.64: go=ok=64 | xo-xo=ok=1"; grpc-go's client and server each passed against Xo's
- Go reference: x/net/http2's Transport reads in its own goroutine while it writes, so a peer that stops reading while it writes its responses still gets read
- Change: std/http (std/changes/http.md, the same day): a shared connection's owner (ADR 0803) whose write would block now reads what the server sent into the connection's buffer between short waits for room (hclient.send_plain's drain); Xo's server writes and reads in one task, so over a Unix socket (a few KiB of buffer) both sides blocked writing. A kick for the owner's read (a new stream) no longer ends a write partway: it left part of a frame on the wire and the server ended the connection with GOAWAY FRAME_SIZE_ERROR. A write that fails marks the connection: nothing more is written on it and no new stream takes it
- Test: grpc_test.xo `64 concurrent unary calls of up to 63,000 bytes share a connection to an Xo server (task #1854)` (Unix socket and TCP, the eval's keepalives) times out at the base (1 of 64 in the eval) and passes; 10 of 10 repeated Unix runs of 64 calls passed in about 0.5 s each

## 2026-12-08: feature: connect before the first call, with backoff (task #1721)

- Kind: feature (decision 0802 item 4)
- Commit: this push
- Added: `Client.connect(clock, timeout)`, `with_connect_params`, `ConnectParams`, `Backoff` and `reset_connect_backoff`, over std/http's `Client.h2_connect`
- Go reference: grpc-go v1.79.2 dialoptions.go WithConnectParams, WithBlock; backoff.Config; ClientConn.ResetConnectBackoff
- Test: TestDialWithTimeout, TestDialWaitsForServerSettings, TestDialWaitsForServerSettingsAndFails, TestCloseConnectionWhenServerPrefaceNotReceived, TestBackoffWhenNoServerPrefaceReceived, TestResetConnectBackoff, TestWithConnectParams, TestConnectParamsWithMinConnectTimeout and TestDialContextCancel ported (std/grpc_test.xo); TestServer_MaxHandlers, ported with task #1724, left skipped.txt

## 2026-12-08: test: the 38 skipped grpc-go tests cited with their reasons (task #1782)

- Kind: test (task #1782, decision 0802)
- Commit: this push
- Cited: the 38 grpc-go v1.79.2 tests std/grpc still cannot answer, each with its reason in std/grpc_test.xo's parity header: decision 0802 items 4 to 6 not on main yet (connecting and backoff, server stop, the strict HTTP/2 client, 18 tests), item 2's by-design skips (3), the five Wrapped tests (Xo has no error wrapping), and the 12 not proposed (grpc-go's plugin and option machinery)
- Go reference: grpc-go v1.79.2's test files; the same rows are in std/evidence/grpc/gotests/skipped.txt
- Test: grpc's parity is 83 of 83 named (45 ported, 38 cited); no skipped.txt rows were ported, so the file keeps them with the same reasons

## 2026-12-08: behavior: calls share the client's HTTP/2 connection and wait at the server's stream cap (task #1724)

- Kind: behavior (ADR 0803, replacing decision 0802 item 6)
- Commit: this push
- Change: a client's calls to one target run as streams of one HTTP/2 connection (std/http's shared connections) and, as grpc-go's transport, a call over the server's MAX_CONCURRENT_STREAMS waits for a stream instead of opening another connection (`client` sets `H2Config.strict_max_concurrent_streams`; `with_keepalive` keeps the rest of the client's HTTP/2 settings)
- Go reference: grpc-go v1.79.2 internal/transport http2_client.go (streamQuota, waiting for the server preface)
- Test: grpc-go's TestServer_MaxHandlers ported (std/grpc_test.xo)
- Affected: Xo 0.59.1 and earlier, native backends

## 2026-12-08: feature: graceful stop through std/http's Stopper (task #1721)

- Kind: feature (decision 0802 item 5)
- Commit: this push
- Added: grpc-go's GracefulStop is `http.Server.with_stopper` on the server that serves `Server.router()`; Stop is the cancel of the scope serving it
- Go reference: grpc-go v1.79.2 server.go Stop, GracefulStop, ErrServerStopped
- Test: TestStopBeforeServe, TestGracefulStop (server_test.go and test/gracefulstop_test.go) and TestServer_GracefulStopWaits ported
- Shipped in: not yet released

## 2026-12-08: feature: the client's AuthInfo (task #1721)

- Kind: feature (task #1721, decision 0802 item 7)
- Commit: this push
- Added: `ClientCall.auth_info()`, the connection's security as the client sees it: "tls" with the TLS state std/http's client stream has (the server's certificates), else insecure, as grpc-go's ClientHandshake AuthInfo
- Go reference: grpc-go v1.79.2 credentials/tls.go ClientHandshake, credentials_test.go
- Test: TestClientHandshakeReturnsAuthInfo and TestServerHandshakeReturnsAuthInfo ported (the client's and server's AuthInfo of one TLS connection agree); grpc's parity is 45 of 83 named (was 43), 38 in std/evidence/grpc/gotests/skipped.txt

## 2026-12-08: feature: status conversion, typed details, multi-valued metadata and header list size (task #1720)

- Kind: feature (task #1720, decision 0802 items 1 to 3 and 8)
- Commit: this push
- Added: `status`, `status_err`, the `GrpcStatus` interface with `from_error`, `code_of`, `convert`, `from_deadline` and `from_canceled` (grpc-go's status package over Xo's typed errors); `Status.with_details` and `detail_list` over std/protowkt's Any (google.rpc.Status's details); `Md` with `md_pairs`, `md_join`, get, set, append, delete and the client's outgoing metadata (`with_outgoing_md`, `append_outgoing_md`, `outgoing_md`); `Client.with_max_header_list_size` and `max_header_list_server`
- Go reference: grpc-go v1.79.2 status/status.go, metadata/metadata.go, dialoptions.go WithMaxHeaderListSize, server.go MaxHeaderListSize
- Test: 26 grpc-go tests ported in std/grpc_test.xo (status, details, metadata, header list size); grpc's parity is 43 of 83 named (was 17), 40 in std/evidence/grpc/gotests/skipped.txt
- Shipped in: not yet released

## 2026-12-08: fix: a unary call reads to the end of the response, and the canonical target is grpc-go's (task #1715)

- Kind: fix (task #1715)
- Commit: this push
- Found by: porting grpc-go v1.79.2's tests (TestUnaryClient_ServerStreamingMismatch, TestParsedTarget_Success_WithoutCustomDialer, TestClientConnCanonicalTarget)
- Fixed: a unary call answered with two messages took the first and dropped the rest; as grpc-go it now fails with Internal "cardinality violation: expected <EOF> for non server-streaming RPCs, but received another message", or with the receive limit's ResourceExhausted when the second message is too large; a response with no message is grpc-go's "cardinality violation: received no response message from non-server-streaming RPC" (was "grpc: no response message"). Client.canonical_target gives a target of an unregistered scheme grpc-go's `dns:///` (`a:b` is `dns:///a:b`, was `a:b`) and a registered one as `scheme://authority/endpoint` without its query or fragment (`dns:host:1` is `dns:///host:1`, `unix:/abs` is `unix:///abs`); Client.target of an empty target is "" (was the base URL `http://`).
- Go reference: grpc-go v1.79.2 stream.go recvMsg; resolver.Target.String; the canonical targets are the ones grpc-go v1.79.2's NewClient prints
- Test: std/grpc_test.xo's grpc-go parity section (13 grpc-go tests ported; the 66 std/grpc cannot answer, each with what it lacks, in std/evidence/grpc/gotests/skipped.txt)
- Shipped in: not yet released

## 2026-12-05: test: the raw HTTP/2 property draws the wire harness's cases; TestGrpcFuzz retired (task #1519)

- Kind: test
- Commit: this push
- Found by: decision 0764 stage F's harness retirement (task #1519); the property was already in place for task #1519
- Go reference: grpc-go v1.85.0's client (internal/goref/grpc's `call` kind)
- Test: std/grpc_test.xo "std/grpc's client reads a raw HTTP/2 response as grpc-go's does (task #1519)", now drawing a non-200 :status and the harness's content types (application/grpcx, Application/GRPC, text/html), 500 cases on each of seeds 1 to 5 pass on the Mac
- Timing: none
- Shipped in: not yet released

The generator now takes the harness's :status pool (one case in twelve is
a 404, 500, 503, 429, 401, 403, 502, 504, 400 or 302) and its other
content types. Under v1.85.0 a non-200 with a gRPC content type is a
normal call (the status is never read); with any other type the HTTP
status's code is the call's, so such a case carries no grpc-status (a
trailer code equal to the transport's would make the client's own text
the compared message). TestGrpcFuzz, its cannedserve/cannedclient oracle
modes and its stdproven line go; the fuzz rotation runs the property.

## 2026-12-05: test: the raw HTTP/2 peer's closes leave the client's port free (task #1588)

- Kind: test
- Commit: this push
- Found by: task #1588, on the raw HTTP/2 property: 200 cases left 93 to 200 loopback TIME_WAIT entries at the client's ephemeral ports
- Go reference: none (the order of the two closes)
- Test: std/grpc_test.xo "std/grpc's client reads a raw HTTP/2 response as grpc-go's does (task #1519)": 200 cases leave 93 (the cases whose drawn response the client refuses and aborts first); a clean case leaves none
- Timing: none
- Shipped in: not yet released

The test's own server already half-closed its write side after the
trailers (a full close with the client's frames unread resets the
connection, which is what the Post: EOF failures were); the reference's
call server now half-closes too, so a client that reads its response
closes passively and its port is not held. The entries left are the
errors' own: the client aborts a malformed response before the server's
final close, and that close is its. The symptom and the rule are
knowledgebase/gotchas/loopback-test-server-close-first.md (ds-1's
std/dns fix, task #1582).

## 2026-12-05: fix: retryThrottling is kept when no methodConfig is set (task #1590)

- Kind: fix
- Commit: this push
- Found by: the service_config property's seed sweep (task #1366): `{"retryThrottling":{},"loadBalancingConfig":[...]}` answered without the throttle, where grpc-go keeps it (its parse returns before the throttling check when there is no methodConfig)
- Go reference: grpc-go v1.85.0 service_config.go parseServiceConfig (the early return before the range checks)
- Test: the corpus case std/testdata/fuzz/service_config_json_accepts.../5731042ff3a24743, which answers ok without "throttle 0 0" at the base and passes
- Test: the same property, 3,000 cases on each of seeds 1 to 4 (pure, on the Mac); the module test's row for a throttle with no methodConfig now expects it kept, as grpc-go's parse returns before its check
- Shipped in: not yet released

A config with retryThrottling and no methodConfig dropped the throttle: parse_service_config returned as soon as the method list was empty, before keeping the throttle or checking it. grpc-go keeps the parsed throttle and skips its range check in that case, so std now assigns it before the same early return. The property's canon also renders a float's bits unsigned (grpc-go's math.Float64bits) and its generator keeps the text whole instead of faulting when a drawn cut would split a UTF-8 sequence.

## 2026-12-05: test: the raw HTTP/2 client reads what grpc-go's does (task #1519)

- Kind: test
- Commit: this push
- Found by: decision 0764 stage F's peer order (std/websocket, std/grpchealth and std/grpcreflect are done): std/grpc's client had no Go-reference property
- Go reference: grpc-go v1.85.0's client (internal/goref/grpc's new `call` kind serves the case's response on a loopback listener of its own and runs its client, decision 0764's addendum)
- Test: std/grpc_test.xo "std/grpc's client reads a raw HTTP/2 response as grpc-go's does": 5,000 cases on each of seeds 1 to 4 pass on host 2 (linux/arm64, XO_TEST_CACHE=off); its corpus case fails 10 of 20 replays at the base (std/http's fix entry, this push)
- Timing: none
- Shipped in: not yet released

The property draws a response (headers, a body of gRPC message frames
cut into DATA frames, trailers) and serves it on a loopback listener
(testing.peer_listen and peer_serve, #1519), then compares the messages
and final status with grpc-go's client's. Two edges stay outside the
generator, by design: a grpc-status number Code does not name is Unknown
here where grpc-go keeps it, and a grpc-message that is not UTF-8 is
U+FFFD here where grpc-go keeps the bytes (final_status's doc says both).
A :status other than 200 is not an edge in grpc-go v1.85.0 (the pinned
reference): its operateHeaders takes a valid gRPC content-type as gRPC
mode and never reads the HTTP status, as head_status does (v1.83.x read
it; task #1587); the previous commit's message and entry that said
grpc-go ends the call there were wrong, read from the error text and not
from that control flow (task #1587, closed as not a bug).

## 2026-12-04: fix: service_config_json decodes as grpc-go's parser does

- Kind: fix
- Commit: this commit
- Found by: task #1366's property test against grpc-go (internal/goref/grpc), findings F1 to F10
- Go reference: grpc-go v1.85.0 parseServiceConfig with Go 1.26's encoding/json (keys matched by case fold, wrong JSON types an error, null leaving a value or clearing a pointer, a key written twice decoded into the first's value), internal/serviceconfig Duration.UnmarshalJSON, codes.Code.UnmarshalJSON, gracefulswitch.ParseConfig and pick_first's ParseConfig
- Test: std/grpc module test "service_config_json accepts what grpc-go's parser accepts, with the same methods, limits and policies (task #1366)" with its SC_X3, SC_X4, SC_X7, SC_X8 and SC_X9 inputs on and new inputs (2^63, null, upper case policy names, lower case code names), failing before (2000 cases pass after); the rows of "service config JSON parses as grpc-go's" and "a service config's balancer policy" changed to grpc-go's answers
- Shipped in: not yet released

`service_config_json` now accepts and rejects what grpc-go accepts and
rejects, with the same methods, limits and policies:

- keys match in any case (`"METHODCONFIG"`, `"maxattempts"`, and the
  folds U+017F and U+212A), unknown keys are skipped;
- a wrong JSON type is an error (a string where a number goes, `1.5` or
  `1e3` or 2^63 for an integer, a non-object method config); before, a
  string number was read and a wrong type ignored;
- null leaves a value as it is or clears an optional one; a timeout of
  null is no timeout, a backoff of null is an error;
- durations take grpc-go's forms: negative, `.5s`, `1.s`, `+1s`, `01s`,
  saturating past Duration's range; whole seconds above 315576000000 are
  out of range;
- a retryable code is a number below 17 or its exact upper case name
  (`"unavailable"` is an error);
- a method config without `name` is skipped, not checked;
- `retryThrottling` is read and checked only beside a `methodConfig`;
- policy names are case-sensitive (`"ROUND_ROBIN"` is unknown, so
  pick_first), a `pick_first` entry's config must decode
  (`shuffleAddressList` a bool), and a `loadBalancingConfig` of null
  leaves `loadBalancingPolicy` in force.

Known difference: a code written with JSON escapes (`"\u004fK"`) is
read by its decoded text (grpc-go compares the raw bytes), and a number
past Float's range anywhere in the text is an error (grpc-go skips one
under an unknown key).

## 2026-12-04: fix: a call with a timeout of 0 or less fails DeadlineExceeded at once

- Kind: fix
- Commit: this commit
- Found by: task #1333's port of grpc-go's health checks (a Check with `timeout: Some(0s)` answered SERVING)
- Go reference: grpc-go v1.85.0, a call on an expired context (context.WithTimeout of 0 or -1s) fails DeadlineExceeded "context deadline exceeded" before it sends anything (checked with a grpc-go client and health server)
- Test: std/grpc module test "a call with a timeout of 0 or less is DeadlineExceeded at once, as grpc-go's expired context", failing before (Unavailable from the dial)
- Shipped in: not yet released (the bug is in v0.47.0 and later)

std/http reads a request timeout of 0 or less as no timeout, so a unary or
streaming call (`Client.unary`, `Client.call`, a client default or method
config timeout) given `Some(0s)` or a negative duration ran with no deadline
at all. Such a call now returns DeadlineExceeded "context deadline exceeded"
without dialing.

## 2026-11-24: perf: a large message is read in linear time

- Kind: perf
- Commit: this commit
- Found by: decision 0769's scaling evidence (std/evidence/grpc/scaling, task #874): a 40 MB unary message took 1.43 s, 72 times a 4 MB one's
- Go reference: grpc-go rpc_util.go parser.recvMsg (reads the header, then the whole message in one io.ReadFull)
- Test: std/grpc module test "one large message is read in linear time (scaling guard: unary_big)", failing before
- Shipped in: not yet released

The message reader joined its unread bytes with each body piece, copying
a large message once a piece (n^2). Once a frame's header is in, it now
reads to the frame's end and joins once.

## 2026-11-24: fix: an unknown grpc-encoding is Unimplemented (b75)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b75 (task #871)
- Go reference: grpc-go v1.79.2 server.go processUnaryRPC and processStreamingRPC ("grpc: Decompressor is not installed for grpc-encoding %q")
- Test: std/grpc module test "an unknown grpc-encoding is Unimplemented, as grpc-go (b75)", failing before
- Shipped in: not yet released

A request with a grpc-encoding other than gzip or identity (`zstd`,
`Gzip`) was read as uncompressed and answered Internal "compressed
message received without a grpc-encoding". The server now answers
Unimplemented before the handler runs, as grpc-go does, so a grpc-go
client knows to retry uncompressed.

## 2026-11-24: fix: decode_timeout clamps a timeout past Int.max, as grpc-go

- Kind: fix
- Commit: this push
- Found by: task #867, the owner's v0.55.1 evaluation (decision #380)
- Go reference: google.golang.org/grpc v1.79.2 (internal/transport/http_util.go decodeTimeout)
- Test: std/grpc_test.xo ("timeouts"): 99999999H and 2562048H give Int.max, 2562047H its product; it faulted before the fix
- Shipped in: not yet released

`decode_timeout("99999999H")` overflowed (repro b70). A value whose nanoseconds pass Int.max is Int.max, grpc-go's clamp.

## 2026-11-24: fix: a trailers-only response carries the handler's trailer metadata in its one HEADERS frame

- Kind: fix
- Commit: this push
- Found by: the owner's v0.55.1 evaluation, b67 (task #868): a handler that set a trailer and ended before sending a message sent the status in the head and the trailer in a second HEADERS frame, which grpc-go's client read as trailers without grpc-status (Unknown, "")
- Go reference: grpc-go http2_server.go WriteStatus (Trailers-Only)
- Change: Send.set_trailer records the metadata; at the end it goes in the head of a trailers-only response, else in the trailers
- Test: std/grpc_test.xo "a trailers-only response carries the handler's trailers in its head, as grpc-go's"
- Affected: handlers that set trailers and end before a message
- Shipped in: not yet released

## 2026-11-18: feature: Call.done closes when the call's client is gone

- Kind: feature
- Commit: this push
- Found by: decision 0718
- Go reference: grpc-go ServerStream.Context().Done()
- Test: std/grpchealth_test.xo "check, list and watch over HTTP/2" (a canceled Watch leaves)
- Shipped in: not yet released

## 2026-11-17: feature: Client.with_idle_keepalive (grpc-go's PermitWithoutStream true)

- Kind: feature
- Commit: this commit
- Found by: task #236 (keepalive.ClientParameters was partial: pings only while a call was open)
- Go reference: google.golang.org/grpc v1.79.2 internal/transport/http2_client.go keepalive (PermitWithoutStream), http2_server.go handlePing (too_many_pings after maxPingStrikes)
- Test: std/grpc_test.xo "with_idle_keepalive pings with no call open; a server without permit_without_stream ends it too_many_pings and the next call dials again, as grpc-go's"
- Timing: none (std/http's Client.with_idle_pings task)
- Shipped in: not yet released




## 2026-11-17: feature: Client.with_health_watch, grpc-go's client health checking

- Kind: feature
- Commit: this commit
- Found by: task #236 (map.txt grpc.ServiceConfig read healthCheckConfig past; decision 0711)
- Go reference: google.golang.org/grpc v1.79.2 health/client.go clientHealthCheck, clientconn.go startHealthCheck, service_config.go healthCheckConfig
- Test: std/grpc_test.xo "with_health_watch sends calls only to addresses whose health is SERVING, as grpc-go's"; golden grpc_health_watch (std/grpchealth servers)
- Timing: none (no health watch: one list check per call)
- Shipped in: not yet released
## 2026-11-17: feature: Client.with_message_interceptor, on each message of a streaming call

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc-go's StreamClientInterceptor wraps the ClientStream's SendMsg and RecvMsg; decision 0709)
- Go reference: google.golang.org/grpc v1.79.2 interceptor.go StreamClientInterceptor, Streamer
- Test: std/grpc_test.xo "with_message_interceptor wraps a streaming call's messages, as a grpc-go stream interceptor's ClientStream"
- Timing: none (no interceptor: one empty loop per message)
- Shipped in: not yet released
## 2026-11-17: feature: ClientCall.peer, the server address a call went to

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc-go's grpc.Peer call option; with balancing, decision 0707, a call's server is the balancer's pick)
- Go reference: google.golang.org/grpc v1.79.2 rpc_util.go Peer, PeerCallOption
- Test: std/grpc_test.xo "ClientCall.peer is the address the call went to, as grpc-go's grpc.Peer call option"
- Timing: none
- Shipped in: not yet released

## 2026-11-17: feature: ServerKeepalive max_connection_age and max_connection_age_grace; a stream cut by a closed connection is Unavailable

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc-go's MaxConnectionAge and MaxConnectionAgeGrace were missing from ServerKeepalive)
- Go reference: google.golang.org/grpc v1.79.2 keepalive.ServerParameters; a stream on a connection closed after GOAWAY is ErrConnClosing, Unavailable
- Test: std/grpc_test.xo "keepalive_server ends a connection at max_connection_age after its grace, as grpc-go's" (the cut stream read Internal before)
- Timing: none
- Shipped in: not yet released
## 2026-11-17: feature: balancing over several addresses (with_addrs, with_dns, with_resolver, Balancer)

- Kind: feature
- Commit: this commit
- Found by: task #236 (map.txt grpc.behavior.name_resolution, grpc.WithResolvers, grpc.PickFirstBalancerName; decision 0707)
- Go reference: google.golang.org/grpc v1.79.2 balancer/pickfirst, balancer/roundrobin, resolver/manual, internal/resolver/dns (minResolutionInterval 30 s), serviceconfig loadBalancingConfig
- Test: std/grpc_test.xo "with_addrs spreads calls as grpc-go's pick_first and round_robin", "a service config's balancer policy, as grpc-go's parser"
- Timing: none (a client without addresses takes the path it took before)
- Shipped in: not yet released
## 2026-11-17: feature: unix: targets

- Kind: feature
- Commit: this commit
- Found by: task #236 (map.txt grpc.behavior.unix_targets)
- Go reference: google.golang.org/grpc v1.79.2 internal/resolver/unix (unix:///path, unix:path, the authority localhost)
- Test: std/grpc_test.xo "unix: targets call a server on a Unix socket", arm64 and LLVM
- Timing: none
- Shipped in: not yet released

## 2026-11-17: feature: server keepalive enforcement (ServerKeepalive min_time, permit_without_stream)

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc-go's KeepaliveEnforcementPolicy)
- Go reference: google.golang.org/grpc v1.79.2 keepalive.EnforcementPolicy, internal/transport/http2_server.go handlePing
- Test: std/grpc_test.xo "keepalive_server closes a connection that pings too often, as grpc-go's enforcement policy"
- Timing: none
- Shipped in: not yet released

## 2026-11-17: feature: a handler chooses its response compressor

- Kind: feature
- Commit: this commit
- Found by: task #236 (std Proven; scripts/stdaudit/map.txt SetSendCompressor, ClientSupportedCompressors)
- Go reference: google.golang.org/grpc v1.79.2 server.go SetSendCompressor, ClientSupportedCompressors, validateSendCompressor (the texts)
- Test: std/grpc_test.xo "a handler chooses the response's compressor" (gzip for a plain request and identity for a gzip one, on the wire and through the client; an unknown compressor; a call after the head), arm64 and LLVM; golden grpc_hooks
- Timing: none
- Shipped in: not yet released

## 2026-11-17: fix: a handler that sends nothing ends the call trailers-only, as grpc-go

- Kind: fix
- Commit: this commit
- Found by: task #236, the retry test (an Xo server's Unavailable was never retried: its head came before the status, so the call read as committed)
- Go reference: google.golang.org/grpc v1.79.2 internal/transport/http2_server.go WriteStatus (headers not sent: the status goes in a trailers-only response)
- Test: std/grpc_test.xo "retries follow the service config" (the retried calls failed after one attempt before), arm64 and LLVM; TestGrpcInterop, TestGrpcHealthInterop, TestGrpcReflectInterop
- Timing: none
- Shipped in: not yet released

## 2026-11-17: feature: service config and retries (decision 0705)

- Kind: feature
- Commit: this commit
- Found by: task #236 (std Proven; scripts/stdaudit/map.txt grpc service config and retry rows)
- Go reference: google.golang.org/grpc v1.79.2 service_config.go (parsing and validation), stream.go withRetry and shouldRetry (codes, commit, pushback, backoff), clientconn.go GetMethodConfig and retryThrottler; retry_test.go and service_config_test.go
- Test: std/grpc_test.xo "service config JSON parses as grpc-go's", "method_config takes the method's entry", "retries follow the service config" (retried until success, capped, disabled, a code not listed, committed, every attempt failing, a negative pushback, the method's timeout and response limit, throttling), arm64 and LLVM
- Behavior difference: streaming calls are not retried (grpc-go retries a stream before its first response); hedging and load balancing config are read past
- Timing: none (a call without a config takes the path it took)
- Shipped in: not yet released

## 2026-11-17: feature: target names, Client.target and canonical_target

- Kind: feature
- Commit: this commit
- Found by: task #236 (std Proven; scripts/stdaudit/map.txt ClientConn.Target, CanonicalTarget, behavior.name_resolution)
- Go reference: google.golang.org/grpc v1.79.2 clientconn.go parseTargetAndFindResolver (the default scheme dns), Target and CanonicalTarget; internal/resolver/passthrough
- Test: std/grpc_test.xo "target names: dns, passthrough and a bare host:port" (parsing, and calls through each to a server), arm64 and LLVM; golden grpc_hooks
- Behavior difference: a dns:// authority (the DNS server) is not used, std/http's resolver is; target names are called over plain HTTP/2
- Timing: none (once per client)
- Shipped in: not yet released

## 2026-11-17: fix: a connection lost under a call is Unavailable, as grpc-go

- Kind: fix
- Commit: this commit
- Found by: task #236, the keepalive test (a keepalive close ended the call Internal)
- Go reference: google.golang.org/grpc v1.79.2 internal/transport (a closing transport fails its streams with codes.Unavailable)
- Test: std/grpc_test.xo "client keepalive closes a connection whose server stopped answering" (Internal before, Unavailable now), arm64 and LLVM
- Shipped in: not yet released

## 2026-11-17: feature: keepalive

- Kind: feature
- Commit: this commit
- Found by: task #236 (std Proven; scripts/stdaudit/map.txt grpc keepalive rows)
- Go reference: google.golang.org/grpc v1.79.2 keepalive/keepalive.go, dialoptions.go WithKeepaliveParams (the 10 s minimum), server.go KeepaliveParams (the 1 s minimum); keepalive_test.go TestKeepaliveClientClosesUnresponsiveServer
- Test: std/grpc_test.xo "client keepalive closes a connection whose server stopped answering", "keepalive_server sets the HTTP/2 pings and the idle timeout", arm64 and LLVM; golden grpc_hooks
- Behavior difference: std/http's client pings an idle connection too (PermitWithoutStream true); no enforcement policy and no MaxConnectionAge
- Timing: none (settings only)
## 2026-11-17: behavior: a server's response head has no Date, as grpc-go's

- Kind: behavior
- Commit: this commit
- Found by: task #236 (map.txt grpc.behavior.response_head)
- Go reference: google.golang.org/grpc v1.79.2 internal/transport/http2_server.go writeHeaderLocked (no date field)
- Test: std/grpc_test.xo "send and receive limits and response metadata" (header metadata had a date), arm64 and LLVM
- Timing: none
- Shipped in: not yet released

## 2026-11-17: feature: default call options, on_finish and the peer

- Kind: feature
- Commit: this commit
- Found by: task #236 (std Proven; scripts/stdaudit/map.txt grpc gap rows WithDefaultCallOptions, OnFinish, OnFinishCallOption, Peer, StatsHandler)
- Go reference: google.golang.org/grpc v1.79.2 dialoptions.go WithDefaultCallOptions, rpc_util.go OnFinish, peer/peer.go
- Test: std/grpc_test.xo "default call options, on_finish and the peer" (a call's own metadata winning over the defaults, the default timeout sent, on_finish for OK, an error and a stream, the peer's IP), arm64 and LLVM
- Behavior difference: Call.peer is the client's IP without the port (grpc-go's Peer.Addr has both); StatsHandler is mapped partial to the interceptors and on_finish
- Timing: none (a call copies the default metadata only when the client has some)
- Shipped in: not yet released

## 2026-11-17: feature: interceptors (decision 0703)

- Kind: feature
- Commit: this commit
- Found by: task #236 (std Proven; scripts/stdaudit/map.txt grpc interceptor rows and behavior.interceptors)
- Go reference: google.golang.org/grpc v1.79.2 server.go chainUnaryServerInterceptors and chainStreamServerInterceptors, dialoptions.go WithChainUnaryInterceptor, clientconn.go chainUnaryClientInterceptors; interceptor_test.go (chain order)
- Test: std/grpc_test.xo "server interceptors chain in order around every method" (order with unary inside stream, one registered after the methods, metadata and request changed, a refusal, a stream method's kind) and "client interceptors chain around a call" (order, metadata added, an answer without a call, a stream interceptor adding metadata and refusing), arm64 and LLVM; golden grpc_calls unchanged on the Go backend
- Behavior difference: unary interceptors run inside the stream ones (grpc-go runs one kind per method); a client stream interceptor changes the options only
- Timing: none (a call without interceptors takes the path it took)
- Shipped in: not yet released

## 2026-11-17: feature: services, unknown and a stop that waits for handlers

- Kind: feature
- Commit: this commit
- Found by: task #236 (std Proven; scripts/stdaudit/map.txt grpc gap rows GetServiceInfo, ServiceInfo, MethodInfo, UnknownServiceHandler, WaitForHandlers)
- Go reference: google.golang.org/grpc v1.79.2 server.go GetServiceInfo, ServiceInfo, MethodInfo, UnknownServiceHandler (handleStream's unknown path) and WaitForHandlers
- Test: std/grpc_test.xo "services lists the registered methods by service", "unknown serves the methods no service registered" (unknown service, unknown method, a stream, a non gRPC 404, Unimplemented without it), "a stop waits for the running handlers", arm64 and LLVM
- Timing: none (registration only; a call's path is unchanged)
- Shipped in: not yet released

## 2026-11-17: feature: the :authority of a client and of a call, and its validation

- Kind: feature
- Commit: this push
- Found by: task #236 (grpc-go's WithAuthority, CallAuthority, AuthorityValidator; stdaudit gaps)
- Go reference: grpc-go v1.79.2 dialoptions.go WithAuthority, rpc_util.go CallAuthority, credentials/tls.go ValidateAuthority, internal/transport/http2_client.go NewStream
- Test: TestGrpcInterop tls cases (xo and grpc-go, each way and with themselves: the :authority the server sees, a call authority the certificate does not cover failing Unavailable with grpc-go's text); golden grpc_creds (over cleartext, unary and streaming, the audience)
- Timing: none (a call authority over https has its own connections, checked once per connection)

`Client.with_authority(a)` sets every call's `:authority` and, over https, the server name the handshake checks.
`Client.with_call_authority(a)` sets the calls' `:authority`, checked against the server's certificates before any
request byte goes out. `AuthInfo.validate_authority` is grpc-go's AuthorityValidator; a handler's `Call.authority` is
the request's `:authority`.

## 2026-11-17: feature: per-RPC credentials, security levels and the peer's AuthInfo

- Kind: feature
- Commit: this push
- Found by: std coverage map (credentials rows, grpc.behavior.mtls)
- Go reference: grpc-go v1.79.2 credentials (SecurityLevel, CheckSecurityLevel, AuthInfo, TLSInfo, RequestInfo, PerRPCCredentials), grpc.WithPerRPCCredentials, grpc.PerRPCCredentials, http2_client.go getTrAuthData and getCallAuthData
- Test: TestGrpcInterop's tls cases (mutual TLS with credentials that require it, Xo and grpc-go crossed both ways); golden grpc_creds; module tests "security levels" and "per-RPC credentials"
- Timing: none

`Client.with_per_rpc_creds` and `with_call_creds` add a `PerRpcCreds` function's metadata to each call, with
grpc-go's audience, its Unauthenticated error for credentials that need TLS over cleartext, and its Internal
mapping of control plane codes (gRFC A54). A handler's `Call.auth_info` is "tls" (with the TLS state and client
certificates) or "insecure"; `check_security_level` gives grpc-go's texts.

## 2026-11-17: feature: response header metadata from a stream handler (SetHeader, SendHeader)

- Kind: feature
- Commit: this push
- Found by: task #89 (decision 0699)
- Go reference: grpc-go v1.79.2 grpc.SetHeader, grpc.SendHeader (ErrIllegalHeaderWrite after the head)
- Test: TestGrpcInterop's md line: a handler sets x-h, sends x-s, then both calls fail with grpc-go's Internal text, Xo and grpc-go crossed as client and server
- Timing: none

`Send.set_header(name, value)` adds header metadata until the first message, `send_header` or the status;
`Send.send_header(md)` sends the head now. After that both are `Internal` "transport: SendHeader called multiple
times". Calls are served with `http.Response.with_late_head`.

## 2026-11-17: fix: a compressed message above the receive limit is ResourceExhausted, as grpc-go

- Kind: fix
- Commit: this commit
- Found by: task #89, reading grpc-go's rpc_util.go decompress beside std/grpc's pull while adding the client limits
- Go reference: google.golang.org/grpc v1.79.2 rpc_util.go decompress ("grpc: received message after decompression
  larger than max N")
- Test: TestGrpcInterop line gziplimit (a gzip response of 2,000 bytes against a 100 byte limit: Xo said Internal
  "grpc: failed to decompress the received message" before)
- Shipped in: not yet released

gunzip stopped at the limit with an error, which pull reported as a failed decompression; it is now
ResourceExhausted with grpc-go's text.

## 2026-11-17: feature: response metadata and message size limits on the client and server

- Kind: feature (behavior change)
- Commit: this commit
- Found by: task #89 (std features line; scripts/stdaudit/map.txt grpc gaps), decision 0546 item 4
- Go reference: google.golang.org/grpc v1.79.2 (grpc.Header, grpc.Trailer, MaxCallRecvMsgSize, MaxCallSendMsgSize,
  MaxSendMsgSize; rpc_util.go, stream.go, server.go texts; internal/transport isReservedHeader)
- Test: std/grpc_test.xo "send and receive limits and response metadata, as grpc-go"; TestGrpcInterop lines md,
  recvlimit, sendlimit and big, the same both ways against grpc-go
- Shipped in: not yet released

`ClientCall.header()` and `trailer()` give the response's metadata as grpc-go's client does. `Client.with_max_recv`
and `with_max_send` and `Server.with_max_send` set the limits, with grpc-go's ResourceExhausted texts. Changes: a
unary call's response is held to the 4 MiB receive limit (it was unbounded) and is read by the stream reader, so a
cut or bad frame reports the stream's error text; a server's head is `content-type` alone, plus `grpc-encoding: gzip`
when compressing (it also sent `grpc-accept-encoding` and `grpc-encoding: identity`).

## 2026-11-17: fix: a status's details reach the client (grpc-status-details-bin)

- Kind: fix
- Commit: this commit
- Found by: task #184 (otlp's gRPC exporter could not read a RetryInfo)
- Go reference: google.golang.org/grpc v1.79.2 internal/transport (grpc-status-details-bin in the trailers, base64 without padding)
- Test: std/grpc_test.xo "a status's details reach the client as grpc-status-details-bin" (details came back empty before)
- Shipped in: not yet released

A handler's `Status.details` were dropped: the server never wrote the `grpc-status-details-bin` trailer and the client always read `details` as empty. The server now writes it when details are set (trailers only responses too) and the client decodes it from the trailers or headers.

## 2026-11-16: fix: the client reads a response as grpc-go does (task #115)

- Kind: fix (behavior change)
- Commit: this commit
- Found by: TestGrpcFuzz (internal/stdtest/grpcfuzz_test.go), a differential of `Client.call` against grpc-go v1.79.2: both clients call a raw HTTP/2 server (grpcref's `cannedserve`) that answers seeded heads, frames cut at seeded points, trailers, trailers only responses
- Go reference: grpc-go internal/transport/http2_client.go operateHeaders, rpc_util.go recvMsg and checkRecvPayload, grpcutil.ContentSubtype
- Test: std/grpc_test.xo "the client answers a response's head as grpc-go does" and "a frame's length is checked before its flag" (both fail before the fix); TestGrpcFuzz seeds 2 to 7 (5000 calls each on amd64 and llvm, all equal)

- A response whose content-type is not `application/grpc`, alone or followed by `+` or `;` (compared as written:
  `Application/GRPC` is not gRPC), ends the call at its head, before any message, with the code grpc-go gives its HTTP
  status (Unknown for one with none, 200 among them) and grpc-go's text, `unexpected HTTP status code received from
  server: 200 (OK); transport: received unexpected content-type "text/html"`. It read the grpc-status of such a
  response, or read its body as frames.
- A gRPC response's HTTP status is not looked at: a 429 with grpc-status 0 is OK (it was Unavailable).
- No grpc-status is Unknown with the grpc-message (it was Internal, "server closed the stream without sending
  trailers").
- A grpc-status that strconv.ParseInt refuses is Unknown, `transport: malformed grpc-status: strconv.ParseInt: parsing
  " 0": invalid syntax`; one in the head ends the call before its content-type is looked at; one in the trailers of a
  stream cut short replaces "unexpected EOF".
- A frame's length is checked first (ResourceExhausted), then its whole payload (Truncated), then its flag.

Departures, modeled by the fuzz: a grpc-status past the 17 codes is Unknown (grpc-go keeps the number; `Code` has no
case for it); a stream that ends inside a message's 5 byte header is Internal "unexpected EOF" (grpc-go's
Stream.ReadMessageHeader drops the bytes read before the end and takes the trailers' status).
## 2026-11-15: feature: `FrameErr` is an open enum (decision 0649)

- Kind: feature
- Commit: this commit
- Found by: decision 0649 (a new variant of a std error enum broke two SDKs, 0644's `ClientErr.Tls`)
- Go reference: none (Go's errors are values compared with errors.Is; Rust's `#[non_exhaustive]`)
- Test: compiler/check's open enum test; the open_enum golden; xo check over the programs that use the module

`FrameErr` is declared `open`: a `match` on it outside std needs a `_` (or
binding) arm, warning XO0306 in 0.52 and an error after, so that std can
add a variant in a minor release without breaking a build. Matches that
already have `_` are unchanged.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: std/grpc_test.xo (`xo test --std-module=grpc` on native and llvm); internal/stdtest corpus grpc on go, arm64 and llvm

std/grpc.xo now holds the bodies of std/native/grpc.xo (removed), and the Go
backend compiles them from it as its own package; std/rt/grpc.go (the Go backend's display methods) is removed, the
module's own `display` methods serve it. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-11-06: feature: gzip compression (Client.with_gzip; compressed messages are read)

- Kind: feature
- Commit: this commit
- Found by: decision 0535's list of what the first version leaves out
- Go reference: PROTOCOL-HTTP2.md (Compressed-Flag, Message-Encoding), grpc-go encoding/gzip
- Test: TestGrpcInterop "gzip" line both ways (an Xo client with_gzip against grpc-go, a grpc-go client UseCompressor(gzip) against an Xo server)
- Shipped in: not yet released

Every call advertises `grpc-accept-encoding: gzip,identity`. A message with the compressed flag is inflated when the peer's `grpc-encoding` is gzip
(its size after inflating is held to the receive limit: ResourceExhausted), else the call fails Internal. `client.with_gzip()` sends its messages
compressed; a server answers with the encoding of the request, as grpc-go does.

## 2026-11-06: feature: grpc.bin_encode and grpc.bin_decode for `-bin` metadata

- Kind: feature
- Commit: this commit
- Found by: decision 0535's list of what the first version leaves out
- Go reference: PROTOCOL-HTTP2.md (Custom-Metadata: a name ending in `-bin` carries base64, written unpadded, read padded or not); grpc-go internal/metadata
- Test: std/native/grpc_test.xo "binary metadata is unpadded base64 and reads padded or not" (RFC 4648 vectors, 40 length round trips)
- Shipped in: not yet released

A metadata value of a name ending in `-bin` is bytes: `bin_encode(data)` makes the header text, `bin_decode(text)` reads one from a peer.

## 2026-11-06: feature: std/grpc, gRPC over std/http's HTTP/2 (decision 0535)

- Kind: feature
- Commit: this commit
- Found by: owner decision 2026-11-06 (gRPC after protobuf, before OTLP export)
- Go reference: google.golang.org/grpc v1.79.2 (the interop oracle, internal/stdtest/grpcref), PROTOCOL-HTTP2.md
- Test: std/native/grpc_test.xo (frame, timeout and message codecs, random byte reads), testdata/corpus/grpc (grpc-timeout headers and status messages as grpc-go sends and decodes them), golden grpc_calls (unary, status, unknown method, a server deadline, server, client and bidirectional streams), TestGrpcInterop (an Xo client against a grpc-go server and a grpc-go client against an Xo server, the same six calls)

New module: the 17 status codes, `Status`, the message frame, `grpc-timeout` and `grpc-message` coding, a `Server` that
registers unary and streaming handlers and mounts on `http.server`, and a `Client` with `unary` and `call` for the
three streaming shapes. Deadlines cancel a server handler. Unfinished against decision 0535: compression, binary metadata,
extra response metadata, `xo proto gen` stubs, fuzzing of the trailer parser beyond the random byte tests, a timing row.

## 2026-11-17: feature: stats handlers on Client and Server

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc-go's stats.Handler, WithStatsHandler and StatsHandler; decision 0710)
- Go reference: google.golang.org/grpc v1.79.2 stats/stats.go, stats/handlers.go, internal/transport/http2_server.go WriteStatus, stream.go
- Test: std/grpc_test.xo "with_stats_handler sees each call's events in grpc-go's order, with message sizes" and "Server.with_stats_handler sees each call's events in grpc-go's order"; golden grpc_stats
- Timing: none (no handler: one empty-list check per event)
- Shipped in: not yet released
