# 0802: std/grpc API additions for grpc-go test parity

Status: Accepted (owner, 2026-12-08, xw decision #786; all 8 items). Items 1 to 3 and 8 implemented (task #1720); items 4, 5 and 7 implemented after the 0.60.0 seed (task #1721; item 4's connect takes a Clock, `connect(clock, timeout)`, as every std call that waits); item 6 replaced by ADR 0803 (task #1724)

## Context

Task #1715 ported grpc-go v1.79.2's tests to std/grpc (std/grpc_test.xo's
"grpc-go v1.79.2 Go test parity" section): 13 ported, 17 of 83 named in all,
and 66 that std/grpc cannot answer, each listed with what it lacks in
std/evidence/grpc/gotests/skipped.txt. The skips come from API that std/grpc
does not have, not from tests of grpc-go internals (gotestparity leaves
those out).

Two shapes of std/grpc decide what can be added:

- Errors are typed. A handler, a call and an interceptor return `Status`;
  there is no generic `error` value to convert, and no error wrapping.
- There is no connection object. A `Client` is a configured
  `http.Client` plus a base target; connections belong to std/http's pool
  and are made per call. A `Server` is a router mounted in an
  `http.Server`, which ends with the scope that serves it (structured
  concurrency, core 7); neither has a stop call.

One more gap came from #1718 (measured 2026-12-08,
~/xo-lead/notes/xo-lang-1/t1715-maxhandlers.md): at a server's
MAX_CONCURRENT_STREAMS of 1, std/http's HTTP/2 client dials a second
connection and runs both calls at once. Go's net/http client does the same
(3 connections, 2 concurrent, Go 1.26.11), so std/http is not wrong; grpc-go's
own transport waits for a stream on its one connection.

## Decision (proposed)

Each item lists its API (grpc-go's shape in Xo's style) and the skipped
tests it would let #1715's port answer. The items are independent; the
owner may take any subset.

1. **Status values and conversion** (20 tests). grpc-go's status package
   over Xo's typed errors:
   - `pub fn status(code: Code, message: Str) -> Status` (status.New; the
     private status_new made public) and
     `pub fn status_err(code: Code, message: Str) -> () ! Status`
     (status.Error: Ok(()) for Code.Ok).
   - `pub interface GrpcStatus { fn grpc_status(self) -> Status }`
     (grpc-go's GRPCStatus interface), implemented by Status itself.
   - `pub fn from_error[E: Display](e: E) -> (Status, Bool)` (FromError:
     a GrpcStatus's own status and true; else Unknown with e's text and
     false), `pub fn code_of[E: Display](e: E) -> Code` (status.Code) and
     `pub fn convert[E: Display](e: E) -> Status` (Convert).
   - `pub fn from_deadline() -> Status` and `from_canceled() -> Status`
     (FromContextError's two cases; Xo has no context errors).
   - Unlocks: TestErrorOK, TestErrorProtoOK, TestFromError,
     TestFromErrorOK, TestFromErrorUnknownError,
     TestFromErrorImplementsInterface,
     TestFromErrorImplementsInterfaceReturnsOKStatus, TestCode, TestCodeOK,
     TestCodeImplementsInterface, TestCodeUnknownError,
     TestConvertKnownError, TestConvertUnknownError, TestErrorIs (equality
     of Status values), TestFromContextError. The five `...Wrapped` tests
     (TestFromErrorWrapped, TestCodeWrapped,
     TestFromErrorImplementsInterfaceWrapped,
     TestFromErrorImplementsInterfaceReturnsOKStatusWrapped,
     TestCodeImplementsInterfaceWrapped) test fmt.Errorf %w unwrapping,
     which Xo has no counterpart for: they stay skipped unless std adds an
     error-wrapping convention.
2. **Typed status details** (6 tests). google.rpc.Status's details:
   - `pub struct Any {type_url: Str, value: Bytes}` in std/protobuf
     (google.protobuf.Any) with `pack[M: protobuf.Message](m: M) -> Any`
     and `unpack`.
   - `pub fn (s: Status) with_details(ds: List[protobuf.Any]) -> Status ! Str`
     (an OK status refuses, as grpc-go) and
     `pub fn (s: Status) detail_list() -> List[protobuf.Any] ! Str`
     (decodes `details`, the raw grpc-status-details-bin, which stays).
   - Unlocks: TestStatusDetails, TestStatus_ErrorDetails,
     TestStatus_ErrorDetails_Fail, TestStatus_WithDetails_Fail,
     TestStatus_ErrorDetailsMessageV1, TestStatus_ErrorDetailsMessageV1AndV2.
3. **A metadata type** (7 tests). grpc-go's metadata.MD, multi valued, keys
   lower cased:
   - `pub struct Md` over `Map[Str, List[Str]]` with
     `pub fn pairs(kv: List[Str]) -> Md ! Str` (odd count: error),
     `copy`, `get(k) -> List[Str]`, `set(k, vs)`, `append(k, vs)`, and
     `Md.join`.
   - Calls and handlers keep `Map[Str, Str]` and gain an Md form
     (`unary_md`, `Call.md`), so no signature breaks. grpc-go's
     AppendToOutgoingContext maps to `Client.with_default_md` plus
     `append`.
   - Unlocks: TestPairsMD, TestCopy, TestGet, TestSet,
     TestAppendToOutgoingContext, TestAppendToOutgoingContext_Repeated,
     TestAppendToOutgoingContext_FromKVSlice.
4. **Connecting and backoff** (11 tests). A client that connects before its
   first call and backs off between failed connects:
   - `pub struct ConnectParams {backoff: Backoff, min_connect_timeout: Duration}`
     and `pub struct Backoff {base_delay, multiplier, jitter, max_delay}`
     with grpc-go's defaults; `Client.with_connect_params(p)`.
   - `Client.connect(timeout: Duration) -> () ! Status` (Dial with
     WithBlock: waits for the server's SETTINGS, fails when the preface
     does not come in min_connect_timeout) and
     `Client.reset_connect_backoff()`.
   - Needs from std/http: a client call that opens an HTTP/2 connection to
     an address and waits for SETTINGS without a request.
   - Unlocks: TestDialWithTimeout, TestDialWaitsForServerSettings,
     TestDialWaitsForServerSettingsAndFails, TestDialContextCancel,
     TestDialContextFailFast, TestWithConnectParams,
     TestConnectParamsWithMinConnectTimeout, TestResetConnectBackoff,
     TestCloseConnectionWhenServerPrefaceNotReceived,
     TestBackoffWhenNoServerPrefaceReceived,
     TestNewClientWithMultipleBackendsNotSendingServerPreface.
5. **Server stop and graceful stop** (6 tests). Needs std/http first:
   - `http.Server.serve` returns a handle, or `http.Server.with_stop(Chan[StopKind])`,
     so a program can end a server without ending its scope: `Stop`
     (close connections, fail running calls with Unavailable) and
     `GracefulStop` (GOAWAY, refuse new streams, wait for running
     handlers), as grpc-go's Server.Stop and GracefulStop.
   - std/grpc adds `Server.wait_for_handlers(Bool)` (grpc-go
     WaitForHandlers).
   - Unlocks: TestStopBeforeServe, TestGracefulStop,
     TestServer_GracefulStopWaits, TestServer_WaitForHandlers,
     TestStreamWorkers_RPCsAndStop, TestStreamWorkers_GracefulStopAndStop
     (stream workers themselves have no counterpart; the tests check stop
     and calls, which port).
6. **A strict HTTP/2 client** (1 test, #1718). `http.H2Config.strict_max_concurrent_streams: Bool`
   (golang.org/x/net/http2 Transport.StrictMaxConcurrentStreams): at the
   peer's limit a request waits for a free stream on the connection instead
   of dialing another. std/grpc's client sets it, as grpc-go's transport
   behaves. Unlocks: TestServer_MaxHandlers.
7. **The client's AuthInfo** (2 tests). `ClientCall.auth_info() -> AuthInfo`
   and a unary form, from the connection's TLS state, which std/http's
   client response would then carry. Unlocks:
   TestClientHandshakeReturnsAuthInfo, TestServerHandshakeReturnsAuthInfo.
8. **Header list size** (1 test). `Client.with_max_header_list_size(n)` and
   `Server.with_max_header_list_size(n)` (grpc-go
   WithMaxHeaderListSize, MaxHeaderListSize), passed to std/http's HTTP/2
   max header list setting. Unlocks:
   TestHeaderListSizeDialOptionServerOption.

Not proposed (12 tests stay skipped): they test grpc-go's plugin and option
machinery, which std/grpc replaces with `with_*` methods and functions:
global and per-target options (TestAddGlobalDialOptions,
TestGlobalPerTargetDialOption, TestAddGlobalServerOptions), option values
(TestJoinDialOption, TestJoinServerOption), the codec registry
(TestGetCodecForProtoIsNotNil), balancer and resolver builders
(TestBalancer_StateListenerBeforeConnect, TestDial_ResolverBuilder_Error),
a custom dialer (TestParsedTarget_WithCustomDialer), TLS credentials
objects with a server-name override
(TestClientConnAuthority_CredsAndDialOptionMismatch), a context-carried
stream (TestStreamContext) and trace's method family (TestMethodFamily).

If all of items 1 to 8 land, grpc's parity would be 17 + 49 = 66 of 83
named (the five Wrapped status tests stay skipped with the 12 above).

## Consequences

- Items 1 to 3 and 8 are std/grpc (and std/protobuf) only: no runtime work,
  each a std push with its ported tests.
- Items 4 to 7 need std/http (and its native HTTP/2 runtime, xo's closure):
  they wait for a seed window and gate as closure changes.
- Each item adds its rows to std/changes/grpc.md and removes its tests from
  skipped.txt as they port.

## Alternatives

- Leave std/grpc's API as it is and count the 66 as permanent skips: the
  status, metadata and details items are what grpc-go users reach for
  first, so they are the cheapest wins for porting programs.
- Make Status wrap any error (an `inner` field) to answer the Wrapped
  tests: it would put a dynamic error in every Status for five tests.
- Replace `Map[Str, Str]` metadata with Md everywhere: breaks every call
  site; item 3 adds the Md form beside it instead.

## As built (task #1720, 2026-12-08)

Items 1 to 3 and 8 landed with these changes to the proposal:

- Item 1: Xo has no run time type test, so `from_error[E: Display]` cannot
  tell an error with a status from one without. The bound is an interface
  instead: `pub interface GrpcStatus { fn display(self) -> Str; fn
  grpc_status(self) -> Status? }`, which Status implements. `from_error`,
  `code_of` and `convert` take `E?` (None is grpc-go's nil error) of a
  GrpcStatus type; an application error with no status returns None from
  grpc_status, which is grpc-go's errors.New case. TestErrorIs ports as
  Status equality.
- Item 2: Any is std/protowkt's existing `Any` (pack_any, unpack), not a
  new std/protobuf type. TestStatusDetails stays skipped (a handler's own
  details trailer beside its Status), and the two MessageV1 tests too (Go's
  two protobuf APIs, which Xo does not have).
- Item 3: `Md` is a value (set and append return the new Md); a client's
  outgoing Md (`with_outgoing_md`, `append_outgoing_md`, `outgoing_md`) is
  grpc-go's outgoing context. A call still sends single-valued metadata:
  a key's values go joined with "," until CallOpts carries an Md.
- Item 8: the server side is `max_header_list_server(h: http.Server, n)`,
  as keepalive_server configures the http.Server.

Parity after the batch: 43 of 83 grpc-go tests named (17 before), 40 in
skipped.txt.
