# std/http changes

## 2026-12-31: feat: public HTTP/1.1 connection hand-off via HijackConn and hijack(f) (task #2671)

- Kind: feat
- Commit: this push
- Found by: task #2671 (ADR 0842 Wave 2 migration of `github.com/xo-lang/x/websocket` and downstream `hxo`/`x/ui`)
- Go reference: net/http Hijacker.Hijack
- Change: exposed `http.HijackConn` (`read`, `write`, `close`, `buffered`, `set_deadline`/`set_read_deadline`/`set_write_deadline`, `local_addr`, `remote_addr`) and `http.hijack[fx: Effects](f: fn(HijackConn) -> () uses fx) -> Response uses fx` wrapping `std/native/http.handoff_response` (returning 501 on WebAssembly), and classified `HijackConn.set_*deadline` in `compiler/ssa/waits.xo` `NO_WAIT`.
- Test: std/http_test.xo "hijack hands off an HTTP/1.1 connection for bidirectional raw I/O (#2671)"

## 2026-12-18: security: request form and multipart Content-Type parsed with Go 1.26.12's strict ParseParams (task #2483)

- Kind: security
- Commit: this push
- Found by: task #2483 (Go 1.26.12 CVE-2026-97048; Go issue 83243, https://go.dev/issue/83243, names the CVE; go commit 96d7537b57)
- Go reference: net/http request.go parsePostForm and Request.multipartReader (mediatype.Parse then mediatype.ParseParams, go1.26.12)
- Change: request_form, request_multipart_form and BodyReader.multipart read Content-Type with mime.parse_media_type, whose RFC 2231 continuation join let a header with many unused continuations allocate and join them. They now use mime.parse_media_type_prefix then mime.parse_params (nil for parsePostForm, boundary for multipart): parameters are validated, continuations and `boundary*` are not boundaries, and a repeated boundary with a different value is not multipart. ReverseProxy's flush check already reads the prefix without parsing, so it is not affected.
- Test: std/native/http_test.xo "request Content-Type parameters use Go 1.26.12's strict ParseParams"

## 2026-12-17: fix: the idle cap per host holds when connections come back at once (task #2425)

- Kind: fix
- Commit: this commit
- Found by: a gate on host 2 (std/native/http_test.xo "at most two idle connections per host are kept, as Go's TestTransportMaxPerHostIdleConns": wave 1 accepted 3, want 4)
- Go reference: net/http Transport.tryPutIdleConn, which holds idleMu across the per-host count and the insert
- Change: std/native/llrt/hclient.xo pool_put counted a key's idle HTTP/1.1 connections under the pool lock, let it go, and took it again to insert (897aa45283, v0.53.0); two connections returned at once both saw one idle and both stayed. The count and the insert are now one critical section.
- Test: std/native/http_test.xo "sixteen connections returned at once keep at most two idle": on host 2, 8 of 30 runs failed before the fix and 0 of 90 after; the Mac did not show it (0 of 5)

## 2026-12-17: fix: the dumps skip a header name that is not a token; a FakeNet raw request refuses one (task #2422)

- Kind: fix
- Commit: this commit
- Found by: the header-writer sweep of the http review retake (task #2413)
- Go reference: net/http Header.WriteSubset (DumpRequest, DumpResponse), Transport.roundTrip's field check (DumpRequestOut, a client request)
- Change: std/native/http.xo dump_fields leaves out a name that fails http1.valid_field_name (now pub). send_raw, a test's FakeNet path to a bare Listener, wrote names and values as given; it now runs http1.fields_error, the check client_do runs (moved out of client_do into one function), and refuses with the same InvalidUrl text before writing.
- Test: std/native/http_test.xo "the dumps leave out a header name that is not a token, as Go's Header.WriteSubset" and "a FakeNet request to a bare Listener refuses a header name that is not a token", both failing before

## 2026-12-17: fix (security): a CONNECT or trailer field name that is not a token is left out, not written with its CR LF (task #2413)

- Kind: fix (security: header injection by a caller-supplied field name)
- Commit: this commit
- Found by: the std/http security review retake (std/evidence/http/review.md, task #2413)
- Go reference: net/http Header.writeSubset, which skips a key that fails httpguts.ValidHeaderFieldName; Transport's CONNECT request and a request's Trailer field are written with it
- Change: std/native/llrt/http1.xo connect_fields leaves out a field whose name fails valid_field_name (2a424ddb33, v0.64.0 and v0.64.1: a `with_proxy_connect_header` name holding CR LF wrote a line of its own into the CONNECT request); trailer_key returns None for such a name, so `Request.with_trailers`, `Response.with_trailer_names` and the trailer section leave it out (e0444461ab, since v0.36.0: a `with_trailers` name holding CR LF split the request's `Trailer` field). Checked, not affected: request header names and values (refused before the dial, Go's TestRequestBadUserAgent tests), response headers and trailers (a new test), ReverseProxy's 101 head (parsed fields). send_raw (a test's FakeNet path) and dump_fields (the dumps) are fixed by task #2422 below.
- Test: std/native/llrt/http1_test.xo "CONNECT fields leave out a name that is not a token" and "request trailer lines leave out a name that is not a token"; std/native/http_test.xo "a CR LF in a request trailer name writes no line of its own" (the three failed before) and "a CR LF in a response header or trailer name or value writes no line of its own" (passes before and after)

## 2026-12-17: feature: Client.with_max_conns_per_host, and DnsDone says whether its lookup was coalesced (task #2401)

- Kind: feature (Breaking for TraceEvent.DnsDone: a new field)
- Commit: this commit
- Found by: the std/http Proven audit (#2349's last two gap rows, scripts/stdaudit/map.txt: Transport.MaxConnsPerHost, DNSDoneInfo.Coalesced)
- Go reference: net/http Transport.MaxConnsPerHost (connsPerHost, connsPerHostWait), net.Resolver's lookupGroup (singleflight) behind httptrace.DNSDoneInfo.Coalesced
- Change: hclient.xo keeps a host record per pool key that counts every open connection (dialing, in use, idle: P_SLOT and R_SLOT move with the connection and are given back where it is freed); a request at its client's limit waits, within its deadline, until one closes or goes idle, then looks at the pool again. The idle pool is the program's, so every dial takes a place, and the count is of every client's connections. HTTP/2's conns_per_host is capped at the limit. netconn.xo's resolve_flight makes a dial's lookup of a name join the one in flight for the same name and port, and TraceEvent.DnsDone gains coalesced (true for every taker when one joined, as Go's singleflight Shared)
- Test: std/native/http_test.xo "with_max_conns_per_host caps a host's connections and queues the rest (Go's TestTransportMaxConnsPerHost)", "a request queued by with_max_conns_per_host times out cleanly and a failed dial gives back its place (Go's TestTransportMaxConnsPerHostDialCancellation)", "DnsDone of a lookup no other request shares is not coalesced (Go's TestTransportEventTrace)" (--real); std/native/llrt/netconn_test.xo "concurrent lookups of one name share the first's answer and are coalesced"
- Breaking: a positional pattern or constructor of TraceEvent.DnsDone (three fields) needs the fourth, coalesced, before at; a pattern by name or with `..` is unchanged

## 2026-12-15: fix: a server's stop or close no longer hangs on an idle parked connection while serve's scope is canceled (task #2292)

- Kind: fix
- Commit: this commit
- Found by: the owner, as a user: hxo (built with 0.62.1, darwin/arm64) hung on exit after stopping its embedded server's Stopper and canceling its scope with idle kept-alive connections open; a stack sample showed the stop waiting on the server's own lock
- Tool: the stack sample (`sample`), then a direct test, failing first, and a scratch delay in the drain to replay hxo's order
- Go reference: none (Xo's idle parking, decision 0449)
- Change: the stop (hserve.xo stop_at) and srv_close close connections under the server's lock; a parked connection's close handed its continuation to the server right there, and once the resumer had started to drain (the scope's cancel) that hand-off freed the resume function, which held the connection's last reference, and the connection's free unregistered it under the same lock, which is not reentrant: the stop waited on itself and every connection task that ended waited behind it. The close now takes the continuation off the descriptor (poll.pd_close_cont) and hands it off after the unlock
- Test: std/native/http_test.xo "a stop returns with an idle parked connection while the resumer drains (task #2292)" and "a close returns with a parked connection the stop left open while the resumer drains (task #2292)" (--real): both hung before (ended by the test timeout) and pass after; with a 100 ms scratch delay in the drain, a program that stops then cancels a server with two idle connections hung on its first of 5 rounds before and ran all 5 in 1 s after
- Present in: v0.56.0 to v0.62.1, since f3f7481ff3 (task #710, 2026-11-22; scripts/bisect.sh with the two tests: 06f977b16 good, f3f7481ff3 bad)
- Shipped in: not yet released

## 2026-12-15: fix: an idle HTTP/2 connection over TLS the server closed is closed, not reused (task #2270)

- Kind: fix
- Commit: this commit
- Found by: task #2269's review (lead msg #1866): its drain read plain connections only, and a TLS one kept the MSG_PEEK check
- Tool: a direct test, failing first
- Go reference: net/http h2_bundle.go: the background read loop reads (and decrypts) a connection's input and marks it unusable at its end, close_notify or EOF (http2errClientConnUnusable; Go 1.26.11)
- Change: an idle TLS connection is drained before a request takes it as a plain one is (hclient.idle_drain_tls): tlsio.read_ready decrypts the records already on the socket into the connection's buffer without waiting (recorded as tls.in, st 2 for a read that would block), and close_notify or the socket's end closes the connection. Before, the server's close_notify (and any frame it sent while the connection was idle) were bytes before the FIN, so the peek took the connection for open, and a request with a body source on it failed with `cannot retry err after Request.Body was written` (gRPC code 13)
- Test: std/grpc_test.xo "a gRPC call over TLS dials anew when the idle shared connection was closed, with or without frames first (task #2270)": with a PING sent while idle it failed 3 of 3 before at code 13, and passes after; the grpc, native/http, std/http and std/tls tests (--real) and cmd/xo's TestRecordReplayNative network tests pass
- Shipped in: not yet released

## 2026-12-15: fix: an idle pooled HTTP/2 connection the server closed is closed, not reused, before a request reads its body source (tasks #2262, #2269)

- Kind: fix
- Commit: this commit
- Found by: the grpc client property of task #2262 (ds-1's fuzz depth round) under CPU load: 8 parallel runs at --cases=15 failed 8 of 8; ds-1's direct test, then task #2269
- Tool: xo test --fuzz with --ref and --real (8 parallel), then a direct test
- Go reference: net/http h2_bundle.go: the background read loop marks a connection whose peer closed it unusable, and http2shouldRetryRequest sends a request again on a new connection when its connection was unusable before its body was read (http2errClientConnUnusable; Go 1.26.11)
- Change: the shared HTTP/2 pool (hclient.shared_take) and the non-shared HTTP/2 pool (hclient.start) check an idle connection before handing it out (idle_closed): a plain connection's waiting bytes are read into its buffer without waiting (idle_drain, at most 1 MiB), so a close behind frames the peer sent while it was idle (the trailers of a call that ended at its head) is seen, and the connection is closed; the frames of one still open stay for the next request (ADR 0803). A TLS connection is checked with a MSG_PEEK (its end with nothing before it). Before, a request with a body source (std/grpc's pipe) took the previous server's dead connection, the shared sender pulled the body source before its first write, and the request failed with `cannot retry err after Request.Body was written` (gRPC code 13) instead of dialing anew
- Test: std/grpc_test.xo "a gRPC call on a dead idle shared connection dials a new one (task #2262)" (a clean close) and "a gRPC call dials anew when the idle shared connection has frames and then its close (task #2269)" (a PING before the close; code 13 before, passes after); the load repro: 8 of 8 failed before, 24 of 24 passed after
- Shipped in: not yet released

## 2026-12-14: fix: an HTTP/2 SETTINGS frame with NO_RFC7540_PRIORITIES above 1 is a connection PROTOCOL_ERROR (task #2257)

- Kind: fix
- Commit: this commit
- Found by: task #2257 (the http fuzz harness now runs std/native/llrt/hpack_test.xo too; the frame property's seed 1072 case 3177 showed the reference missing ENABLE_CONNECT_PROTOCOL, and reviewing x/net/http2 v0.58.0's Setting.Valid and serverConn.processSetting for that fix found NO_RFC7540_PRIORITIES too)
- Go reference: golang.org/x/net/http2 v0.58.0: Setting.Valid rejects ENABLE_CONNECT_PROTOCOL other than 0 or 1 with ConnectionError(ErrCodeProtocol), and serverConn.processSetting rejects NO_RFC7540_PRIORITIES above 1 with ConnectionError(ErrCodeProtocol)
- Change: h2w.settings_check rejects a NO_RFC7540_PRIORITIES (0x9) value above 1 with E_PROTOCOL, as Go's server does; before it ignored the setting. The fuzz reference's settingsValueBad now calls Setting.Valid and checks NO_RFC7540_PRIORITIES, so the frame property covers both settings
- Test: std/native/llrt/hpack_test.xo "SETTINGS ENABLE_CONNECT_PROTOCOL and NO_RFC7540_PRIORITIES above 1 are PROTOCOL_ERROR (task #2257)" (fails before at the NO_RFC7540_PRIORITIES case); fuzz corpus testdata/fuzz/h2_frames_read_as_x_net_http2_s_framer_reads_them_task_1494_/2c164f4cb77e6743
- Shipped in: not yet released

## 2026-12-14: fix: a Content-Length header's folded trailing space and duplicate trimming match Go (task #2249)

- Kind: fix
- Commit: this commit
- Found by: task #2249 (55-minute property fuzz shards; request seed 20096
  case 4803 and response seed 30021 case 4555)
- Go reference: net/http readTransfer/fixLength (Go 1.26.11): a single
  Content-Length keeps its value as textproto.ReadMIMEHeader read it, the
  trailing space of an empty folded line included; two or more fields equal
  after textproto.TrimString collapse to the first, trimmed
- Change: a response's single Content-Length value is kept as received (it
  was trimmed); a request's duplicate Content-Length fields collapse to the
  first, trimmed (the first kept its trailing space)
- Test: std/native/llrt/http1_test.xo "a folded Content-Length follows
  Go's fixLength: one field as received, duplicates trimmed (task #2249)"
  (fails before at the request duplicate case)
- Shipped in: not yet released

## 2026-12-14: behavior: a body read's IoErr.Timeout reads as i/o timeout (task #2226)

- Kind: behavior
- Commit: this commit
- Found by: task #2226 (the prelude's IoErr gained Timeout; the darwin gate step's workspace check found this exhaustive match)
- Go reference: os.ErrDeadlineExceeded's text, "i/o timeout"
- Change: the text std/http gives a body read's IoErr has an arm for the new IoErr.Timeout, "i/o timeout", as Go's error reads
- Test: cmd/xo TestCheckWorkspaceSizeMemory (its check failed with XO0301 on this match before the arm)
- Shipped in: not yet released

## 2026-12-13: feature: an https request goes through an https proxy (task #2087)

- Kind: feature
- Commit: this push
- Found by: ds-2's #2087 (an https proxy's CONNECT tunnel over TLS); the
  client refused an https proxy for an https request ("proxyconnect: an
  https proxy for an https request is not supported")
- Go reference: net/http Transport.dialConn (since Go 1.10): TLS to the
  proxy with the transport's TLS config, named by the proxy URL's host,
  the CONNECT over it, then the server's TLS inside the tunnel
- Change: the tunnel's pool key carries the proxy's TLS server name, so an
  https and an http proxy at one address pool apart; the client runs TLS
  to the proxy (ALPN http/1.1), sends CONNECT through it and runs the
  server's handshake with tlsio.client_nested (#2104's TLS inside TLS); a
  nested connection frees the one it runs inside. A failed handshake with
  the proxy is `proxyconnect tcp: ` and the TLS error, as Go's
- Test: internal/llvm golden http_client_https_proxy (a std/tls proxy:
  https and plain http through it, the second https request on the pooled
  tunnel) and TestHTTPSProxyGoPeers (a Go TLS proxy and a net/http TLS
  origin, HTTP/2 through the tunnel; before: the refusal for both
  requests and no CONNECT at the proxy)
- Timing: none
- Shipped in: not yet released

## 2026-12-11: fix: on Windows file_server answers 404 for a path with a backslash (task #2041)

- Kind: fix
- Commit: this commit
- Found by: task #2041 (windows.yml run 48926269115 on windows-2025: Go's TestServeFile_DotDot rows `/..\\foo` and `/file/a\\..` answered 403 and 301)
- Go reference: net/http fs.go (Dir.Open refuses a name holding the OS separator)
- Test: std/native/http_test.xo "file_server on Go's TestServeFile_DotDot rows answers as Go's FileServer" (before: 403 and 301 on Windows)
- Timing: none
- Shipped in: not yet released

## 2026-12-10: fix: a shared HTTP/2 client connection no longer stalls its streams for the client's timeout (task #1935)

- Kind: fix
- Commit: this push
- Found by: std/evidence/grpc/stress on a loaded linux/arm64 host (bidi DeadlineExceeded after 60 s, about 1 run in 30); stall lines in the client's shared-stream loop showed the connection's I/O owner reading for 59.8 s with a kick and 463 bytes to send pending
- Go reference: x/net/http2's ClientConn has one reader goroutine and a write lock; a stream's body read never changes the reader's deadline
- Change: a streamed response body's next read set the shared connection's deadline word (its idle limit, the client's timeout by default) from the reading task, erasing a kick another stream had just made to have the owner send its frames; the stream's deadline now goes to its own record, put in the word when it owns the connection's I/O
- Test: std/native/llrt/hclient_test.xo "a shared connection's stream sets its own deadline, not its owner's word": fails at the base (the word became the stream's deadline) and passes
- Shipped in: not yet released

## 2026-12-10: fix: on Windows an HTTP/2 response stopped by a stop request keeps its trailers when the client is still sending (task #1945, GitHub xo-lang/xo#11)

- Kind: fix
- Commit: this push
- Found by: GitHub xo-lang/xo#11 (outside reporter): node's http2 client lost the trailers of a streamed response on Ctrl+C in 9 of 10 runs on windows/amd64
- Go reference: x/net/http2's server lingers after its GOAWAY until the client closes or goAwayTimeout (1 s) passes
- Change: after a graceful end (a stop request, a Stopper, max_age) an HTTP/2 connection on Windows reads and drops input until the client closes or a second passes, as after a connection error. Before, it closed at once; a client still sending (node sends frames after the GOAWAY) left unread input, Windows reset the socket, and the reset discarded the GOAWAY and the trailers the client had not read
- Test: std/native/http_test.xo "an HTTP/2 stream's trailers after a stop reach a client that is still sending": on windows/amd64 the base fails 10 of 10 (connection aborted after DATA), the fix passes 20 of 20
- Shipped in: not yet released

## 2026-12-10: fix: on Windows a listen or dial that is the process's first network call resolves its address (task #1945)

- Kind: fix
- Commit: this push
- Found by: running std/http's tests on windows/amd64 for task #1945: every `os.net.listen("127.0.0.1:0")` under `xo test --real` failed with "server misbehaving"
- Go reference: Go's net package starts Winsock at init
- Change: Windows' getaddrinfo ran before WSAStartup when no socket or poller had started Winsock yet, and its WSANOTINITIALISED read as "server misbehaving"; the resolver now starts Winsock first
- Test: std/native/http_test.xo "a listen that is the process's first network call resolves its address": fails at the base on windows/amd64 and passes
- Shipped in: not yet released

## 2026-12-10: fix: an HTTP/2 server no longer hangs a connection after answering a request with no body before reading the request's body (task #1924)

- Kind: fix
- Commit: this push
- Found by: release-eval stage 32 (grpc-go client, `unary.resp_over_max` after `over_max` timed out, 1 run in 30 on linux/arm64 host 2); a window trace of the server under 6 concurrent grpc-go clients
- Go reference: x/net/http2's server sends RST_STREAM NO_ERROR after a response while the client is still sending (RFC 9113 8.1)
- Change: a handler that answered with no body (a gRPC trailers-only status, a 401) without reading the body its client was still sending, and ended before the connection's fiber wrote the head, left the stream open with its NO_ERROR reset set but never sent; the unread body's connection window was never given back, so a later request on the same connection could not send its body and waited (present since v0.25.0, 8ac517e642, streamed request bodies over HTTP/2; seen under load)
- Test: std/native/http_test.xo; internal/stdtest TestH2LateResetOneThread (testdata/h2latereset with XO_THREADS=1, where that order always holds): both fail at the base and pass
- Shipped in: not yet released

## 2026-12-10: fix: a streamed HTTP/2 response's body is not read without the connection's lock (task #1905)

- Kind: fix
- Commit: 490df977ad
- Found by: `--race` runs of std/grpc's 64-call tests (ThreadSanitizer: data race in libcmem free_tc on a shared HTTP/2 connection)
- Go reference: none (Xo's shared HTTP/2 connection)
- Change: a streamed response's body was read from the connection's buffer without the shared connection's lock, so another task reading the connection could resize and free that buffer meanwhile (present since v0.59.0); llrt/http1.xo now reads it under the lock
- Test: std/native/http_test.xo; race runs on linux/arm64 host 3: the base 4 of 6 with a ThreadSanitizer report, the fix 0 of 6
- Shipped in: unreleased

## 2026-12-09: fix: an HTTP/2 request whose body is streamed no longer hangs when its last piece comes as the connection's read starts to wait (task #1880)

- Kind: fix
- Commit: this push
- Found by: the public CI gate (run 48363556964, v0.60.1 on a 4-core runner): std/grpc's "a client stream of many small messages stays linear" did not finish; reproduced on linux/arm64 host 2, 1 run in 96 with 6 busy loops on the test's 4 CPUs (1 in about 9,200 without), and caught with `xo debug -p`: the client's connection owner waited to read, the server's stream handler waited for the rest of the body
- Go reference: x/net/http2's Transport writes a request body from its own goroutine, so no read waits for it
- Change: a streamed body's feeder wakes the connection's owner from its read (hclient.h2_wake_rec: the deadline word to 1, then a kick of the descriptor). The read (fill_plain) reads that word before it waits, and since 1536c013a1 (2026-10-30, v0.36.0) a kick woke only a read already waiting, so a kick in between was lost and the read waited with no deadline. The kick is now kept for the next wait (poll.pd_kick_kept), which returns at once and reads the word again; a connection's own deadlines (netconn.set_deadline) still keep nothing
- Test: std/native/llrt/hclient_test.xo `a kick between the deadline's read and the wait ends the wait` times out at the base and passes
- Shipped in: not yet released

## 2026-12-09: fix: a program with an HTTP client builds for wasip2 again (task #1881)

- Kind: fix
- Commit: this push
- Found by: the lead's mainwasm run (79 wasm goldens failed to build: http, grpc, tls, otlp)
- Go reference: none (a build defect of Xo's wasm target)
- Change: since 4d00e128ed (HTTP/2 multiplexing, ADR 0803, in v0.60.1) a shared HTTP/2 connection's lock yielded its task while contended, a fiber switch the wasm backend has no code for, so every wasip2 build of an HTTP client failed with "the wasm backend does not support the call rt.stack_switch". The yield is behind a compile-time target test; wasm runs one task at a time and never contends the lock.
- Test: golden h2_shared_lock_wasm (4 concurrent gRPC calls on one shared connection; its wasm build fails at the base)
- Shipped in: not yet released (the defect shipped in v0.60.1)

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
- Change: a shared connection's owner (ADR 0803) whose write would block now reads what the server sent into the connection's buffer between short waits for room (hclient.send_plain's drain); Xo's server writes and reads in one task, so over a Unix socket (a few KiB of buffer) both sides blocked writing. A kick for the owner's read (a new stream) no longer ends a write partway: it left part of a frame on the wire and the server ended the connection with GOAWAY FRAME_SIZE_ERROR. A write that fails marks the connection: nothing more is written on it and no new stream takes it
- Test: grpc_test.xo `64 concurrent unary calls of up to 63,000 bytes share a connection to an Xo server (task #1854)` (Unix socket and TCP, the eval's keepalives) times out at the base (1 of 64 in the eval) and passes; 10 of 10 repeated Unix runs of 64 calls passed in about 0.5 s each

## 2026-12-08: fix: send refuses an invalid method as a protocol error, and an empty method sends GET (task #1844)

- Kind: fix
- Commit: this push
- Owner decision: #814 (xw #804 option B): new_request stays infallible; every send path refuses an invalid method token or an unusable URL with a clear ClientErr before dialing
- Tool: std/native/llrt/http1.xo (the invalid method's CResult code, 1 to 4, so it maps to Protocol), std/native/http.xo (an empty method becomes GET in send and open)
- Go reference: net/http's Transport refuses a method that is not a token with `net/http: invalid method "..."` and sends `GET` for an empty one (TestRequestInvalidMethod); a URL that does not parse or has no host fails in the client too (TestTransportClosesBodyOnInvalidRequests)
- Test: `send refuses an invalid method token before dialing` and `an empty method sends GET` fail at the base (InvalidUrl) and pass; the URL rows (`://nope`, `faux://x/`, `http://`) port Go's cases as send-time rows

## 2026-12-08: fix: an HTTP/2 client request refused by the server's TLS alert reports the alert again (task #1822)

- Kind: fix
- Commit: this push
- Found by: public full.yml run 48169871027 (golden tls_mtls failed on every backend), reproduced on the Mac; bisected to 4d00e128ed (HTTP/2 client multiplexing, task #1724)
- Go reference: net/http's Transport, which returns the TLS alert ("remote error: tls: certificate required") of a refused mTLS client
- Change: a shared HTTP/2 connection that failed on a TLS alert ends its streams with the alert (hclient.h2_end_shared reads it as the unshared h2_end does); since 4d00e128ed they ended "http2: client connection lost". Fix by xo-lang-1 (hunk of its #1822 diff), applied and tested by xo-lang-2
- Test: golden tls_mtls (RequireAndVerify: no cert, other CA, no clientAuth) fails at 4d00e128ed and on main before this push, passes after

## 2026-12-08: fix: an HTTP/2 client's clock choices are part of a recording (task #1822)

- Kind: fix
- Commit: this push
- Found by: the public full run 48169871027 (GitHub 4-core arm64) and the Mac: cmd/xo TestRecordReplayNativeGoldens grpc_calls, http_h2_config, http_idle_pings (30 of 30 replays diverged)
- Go reference: none (Go has no record and replay)
- Change: after a read of the connection ends by time, the client's choice (the keepalive PING due, another stream's kick, the stream's deadline; and a reset read as the deadline) is recorded (`hc.h2due`, `hc.h2rst`, hclient.xo fx_choice) instead of compared again with a replay's clock
- Measured: not a speed change
- Test: cmd/xo TestRecordReplayNativeGoldens (grpc_calls, http_h2_config, http_idle_pings); gotcha h2-client-clock-choice-unrecorded.md

## 2026-12-08: test: net/http request, response, header, transfer and proxy tests, and x/net/http2's API tests (task #1812)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http's remaining missing list (114 after #1809)
- Go reference: net/http's request, response, header, transfer, proxy, server and http2 API tests; x/net/http2's API tests (go1.26.11, v0.62.0)
- Change: new corpus internal/stdtest/testdata/corpus/httprequest, two files: 5 rows (Request cookies, SetBasicAuth/GetBasicAuth, the status line with no stutter, a followed redirect) and 97 tests cited in httprequestrest_test.xo with the absent API reason (ParseForm/FormValue caching and MaxBytesReader, Header type and clone, ReadResponse/WriteResponse, Request.Write, x/net/http2's ConfigureTransport/ConfigureServer API hooks, ServeMux and frame-layer internals, proxy Hijack, GetBody). The other 12 (the part 42 transport_test.go set) are xo-lang-2's
- Measured: gotestparity -module http: 1001 named (898 before this share); the 12 remaining are 9209e11280's; the corpus passes 5 of 5 with --real on arm64 and llvm
- Test: internal/stdtest/testdata/corpus/httprequest, both backends

## 2026-12-08: test: net/http transport_test.go share (task #1809)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, net/http's transport_test.go
- Go reference: net/http's transport_test.go (go1.26.11)
- Change: new corpus internal/stdtest/testdata/corpus/http1transport, two files: 13 client rows against std/http's own server (keep-alives via GotConn, gzip whole/short/recursive and a Range request, HEAD with no body, Connection: close on the response and on the request, the trace event order, a rejected TLS handshake's trace, every method's round trip, closing an unread body, 8 concurrent requests) and 82 tests cited in http1rest_test.xo with the absent API or Go harness reason (no cancellation handle or retry/alt-protocol, no pool max/close-idle/idle-timeout options, no proxy CONNECT hooks, no ForceAttemptHTTP2 dial/TLS configs or Clone, no 1xx hook but Got100Continue, response bodies are Bytes not streams, no response-header or handshake timeout, no resolver hook or IDNA, race/stress harnesses)
- Measured: gotestparity -module http: 898 named (803 before this share); transport_test.go has no missing test: the 13 in xo-lang-2's part 42 squash are covered once it lands, and TestTransportProxyHTTPSConnectLeak is cited here for its leak-check half (its client answer is part 41's); the corpus passes 13 of 13 with --real
- Test: internal/stdtest/testdata/corpus/http1transport, both backends
- Note: xo-lang-2's #1798 entry below measured 803; rerun gotestparity after 9209e11280 lands to confirm the four part 42 rows

## 2026-12-08: fix: concurrent first HTTP/2 requests no longer dial a second connection (task #1721)

- Kind: fix (ADR 0803's shared connections, task #1724)
- Commit: this push
- Found by: the #1721 item 4 gate on host 2 (2026-12-08): "conns_per_host spreads concurrent HTTP/2 requests" saw 2 connections with conns_per_host 1 under load
- Change: a request that found no shared connection takes the client pool's lock and, before dialing, checks again for a connection with a free stream slot: one whose dial finished between the two steps is taken instead of dialing a second one (hclient.shared_or_dial, shared_free)
- Go reference: x/net/http2 clientConnPool.getClientConn (one dial per key, under the pool's lock)
- Test: std/native/http_test.xo "concurrent first requests share one dial with conns_per_host 1 (shared_or_dial race)": 32 concurrent first requests to each of 20 servers; under the check and 6 parallel copies it failed 10 of 24 runs at the base and passed 24 of 24 with the fix (Mac, jobs l1-1721-4-race3 and race4)
- Affected: Xo 0.60.0 and earlier, native backends

## 2026-12-08: feature: Client.h2_connect readies an HTTP/2 connection with no request (task #1721)

- Kind: feature (decision 0802 item 4)
- Commit: this push
- Added: `Client.h2_connect(url, timeout)`: the shared HTTP/2 connection to url's host taken or dialed, returned once the server's SETTINGS came (a pseudo stream that sends nothing waits for them); no SETTINGS in time fails with Timeout and the connection is not used again
- Go reference: grpc-go v1.79.2 Dial with WithBlock (the transport ready after the server preface)
- Test: std/native/http_test.xo "h2_connect returns once the server's SETTINGS came" and "h2_connect fails with Timeout when the server sends no SETTINGS"

## 2026-12-08: test: x/net/http2 transport_test.go, first batch (task #1798)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, its golang.org/x/net/http2 package
- Go reference: golang.org/x/net/http2's transport_test.go (v0.62.0)
- Change: new corpus internal/stdtest/testdata/corpus/http2transport, three files: the 12 c0 response-pattern rows (whole or split headers, DATA, trailers absent/whole/split) through a raw-frame server; 10 client rows (undeclared trailer, split invalid trailers, bad header names, statusless response, DATA before HEADERS, zero MAX_FRAME_SIZE, no body means no DATA, two HEAD responses); and 7 h2c rows (TestTransportH2c, TestTransportPath, TestTransportBody, TestTransportReusesConns, TestTransport, the two GotConn hook tests). The share's other 123 tests are cited in http2rest_test.xo with the absent API, Go harness or frame-layer reason
- Bugs: an invalid response trailer in one HEADERS frame was silently dropped (Go errors the stream; bug #1799, fixed in b5828903c9, xo-lang-2 ports its four rows); the client accepted an inbound frame past max_read_frame_size and an h2 response header list past with_max_response_header_bytes (that option caps only an HTTP/1 response head, std/native/http.xo:198; bug #1800, xo-lang-2 ports both rows)
- Measured: gotestparity -module http: 803 named (was 671 before this share), no transport_test.go test missing; the corpus passes 29 of 29 with --real
- Test: internal/stdtest/testdata/corpus/http2transport, both backends
- Affected: no std code

## 2026-12-08: test: x/net/http2 server_test.go, the rest cited (task #1797)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, its golang.org/x/net/http2 package
- Go reference: golang.org/x/net/http2's server_test.go (v0.62.0)
- Change: the share's last 43 tests cited in internal/stdtest/testdata/corpus/http2server/http2rest_test.xo, grouped by what std/http cannot answer: std/native/http's window accounting, a handler parked in a read or write, Go's synctest clock and race harness, and the protocol features and checks a std/http value cannot express
- Measured: gotestparity -module http: 644 named (was 504 before the share), no server_test.go test missing; the corpus passes 55 of 55 with --real
- Test: internal/stdtest/testdata/corpus/http2server, both backends
- Affected: no std code

## 2026-12-08: test: x/net/http2 server_test.go, push 3 of the share (task #1797)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, its golang.org/x/net/http2 package
- Go reference: golang.org/x/net/http2's server_test.go (v0.62.0)
- Change: 24 rows in internal/stdtest/testdata/corpus/http2server, written as raw frames with hand-encoded HPACK: the malformed header-block rejections (names and values, pseudo-headers, :authority userinfo), the stream and connection errors for a self-dependent priority, a HEADERS while a block continues or after it ends, a frame past the read limit, and invalid HPACK blocks
- Measured: the corpus passes 46 of 46 with --real
- Test: internal/stdtest/testdata/corpus/http2server, both backends
- Affected: no std code

## 2026-12-08: test: x/net/http2 server_test.go, push 4 of the share (task #1797)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, its golang.org/x/net/http2 package
- Go reference: golang.org/x/net/http2's server_test.go (v0.62.0)
- Change: 9 response rows in internal/stdtest/testdata/corpus/http2server: the 1 MiB body, Transfer-Encoding stripped, a signed or overflowing Content-Length ignored, no Content-Length on a HEAD of an empty body, invalid field names and values dropped, and the streamed response's trailers (flushed, unflushed, undeclared, and declared but missing)
- Measured: the corpus passes 55 of 55 with --real
- Test: internal/stdtest/testdata/corpus/http2server, both backends
- Affected: no std code

## 2026-12-08: test: x/net/http2 server_test.go, push 2 of the share (task #1797)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, its golang.org/x/net/http2 package
- Go reference: golang.org/x/net/http2's server_test.go (v0.62.0)
- Change: 9 more rows in internal/stdtest/testdata/corpus/http2server, written on a raw connection: DATA, RST_STREAM and WINDOW_UPDATE on an idle stream, CONTINUATION, PRIORITY and HEADERS on stream 0, a client PUSH_PROMISE, the PING reply, and the decoder header table size in the server's SETTINGS
- Measured: the corpus passes 22 of 22 with --real; TestServer_MaxEncoderHeaderTableSize is cited (the Go test reads the encoder's internal table size)
- Test: internal/stdtest/testdata/corpus/http2server, both backends
- Affected: no std code

## 2026-12-08: test: x/net/http2 server_test.go, push 1 of the share (task #1797)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, its golang.org/x/net/http2 package
- Go reference: golang.org/x/net/http2's server_test.go (v0.62.0)
- Change: 13 rows ported over an h2c server and client in internal/stdtest/testdata/corpus/http2server (requests and their bodies, empty responses, header and sniffing rules, client trailers read by a handler); the tests this push cannot answer are cited in that file's header with what std lacks, checked against std/http.xo, std/native/http.xo and spec/std.md; raw-frame rows come in later pushes
- Measured: gotestparity -module http: 573 named (was 504), none of the ported or cited names missing; the corpus passes 13 of 13 with --real
- Test: internal/stdtest/testdata/corpus/http2server, both backends
- Affected: no std code

## 2026-12-08: fix: a proxy's non-200 CONNECT reply with a body is its status error, as Go's (task #1652 part 41)

- Kind: fix
- Commit: this push
- Found by: porting net/http's TestMissingStatusNoPanic (go1.26.11 transport_test.go)
- Go reference: net/http Transport.dialConn: a CONNECT reply other than 200 fails with its reason text, or "unknown status code" when the status line has none, whatever follows the head
- Change: std/native/llrt/hclient.xo tunnel_open refused any bytes after the reply's head before it read the status, so a 400 with a body failed with "bytes after the proxy's response to CONNECT"; it now reads the status first and refuses trailing bytes only after a 200 (before the TLS handshake)
- Test: std/native/http_test.xo "a CONNECT reply without a reason phrase is an error" (fails before with the trailing-bytes error), with TestTransportConnectionCloseOnResponse, TestChunkedNoContent and TestTransportCloseResponseBody ported; native/http 145 of 145
- Affected: clients using with_proxy for https URLs

## 2026-12-08: test: net/http's parsing share ported or cited (task #1787)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, the tests of header_test, cookie_test, request_test, response_test, readrequest_test, requestwrite_test, responsewrite_test, range_test, sniff_test and status
- Go reference: net/http tests (go1.26.11)
- Change: the 18 share tests gotestparity still skipped: 4 ported rows in internal/stdtest/testdata/corpus/httpparsegotests (the 39-row content sniffing table, BasicAuth's 10 cases, multipart form's two error cases and its file name rule) and 14 cited in that file's header with what std/http lacks
- Measured: gotestparity -module http: named 189 (was 171), none of the share's tests missing; ports pass on arm64 and llvm
- Test: internal/stdtest/testdata/corpus/httpparsegotests, both backends
- Affected: no std code

## 2026-12-08: test: the httputil and httptest share of net/http's Go tests ported or cited (task #1783)

- Kind: test
- Commit: this push
- Found by: gotestparity -module http, its net/http/httputil and net/http/httptest packages
- Go reference: net/http/httputil and net/http/httptest tests (go1.26.11)
- Change: the two packages' 52 tests: 6 ported rows in internal/stdtest/testdata/corpus/httputilgotests (the dump functions and the reverse proxy's forwarded request) and 45 cited in that file's header with what std/http lacks; the 52nd, the inbound X-Forwarded-For append test, is xo-lang-2's under task #1784 (Rewrite mode, with_rewrite copies the inbound chain)
- Measured: gotestparity -module http: named 171 (was 119); no missing test in either package (gotestparity skipped all 52 as testing internals before)
- Test: internal/stdtest/testdata/corpus/httputilgotests, both backends
- Affected: no std code

## 2026-12-08: behavior: HTTP/2 requests to one host share a connection (native)

- Kind: behavior, feature (task #1724, ADR 0803)
- Commit: this push
- Found by: task #1721 item 6 (grpc-go's TestServer_MaxHandlers could not hold: every HTTP/2 request had its own connection)
- Go reference: net/http h2_bundle.go (go1.26.11, x/net's http2 transport): http2ClientConn ReserveNewRequest, processResetStream, StrictMaxConcurrentStreams, http2clientConnPool.dialing, healthCheck, closeForLostPing, canRetryError
- Change: concurrent HTTP/2 requests to one host share a connection up to the server's SETTINGS_MAX_CONCURRENT_STREAMS, as Go's Transport: buffered, streamed and piped bodies (http.pipe, duplex), with per-stream flow control; one dial per host at a time, the others join it; a stream reset ends that stream only, and one reset REFUSED_STREAM or PROTOCOL_ERROR before its response, or past a GOAWAY's last stream id, is sent again once on a new connection (x/net canRetryError). With every connection at its cap a request dials another, or with the new `H2Config.strict_max_concurrent_streams` waits for a stream (after the server's SETTINGS). New `Client.h2_config()`. Keepalive PINGs (send_ping_timeout) are the connection's: a lost one fails its streams, not sent again (x/net canRetryError). Not shared yet: requests with declared trailers and clients with idle pings (Client.with_idle_pings). New `H2Config.conns_per_host` (default 1) spreads a client's concurrent requests to a host over up to that many connections
- Measured: bench/perf/h2many (8000 small GETs, 32 tasks, h2c on loopback), host 1 linux/arm64, `xo bench --ab` 4 rounds: one connection per request in flight (before) 30.4 ms, shared 123.6 ms (4.07x slower, 3.95 to 4.17); Go's Transport on one shared connection 117 ms (median of 5). With 4 tasks shared Xo is faster than Go (124 against 157 ms). The cost is serialized reads on one connection, which Go pays too; the gain is fewer dials and handshakes on real networks. bench/perf/h2spread (the same load with `conns_per_host: 32`), host 1 `--ab` 4 rounds: before 30.16 ms, spread 48.09 ms (1.59x, 1.51 to 1.66)
- Test: std/native/http_test.xo, the ADR 0803 tests (concurrent requests on one connection, an I/O owner canceled mid-frame, idle frames and GOAWAY, many streams with timeouts and cancels, streamed responses, piped bodies, strict mode, a reset stream, SETTINGS before a strict stream)
- Affected: Xo 0.59.1 and earlier, native backends

## 2026-12-08: fix: a streamed body's write past its Content-Length fails and sends nothing (native)

- Kind: fix
- Commit: this push
- Found by: porting net/http's TestHandlerWritesTooMuch (task #1652)
- Go reference: net/http server.go response.write and ErrContentLength (go1.26.11)
- Change: a handler of http.stream that set Content-Length and wrote more had its extra bytes sent after the body; the client stopped at the declared length, and on a kept-alive connection the next response began with them. The write past the declared length now fails with "http: wrote more than the declared Content-Length" and sends none of its bytes, as Go's
- Measured: not applicable
- Test: std/native/http_test.xo "a streamed body's write past its Content-Length fails and the client reads the declared bytes, as Go's TestHandlerWritesTooMuch"
- Affected: Xo 0.59.1 and earlier, native backends

## 2026-12-08: fix: a redirect drops the request's own cookies it sets, with a jar (native)

- Kind: fix
- Commit: this push
- Found by: porting net/http's TestClientAltersCookiesOnRedirect (task #1652)
- Go reference: net/http client.go makeHeadersCopier (go1.26.11, golang.org/issue/17494)
- Change: with Client.with_jar, a cookie of the request's own Cookie field was sent on every redirect hop even after a redirect deleted it or set a new value, which the jar then added beside the old one; now, as Go's, a redirect that sets a cookie of that name drops it from the copied field (the rest sorted, one field) and the jar's value is the one sent
- Measured: not applicable
- Test: internal/llvm/testdata/golden/http_client_jar_redirect (every backend)
## 2026-12-08: fix: a ClientStream read after close fails (native)

- Kind: fix
- Commit: this push
- Found by: porting net/http's TestResponseBodyReadAfterClose (task #1652)
- Go reference: net/http transport.go errReadOnClosedResBody (go1.26.11)
- Change: ClientStream.read and read_all after close returned an empty body as a clean end; they now fail with ClientErr.Protocol "http: read on closed response body", as Go's Response.Body.Read does
- Measured: not applicable
- Test: std/native/http_test.xo "a stream read after close fails, as Go's TestResponseBodyReadAfterClose"
- Affected: Xo 0.59.1 and earlier, native backends

## 2026-12-08: feature: a Stopper stops one server gracefully (task #1721)

- Kind: feature (decision 0802 item 5)
- Commit: this push
- Go reference: net/http Server.Shutdown and ErrServerClosed; grpc-go v1.79.2 Server.GracefulStop
- Measured: no speed claim
- Test: std/grpc_test.xo "a Stopper stops the server gracefully" (grpc-go's TestStopBeforeServe, TestGracefulStop and TestServer_GracefulStopWaits)

`http.stopper()`, `Stopper.stop()` and `Server.with_stopper(st)`: a program
stops one server from another task as a process stop request (core 7.5)
stops every server: the listener closes, HTTP/2 connections get GOAWAY,
idle connections close, and `serve` returns Ok once the requests in flight
finish. A server whose `serve` starts after the stop returns
`Err(Io("http: Server closed"))`. Cancelling the scope that serves it still
ends the requests in flight (grpc-go's Stop).

## 2026-12-07: fix: a request with Connection: close no longer leaves its connection in the client's pool

- Kind: fix
- Commit: this push
- Found by: task #1652 (net/http's TestTransportRespectRequestWantsClose)
- Go reference: net/http transport.go persistConn.readLoop (`alive` false when rc.req.Close), request.go Request.Close (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "a request's Connection: close is sent and closes the connection, as Go's TestTransportRespectRequestWantsClose" (fails before the fix: two requests with Connection: close went over one connection)

A request whose fields hold `Connection: close` sent the field but returned
its connection to the idle pool when the server kept it open, so the next
request reused a connection the caller had asked to close. The client now
closes it after the response, buffered or streamed, as Go's transport does
for `Request.Close`.
## 2026-12-07: feature: Router host patterns, http.check_pattern and Router.try_handle (ADR 0798)

- Kind: feature
- Commit: this push
- Found by: task #1643 (Go test parity: 13 host-pattern and 21 pattern-error cases had no std form); owner 2026-12-07 on ask #756 (xw decisions #774, #775), task #1678
- Go reference: net/http pattern.go parsePattern and conflictsWith, routing_tree.go routingNode.match and matchingMethods, server.go ServeMux.findHandler and matchOrRedirect (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "host patterns redirect a missing trailing slash as Go's TestServeWithSlashRedirectForHostPatterns" (13 rows), "check_pattern and try_handle refuse Go's TestParsePatternError rows with Go's reason" (21 rows), "try_handle returns a conflict as an Err and keeps the first route", "host patterns win over hostless ones for their host, as Go's ServeMux"

A pattern may name a host, `[METHOD ][HOST]/[PATH]`, with Go's ServeMux
matching: a request's own host patterns first (its Host without the port,
or with it for a CONNECT), then the hostless ones; host and hostless
patterns never conflict. Before, a host pattern faulted with `host
patterns are not supported`. `http.check_pattern(pattern)` returns Go's
parse error as `Err(http.PatternErr)`, and `Router.try_handle` and
`try_handle_stream` return a parse error or a conflict instead of faulting;
`handle` keeps faulting, as Go's `Handle` panics.

## 2026-12-07: feature: Client.with_max_response_header_bytes (Go's Transport.MaxResponseHeaderBytes); the response head cap is exact and its error names it

- Kind: feature, fix
- Commit: this push
- Found by: task #1652 (net/http's TestTransportResponseHeaderLength); decision #764 (owner, 2026-12-07)
- Go reference: net/http transport.go Transport.MaxResponseHeaderBytes, maxHeaderResponseSize and persistConn.readResponse (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "a response head over the client's cap fails with the cap, exactly at the cap it is read" (fails before the fix: a 1052673 byte head in one write was read as 200, and the error named 1048576) and "a 1 MiB field over a 512 KiB cap fails, as Go's TestTransportResponseHeaderLength"

The client's HTTP/1 response head cap was MAX_HEAD (1052672 bytes, the
server's 1 MiB plus Go's 4096 of slack), checked only on input with no head
end yet, so a head a little over the cap that one read brought whole was
accepted, and the error said 1048576. A head (status line, fields and the
blank line) over the cap now always fails, with `net/http: server response
headers exceeded N bytes; aborted` naming the cap in force.
`Client.with_max_response_header_bytes(n)` sets it (0 or less the default).
The default stays 1052672, a deliberate difference from Go's 10 MiB (spec
4.5). HTTP/2 responses are not affected.

## 2026-12-07: security: a client error shows a redirect URL's password as ***, as Go's

- Kind: security
- Commit: this push
- Found by: task #1658 (from task #1652's TestStripPasswordFromError)
- Go reference: net/http client.go stripPassword (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "a client error hides the URL's password, as Go's TestStripPasswordFromError" (fails before the fix: the error showed user:password@)

A client error that quotes a URL followed through a redirect (an
unsupported scheme, too many redirects, a Location that fails to parse, a
redirect Net.only refuses) quoted it as given, so a `Location` with a
password put that password into the error text, and from there into logs.
The URL is now quoted with the password as `***` (`user:***@host`), as Go's
client does. A request's own URL never showed it: its userinfo becomes basic
auth before the request is made.

- Remote trigger: a server the client is sent to (or redirected to) answers with a Location holding a password; the program logs the error.

## 2026-12-07: security: the client refuses an invalid field name or value before it dials, as Go's Transport

- Kind: security
- Commit: this push
- Found by: task #1652 (net/http's TestTransportRejectsInvalidHeaders)
- Go reference: net/http transport.go Transport.roundTrip, httpguts.ValidHeaderFieldName and ValidHeaderFieldValue (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "the client refuses an invalid field before it dials, as Go's TestTransportRejectsInvalidHeaders" (fails before the fix: every row was sent)

A request field whose name is empty, holds a space, a newline or a byte
outside the token set, or whose value holds a control byte other than tab
(NUL, CR, LF), was sent: a newline in a name reached the server, and a CR or
LF in a value went out as spaces. The client now fails such a request before
it connects, with Go's error (`Get "URL": net/http: invalid header field
name "K"`, or `invalid header field value for "K"`, the value left out), as
an `InvalidUrl` error like the invalid Host refusal.

- Remote trigger: none by itself; the program must put untrusted text into a request's field name or value.

## 2026-12-06: fix: a with_host override is dropped on an absolute redirect, as Go's Client

- Kind: fix
- Commit: this push
- Found by: task #1652 (net/http's TestClientCopyHostOnRedirect)
- Go reference: net/http client.go Client.do, the redirect's host (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "a Host override rides relative redirects only, as Go's TestClientCopyHostOnRedirect" (fails before the fix)

A request's `with_host` Host went on every redirect to the first host,
including one through an absolute `Location`; Go sends it only on a redirect
whose `Location` is relative, so an absolute `Location` now gets its own
host. Decision 0792 supersedes 0541 item 3.

## 2026-12-06: fix: Request.cookie("") is none, as Go's Request.Cookie

- Kind: fix
- Commit: this push
- Found by: task #1652 (net/http's TestRequestCookiesByName)
- Go reference: net/http request.go Request.Cookie (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "a request's cookies by name, as Go's TestRequestCookiesByName" (fails before the fix)

`req.cookie("")` returned the request's first cookie, since the empty name
read as "every cookie"; it is now none, as Go's `Request.Cookie("")`
returns `ErrNoCookie`.

## 2026-12-06: fix: cross_origin refuses a trusted origin url.Parse refuses, as Go's AddTrustedOrigin

- Kind: fix
- Commit: this push
- Found by: task #1652 (net/http's TestCrossOriginProtectionAddTrustedOriginErrors)
- Go reference: net/http csrf.go AddTrustedOrigin (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "cross_origin refuses the trusted origins Go's AddTrustedOrigin does (TestCrossOriginProtectionAddTrustedOriginErrors)" (fails before the fix on https://ex ample.com)

`http.cross_origin(trusted: [...])` accepted an origin whose host held a space (`https://ex ample.com`),
a control byte, a bad escape (`%20` in a host, `%zz`), a bad port (`https://a:b`) or an open bracket
(`https://[::1`). Go's AddTrustedOrigin parses the origin with url.Parse first and returns its error;
the origin is now parsed with std/url's parse first, and the error reads as Go's
(`invalid origin "https://ex ample.com": parse "https://ex ample.com": invalid character " " in host name`).

## 2026-12-06: fix: a redirect keeps Authorization and cookies for the same host name or a subdomain, as Go's client

- Kind: fix
- Commit: this push
- Found by: task #1643 (net/http's TestShouldCopyHeaderOnRedirect)
- Go reference: net/http client.go shouldCopyHeaderOnRedirect and isDomainOrSubdomain (go1.26.11)
- Measured: no speed claim
- Test: std/native/http_test.xo "a redirect to another port of the same host keeps Authorization, as Go's client (task #1643)" (uses net; fails before the fix with auth=-); std/native/llrt/http1_test.xo's TestShouldCopyHeaderOnRedirect rows (25)

The client dropped Authorization, Cookie and the other sensitive fields on a redirect whenever the URL's
host field changed, a port included. Go drops them only when the new host name is neither the initial
name nor a subdomain of it, whatever the ports and schemes: `foo.com:1234` to `foo.com:4321`, `foo.com`
to `sub.foo.com` and `http://foo.com` to `https://foo.com` keep them now. An IPv6 or zoned name is never
a subdomain. Non-ASCII names are compared lower-cased, without Go's IDNA mapping.

## 2026-12-06: fix: a CONNECT in authority form matches no route, as Go's ServeMux

- Kind: fix
- Commit: this push
- Found by: task #1643 (net/http's TestServerValidatesHostHeader through std/native/http_test.xo's generated server validation rows)
- Go reference: net/http ServeMux (go1.26.11 server.go matchOrRedirect: no trailing slash redirect for an empty path)
- Measured: no speed claim
- Test: std/native/http_test.xo "net/http's server validation tables agree with http.server (task #1643)" (42 cases; run with --real: it uses loopback), which failed before the fix (307, then 200)

`CONNECT golang.org:443` reaches the Router with an empty path. The Router read it as `/` and answered a 307
to `/` (or the `/` route); Go's ServeMux matches no route for it and answers 404.

## 2026-12-06: fix: the Router reads //foo, CONNECT paths and empty segments as Go's ServeMux

- Kind: fix
- Commit: this push
- Found by: task #1643 (net/http's TestFindHandler and TestServeMuxHandler through internal/stdtest/testdata/corpus/httpmuxgotests)
- Go reference: net/http ServeMux (go1.26.11 server.go findHandler, pattern.go parsePattern, routing_tree.go matchPath)
- Measured: no speed claim
- Test: std/native/http_test.xo "the Router matches //foo, CONNECT paths and empty segments as Go's ServeMux (task #1643)" (fails before the fix); the httpmuxgotests corpus (55 cases)

Three differences from Go's ServeMux. A pattern dropped every leading slash, so `//foo` was `/foo` and
registering both faulted as a conflict; it now drops one, and `//foo` is an empty segment (a wildcard, as
Go's routing tree files it) and then `foo`. A `CONNECT` request's path was cleaned and answered with a 307
(`/dir/..` to `/`); Go matches it as sent and only adds a trailing slash. And a `{name}` never took an empty
segment, where Go's takes one between two slashes (a `CONNECT` to `/a//b` is the route `/a/{x}/b`).

## 2026-12-06: fix: a request's Cookie fields are read one by one

- Kind: fix
- Commit: this push
- Found by: task #1643 (net/http's TestReadCookies through internal/stdtest/testdata/corpus/httpgotests)
- Go reference: net/http readCookies (go1.26.11 cookie.go)
- Measured: no speed claim
- Test: std/native/http_test.xo "a request's Cookie fields are read one by one, as Go's readCookies (task #1643)" (fails before the fix); internal/stdtest/testdata/corpus/httpgotests (TestReadCookies' two-field rows)

`Request.cookies()` and `cookie(name)` read the Cookie header's joined value, in which two received fields are
separated by ", ", no cookie separator: `Cookie: a=1` and `Cookie: c2=v2` read as one cookie `a` whose value was
`1, c2=v2`, and `cookie("c2")` found nothing. Each field is now read on its own, as Go's readCookies does, and the
3000-cookie limit counts the pairs of every field.

## 2026-12-06: test: a Go-reference property for the client against hostile servers (task #1600)

- Kind: test
- Commit: this push
- Found by: task #1600 (decision 0764 item 9, the peer fixture): the client paths (1xx, Content-Length and chunked bodies, trailers, an early close) had no comparison against net/http
- Go reference: net/http's Transport reading the same bytes (internal/goref/http kind `client`, new), the listener replaying them on 127.0.0.1:0 with the server closing first
- Test: std/http_test.xo "a hostile server's bytes reach the client as net/http reads them": 300 cases on each of seeds 1 and 2 pass; the outcome classes match (`ok s=STATUS b=HEX` or `err CLASS`)
- Timing: none
- Shipped in: not yet released

A drawn response (a 1xx before the final head, odd statuses, a
Content-Length body whole or cut short or shorter than the server sends,
a chunked body whole, cut, or with trailers and no last chunk, a status
line with no reason) is served by the test's peer and read by std/http's
client; the reference's client kind serves the same bytes to net/http's
Transport. Both sides render a class, never an error text: the status and
the body's hex, or one of the ClientErr classes (connect, timeout,
protocol, canceled, tls, invalid-url). Trailers are exercised as input
but not compared: std/http's client Response keeps no trailers.

## 2026-12-05: fix: a failed write does not fail an HTTP/2 stream that has its response (task #1519)

- Kind: fix
- Commit: this push
- Found by: std/grpc's raw HTTP/2 client property (task #1519): a 200 response with a 4091-byte message and trailers failed 10 of 20 replays as `Post "...": EOF` (Internal), though the whole response was in the read buffer
- Go reference: net/http's HTTP/2 transport (the stream's response ends it; a write on the broken connection after that is not the request's failure)
- Test: std/grpc_test.xo "std/grpc's client reads a raw HTTP/2 response as grpc-go's does" and its corpus case std/testdata/fuzz/std_grpc_s_client_reads_a_raw_http_2_response_as_grpc_go_s_does_task_1519_/7da46b6f9f52ce81: 10 of 20 replays fail at the base, 0 of 20 after; 200 cases on each of seeds 1 to 4 and 1000 on seed 1 pass
- Timing: none
- Shipped in: not yet released

H2X.flush made the exchange's result the failed write's (CC_ERR), so a
server that closed right after a complete response, while the client wrote
the WINDOW_UPDATE its read of the body caused, ended the exchange as a
failure with no text ("EOF"). A failed write now marks the connection
broken and lets the pump keep reading: the stream ends with the response
that is already there, and a stream that does not end still costs its
read's error. The broken connection is closed, not pooled.

## 2026-12-05: the request and response head fields and the runtime URL parser in Go reference properties (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, #1505's harnesses while ds-1 was blocked)
- Go reference: net/http ReadRequest and ReadResponse (internal/goref/http's request and response kinds); net/url Parse and ParseRequestURI as the runtime's url_parse answers them (internal/goref/neturl, new, kinds lparse and lpreq)
- Test: std/native/llrt/http1_test.xo "std/http's request head fields ..." and "std/http's response head fields ...", std/native/llrt/neturl_test.xo "the runtime's url_parse answers as Go's net/url ...": 5000 cases on each of seeds 1 to 4 pass; a planted bug in each (a wrong answer for a tab, host and path swapped) fails on seed 1
- Timing: none
- Shipped in: not yet released

The properties port the retired harnesses' generators as they were: field
blocks with obs-fold continuations, control bytes, odd separators, bare
LF line ends and hostile digit runs in a request and a response head
(with #1489's request and response properties, which draw the status
lines, Content-Length conflicts, Transfer-Encoding spellings and
trailers), and structured, absolute and random URLs, one in six cut or
with a byte changed, through both parse shapes. internal/stdtest/
httpheadfuzz_test.go, httprespfuzz_test.go and httpurlfuzz_test.go are
removed with their stdproven harness line; the committed corpora stay
frozen.

## 2026-12-05: fix: a HEAD response has no body, whatever Content-Length it carries

- Kind: fix
- Commit: this commit
- Found by: main's http_gzip golden (task #1529): its `head:` step printed
  Timeout on arm64, llvm and wasm after task #1489
- Go reference: net/http readTransfer (`RequestMethod == "HEAD"`: Body =
  NoBody; the Content-Length field is still ContentLength)
- Test: std/native/http_test.xo "a HEAD response with Content-Length has
  no body and does not wait for one" (fails at the base), and
  TestGolden/http_gzip and TestWasmCommandGoldens/http_gzip
- Timing: none
- Shipped in: unreleased

A HEAD response reports the Content-Length field it carried (the task
#1489 fix, matching readTransfer's parseContentLength), but the shared
client read the body by that length: a server that sends the field and no
body (Go's server does for a HEAD) left the client waiting for bytes that
never come, and it reported Timeout. read_response now returns at once for
a HEAD request, with the headers and no body, as readTransfer sets Body =
NoBody; the reported Content-Length stays the field's.

## 2026-12-05: security: a frame in the middle of a header block after a bad HEADERS is refused

- Kind: security
- Commit: this commit
- Found by: task #1494's frame property against Go's http2.Framer (a HEADERS frame with invalid padding, then a DATA frame where Go expects CONTINUATION)
- Go reference: x/net http2 Framer checkFrameOrder (lastHeaderStream is set before the frame's parser), server.go processSettings/processSetting
- Test: std/native/llrt/hpack_test.xo "H2 frames read as x/net/http2's Framer reads them (task #1494)" (5,000 cases on seeds 1 to 4), and "H2 frame checks give net/http2's errors (task #1494)"
- Timing: none
- Shipped in: unreleased

A HEADERS frame whose padding or priority is invalid is a stream error, but
Go's connection still expects the rest of its header block: the next frame
must be that block's CONTINUATION. std's server returned at the stream
error without entering the state, so a DATA frame (or any other) in the
middle of the block was accepted where Go closes the connection with
PROTOCOL_ERROR: the block's state was confused and a frame a peer could not
send after a valid HEADERS was processed. The state is now set as
checkFrameOrder does, and the checks are compared against http2.Framer on
generated and mutated frames.

## 2026-12-05: fix: an HPACK field taken from the table is bounded by maxstr too

- Kind: fix
- Commit: this commit
- Found by: task #1494's HPACK property (case: block 82, maxstr 5; Go answered `hpack: string too long`)
- Go reference: x/net/http2/hpack v0.58.0 hpack.go callEmit (a field's name or value over the decoder's maximum string length is an error, whether it came from a literal or from the static/dynamic table)
- Test: std/native/llrt/hpack_test.xo "an indexed field longer than maxstr is a decoding error, as x/net/http2/hpack's callEmit" (fails at the base), and the two properties over 5,000 cases on seeds 1 to 4
- Timing: none
- Shipped in: not yet released

decode_part bounded a literal's string by maxstr, but a field served from
the static or dynamic table was emitted whatever its name's or value's
length, so a peer that set a short maximum string length could still
receive a long indexed field. The bound now stops an indexed field too, as
x/net/http2/hpack's callEmit does (a COMPRESSION_ERROR).

## 2026-12-05: fix: a response with no length and no chunked encoding closes, as net/http's readTransfer

- Kind: fix
- Commit: this commit
- Found by: task #1489's HTTP/1.1 property (the Go swap): a 099 or a bare 200 response head
- Go reference: Go 1.26.11 net/http transfer.go readTransfer and fixLength, response.go ReadResponse, request.go readRequest (isH2Upgrade)
- Test: std/native/llrt/http1_test.xo "std/http's HTTP/1.1 response parsing agrees with Go's net/http on generated and mutated messages (task #1489)" (5,000 cases on seeds 1 to 4), and the fixed rows for the close, HEAD's Content-Length and the preface
- Timing: none
- Shipped in: not yet released

A response framed neither by Content-Length nor by Transfer-Encoding ends at
the connection's close, and readTransfer sets Close for it. parse_response
left close false for an HTTP/1.1 response with no length, so the client kept
a connection whose body had ended (a bare `HTTP/1.1 200 OK\r\n\r\n`, or a
99 status line). A HEAD response now reports the Content-Length field it
carried (readTransfer's parseContentLength) where it reported 0, and the
HTTP/2 preface's request reports ContentLength -1 as readRequest's
isH2Upgrade does. The request and response parsers are now checked against
net/http's ReadRequest and ReadResponse (with the server's readRequest
checks) over 5,000 generated and mutated messages on
seeds 1 to 4, and over Go's readrequest_test.go vectors.

## 2026-12-04: fix: a request's keepalive PING is answered only by its own ack, within ping_timeout of its send

- Kind: fix
- Commit: this commit
- Found by: task #1398 (goref-gaps rank 2, Go's ping tests ported)
- Go reference: net/http2 Transport healthCheck (ClientConn.Ping with PingTimeout, matched by its data), TestTransportCloseAfterLostPing (x/net v0.63.0)
- Test: std/native/http_test.xo "a PING ack with other data does not answer the client's PING: the connection is lost after ping_timeout, as Go's http2 healthCheck (task #1398)": at the base the client sent 58 PINGs and failed "request timed out" after 3 s; after, 1 PING and "http2: client connection lost"
- Shipped in: not yet released

With `H2Config.send_ping_timeout` set, a request whose read went silent sent a PING and then took any frame as the answer, a PING ack with other data included, and waited `ping_timeout` again from each frame. A server that acked with the wrong data (or kept sending frames without the ack) kept the request pinging until its own timeout. Now only the ack with the PING's data answers it, and the connection is lost `ping_timeout` after the PING went, as Go's healthCheck.

## 2026-12-03: fix: an idle PING is answered only by its own ack

- Kind: fix
- Commit: this commit
- Found by: ctier facdd65c3a on host 3 (task #1198): golden http_idle_pings printed "without idle pings: ... idle pings yes"
- Go reference: net/http2 ClientConn.Ping (healthCheck) matches the ack by its random data
- Test: golden http_idle_ping_stale_ack (new): a server that answers the idle PING with the ack of the request's PING; 2 idle PINGs before the close at the base, 1 after
- Shipped in: not yet released

`Client.with_idle_pings` sent its PING with the same data ("keepaliv") as the PING a request sends after
`send_ping_timeout` of read silence, and took any ack with that data as its own. A late ack of a request's PING
kept a connection whose peer never answered the idle PING in the pool. The idle PING now carries "idleping".
The golden http_idle_pings counted the request's PINGs as idle ones when a loaded host was slow to answer; it
now counts only "idleping".

## 2026-12-01: feature: Client.with_proxy_func, a proxy chooser that can fail (decision 0685)

- Kind: feature
- Commit: this commit
- Found by: decision 0685 (std/httpproxy fails closed; branch hp-failclosed, landed by task #963)
- Go reference: net/http Transport.Proxy (`func(*Request) (*url.URL, error)`)
- Test: golden http_client_proxy (every backend): an unusable HTTP_PROXY's error fails the request as Connect, `proxyconnect: HTTP_PROXY is set but is not an http or https proxy URL`
- Shipped in: not yet released

`with_proxy_func(f: fn(Url) -> Url? ! Str)` asks f for each request's proxy and each redirect's, as
`with_proxy_for` does; an Err fails the request as `ClientErr.Connect` with `proxyconnect: MESSAGE`,
before any connection. `with_proxy_for` is now `with_proxy_func` of a chooser that never fails.

## 2026-11-27: fix: a server whose scope is canceled as an idle connection wakes no longer reads a freed record

- Kind: fix (memory safety: a use after free in the server's shutdown)
- Commit: this push
- Found by: the scheduled golden free check on linux/arm64 (task #1046): the golden tls_coalesced_finish under XO_FREE_CHECK=1, SIGBUS at 0xdeadbeefdeadbeef in poll.pd_unpark from hserve.drain, about 1 run in 3
- Go reference: none (net/http has no parked connections)
- Measured: no speed claim
- Test: native/llrt/hserve's unit test "the resumer takes parked records back under the server's lock and touches no record the poller holds (task #1046)"; the golden under the free check on linux/arm64, 30 runs with none failing (before: a fault within 4 runs, three times of three)
- Shipped in: not yet released

When a server's scope is canceled, its resumer closes the idle (parked) connections: it copied the list of
their records under the server's lock and, after the unlock, read each record's descriptor to take it back
from the poller. A request or a close reaching one of those connections in between let the poller take the
record first and hand it to cont_fire, which since task #710 (2026-11-22) frees it once the resumer is
ending; hc_park could free one too. The resumer then read the freed record. Without the free check the read
finds whatever the block holds by then (not observed to fail outside the check). The resumer now takes each record back while it holds the lock that every free of
a listed record needs first (hserve.xo claim_parked), and touches only the records it took. The idle
timeout's sweep had the same shape and shares the code.

## 2026-11-24: perf: a streamed request body's pieces are taken in constant time

- Kind: perf
- Commit: this commit
- Found by: decision 0769's scaling evidence for std/grpc (task #874): 200,000 one byte gRPC client stream messages took 1.97 s, 117 times 20,000's
- Go reference: none (Go's http2 client writes a request body through a pipe buffer)
- Test: std/grpc module test "a client stream of many small messages stays linear (scaling guard: client_stream)", failing before
- Shipped in: not yet released

An HTTP/2 client's duplex request body queued its pieces in a list taken
with remove_at(0), so a sender that outran the connection paid n^2. The
queue takes from a head index and drops taken pieces in bulk.

## 2026-11-24: fix: a request body over the cap is 413, chunked or not, default cap or with_max_body

- Kind: fix (behavior: a body over the default cap was cut and handled with 200)
- Commit: this push
- Found by: the owner's v0.55.1 evaluation (bug b113; task #870)
- Go reference: net/http MaxBytesReader (the 413 text); Go has no default cap
- Test: golden http_max_body_cap (four over the cap cases answer 413, bodies at the cap pass; before: the default
  cap cut a Content-Length body to the cap with 200, and a chunked body was not capped under either cap)
- Shipped in: not yet released

The server's body cap (`with_max_body`, else 64 MB or `XO_HTTP_MAX_BODY`) answered 413 only for a
Content-Length body over an explicit `with_max_body`. A Content-Length body over the default cap reached the
handler cut to the cap (std/ui read a 70 MB sync as cut JSON and answered 400), and a chunked body was read
whole whatever the cap, so the cap did not bound memory. Every body over the cap is now
`413 http: request body too large` with the connection closed, before the handler runs; a chunked body is read
no further than the cap.

## 2026-11-24: fix: the Router and file_server as Go's ServeMux and FileServer (b54, b60 to b64)

- Kind: fix (behavior: methods are case-sensitive; new_request keeps the method's case)
- Commit: this push
- Found by: the owner's v0.55.1 evaluation, bugs b54, b60, b61, b62, b63, b64 (task #871)
- Go reference: Go 1.26 net/http ServeMux (routing tree, pattern.go conflictsWith, commonPath), http.Redirect, FileServer's serveFile, NewRequest
- Change: among the routes of one method the most specific wins (`GET /` registered before `GET /{id}/` took /42/, and /42 was not redirected); methods are case-sensitive (`get /a` and `GET /a` are two routes; new_request no longer upper-cases); an empty pattern segment (`/a//b`) is Go's one-segment wildcard, not dropped; a trailing slash redirect to `//` (from `/%2e%2e`) is cleaned to `/`; a conflict names each pattern as written, quoted as Go's %q, and its common path takes the other segment at a `{x...}` or trailing slash; file_server lists a directory named index.html in place of the outer one
- Test: std/native/http_test.xo, six tests (the router's b60 to b64 and file_server's b54), each failing before
- Affected: a route set where a general route came first; programs sending lower case methods; conflict messages
- Shipped in: not yet released

## 2026-11-24: fix: an HTTP/2 stream reset (CANCEL) read once the request's deadline passed is the timeout

- Kind: fix
- Commit: this push
- Found by: the owner's v0.55.1 evaluation, b71 (task #868): grpc-go's server resets a call at its propagated deadline; when the reset was read before the client's own timer fired, the call failed with the stream error (grpc Internal) instead of DeadlineExceeded, 32 of 500 calls against grpc-go's server
- Go reference: grpc-go http2_client.go handleRSTStream (a CANCEL after the deadline is DeadlineExceeded)
- Change: the h2 client reads such a reset as ClientErr.Timeout (reset_is_deadline)
- Test: std/native/llrt/http1_test.xo "a CANCEL reset read once the request's deadline passed is the deadline"; the b71 repro against grpc-go v1.79.2: 500 of 500 DeadlineExceeded after
- Affected: HTTP/2 requests with a timeout whose server resets them at the deadline
- Shipped in: not yet released

## 2026-11-24: feature: effects kept in a --ring binary's effect ring

- Kind: feature
- Commit: this push
- Found by: task #844 (spec core 11.3)
- Go reference: none
- Measured: no speed claim
- Test: internal/stdtest TestNativeCrashBundleRing

In a binary built with `xo build --ring` and run with `XO_RING=N`, the server's accepted connections (each takes a ring of its own) and its requests are kept in the effect ring as a
recording keeps them (fxrec.keeping where the module asked fxrec.recording); std/changes/prelude.md has the
feature. No change without `--ring`.

## 2026-11-22: fix: a request that reaches an idle connection as the server's scope is canceled no longer costs serve 30 s

- Kind: fix
- Commit: this push
- Found by: the audit of the runtime's park paths for the class of #671 (task #710), reading hserve.xo
- Go reference: none (net/http has no parked connections)
- Change: an idle connection the poller has just taken from its descriptor (a request or a close arrived) cannot be taken back by the resumer's drain, and the poller's hand-off (hserve.xo cont_fire) could run after the drain had swept the ready list. The hand-off queued the connection for a resumer that had ended: nothing resumed or closed it, and serve waited out its 30 s. cont_fire now ends such a connection itself, as the drain ends a fired one.
- Measured: with the hand-off held 100 ms in a scratch build, a program that sends its second request on a kept-alive connection as the server's scope ends took 30,096, 30,091 and 30,089 ms before and 152, 155 and 159 ms after (linux/arm64, ~/xo-lead/notes/xo-lang-1/p710/kn2.out)
- Test: std/native/llrt hserve_test.xo "a connection the poller fires after the resumer has drained is ended, not queued" (fails before: the record sits on the ready list)
- Shipped in: not yet released

## 2026-11-22: fix: a server whose scope is canceled right after a request no longer waits 30 s

- Kind: fix
- Commit: this push
- Found by: xo-4c's twincheck of bench/perf/grpcreflect on linux/arm64 host 1 (task #666, then #671): the program was still running 5 s after its last request, in 1 run of 450 to 2 of 92 of a minimal h2c server (one GET, then the scope ends); it ended by itself after 30 s
- Go reference: none (net/http has no parked connections; Server.Shutdown's wait is what srv_wait follows)
- Change: when serve's scope is canceled, the task that resumes parked idle connections ends by closing the ones parked then (hserve.xo drain). A connection that had read "not canceled" just before parked after that drain and before the server was marked stopping, with no task of its own and no resumer left, so nothing closed it and serve waited out its 30 s for the connection to end. An HTTP/2 connection parks the moment its response is sent, which is when a client's scope ends. drain now marks the server (SR_NORESUME, under the lock a park takes), and a park refuses after it or takes itself back when the drain ran between its listing and its park; the connection then reads on, finds the cancel, and ends
- Measured: with the two steps held apart by hand (a scratch build: the park held 60 ms, the stop 400 ms) the program took 31 s in 3 of 3 runs before and 1 s in 3 of 3 after (darwin/arm64)
- Test: std/native/llrt hserve_test.xo "no connection parks once the resumer has drained, or the server stops" (fails without drain's mark)
- Shipped in: not yet released

## 2026-11-21: fix: on wasm (wasip2) a request during an idle PING reuses its connection

- Kind: fix
- Commit: this push
- Found by: tier 919 at 0.55.0 candidate 6 (task #577): TestWasmCommandGoldens/http_idle_pings printed connections 2 for "a request during an idle PING"
- Go reference: golang.org/x/net/http2 Transport healthCheck (the pinged connection stays usable)
- Change: pool_take's wait for a connection out for its idle PING (task #474) returned at once on wasm32, written when the pinger did not run there (task #492 started it), so wasip2 dialed a second connection; the wait now runs on every target, sleeping with rt.clock_sleep_or_cancel on wasm32 (poll.sleep_until needs function addresses wasm lacks)
- Measured: not applicable
- Test: internal/selfhost TestWasmCommandGoldens http_idle_pings (connections 2 before on wasip2, 1 after)
- Shipped in: not yet released

## 2026-11-20: fix: Client.with_idle_pings pings on wasm (wasip2)

- Kind: fix
- Commit: this push
- Found by: task #492 (full wasm follow-up: the http_idle_pings golden printed "idle pings no" on wasip2, where the pinger was never started)
- Go reference: golang.org/x/net/http2 Transport ReadIdleTimeout (healthCheck)
- Test: internal/selfhost TestWasmCommandGoldens http_idle_pings (failed on wasip2 before: idle pings no, then a fault at rt.fn_addr with the pinger on)
- Timing: none
- Shipped in: not yet released

## 2026-11-20: fix: programs serving HTTP build for wasm again

- Kind: fix
- Commit: this push
- Found by: xw-1's bisect of 58 failing wasm goldens on main (task #488) to 745cbde2b (task #286)
- Go reference: not applicable
- Change: h2_pump's yield before its read tick was guarded by a target test at the end of an && chain, which does not prune, so the wasm build reached the native fiber switch and `xo build --targets=wasip2/wasm` of any HTTP server failed ("does not support the call `rt.stack_switch`"); the target test now stands alone
- Measured: not applicable
- Test: TestWasmCommandGoldens and TestSelfhostWasm unfiltered (http_h2c, http_duplex, http_pipe and 55 more fail before); the gate's wasm step now runs those three for any HTTP runtime change

## 2026-11-20: fix: over HTTP/2 and for handle_stream routes the Router sees the escaped path too

- Kind: fix, security
- Commit: this push
- Found by: review of task #238's escaped-path fix (the stream choice and the HTTP/2 Request were left on the decoded path)
- Go reference: net/http h2_bundle.go (the server's URL from :path keeps RawPath), server.go (ServeMux matches URL.EscapedPath)
- Change: the HTTP/2 server's Request had no raw path, so the Router matched the decoded path there (`/a%2Fb` reached `GET /a/b`); the server (HTTP/1.1, HTTP/2, wasi; std/rt's on the Go backend) chose a handle_stream route on the decoded path while the Router dispatched on the escaped one, so a `POST /up/a%2Fb` was read as a streaming `POST /up/a/b` and its plain `POST /up/{f}` handler got an empty body. Both now use the escaped path.
- Measured: not applicable
- Test: golden http_router_escaped_serve (HTTP/1.1 and h2c; fails before: h1 `POST /up/a%2Fb` 0 bytes, h2c `GET /a%2Fb` 200 a/b and `POST /up/a%2Fb` to the stream route)

## 2026-11-20: the Router prefers the request's method and refuses conflicting patterns, `*` is 400

- Kind: fix
- Commit: this push
- Found by: the owner's v0.51.1 evaluation, the std 4.1 doc mismatch (task #238)
- Go reference: net/http routing_tree.go (the method looked up before the path: the request's, GET for HEAD, then any), ServeMux.ServeHTTP (`RequestURI == "*"`), pattern.go conflictsWith and describeConflict
- Change: a route of any method with more literal segments, or registered first, beat a route of the request's method: `/a` answered `GET /a`, `GET /h` answered `HEAD /h`. The request's method is now looked up first, then GET for HEAD, then any, as Go. A request target `*` was redirected (307 to `/*`); it is 400 with `Connection: close`, as Go. `handle`, `handle_stream` and `mount` fault on a route that conflicts with one registered before (pattern.go conflictsWith, describeConflict's words), as Go's Handle panics; the Router took both and answered by its own order. The http_router_paths golden registered `GET /` with `/any/{v}` (Go refuses the pair): it is `GET /any/{v}`; http_router_hooks registered `PUT /items/{id:Int}` twice: once
- Measured: not applicable
- Test: std/native/http_test.xo "the router prefers a route of the request's method, as Go", cases checked against Go 1.26's ServeMux (fails before: `GET /a` gave "any"); "the router refuses conflicting patterns, as Go", 5 conflicts in Go 1.26's words and 6 pairs Go takes (fails before: both patterns register); the Go backend (std/rt/http.go pick, dispatch, std/rt/http_conflict.go) the same, std/rt TestConflictError (fails before: no conflictError) and the router goldens under TestGoldenGoParity
## 2026-11-20: fix: Router.handle faults on the patterns Go's ServeMux refuses

- Kind: fix
- Commit: this push
- Found by: the owner's v0.51.1 evaluation, b36 (task #238)
- Go reference: net/http pattern.go parsePattern (its errors, without the offset), ServeMux.Handle's panic
- Change: `handle` and `handle_stream` took any pattern: `""` matched every path, `/{r...}/admin` never matched, a duplicate name kept one value, `example.com/a` was a path. They now fault with `http: parsing "PATTERN": REASON` in Go's words for each pattern parsePattern refuses; a host pattern faults too (the Router has no host routing). A tab ends the method as a space does (`"GET\t/a"`, as Go). The http_router_paths golden registered `GET /x//y`, which Go refuses: it is `GET /x/y`, with the same output
- Measured: not applicable
- Test: std/native/http_test.xo "the router refuses invalid patterns", 14 refused and 6 taken patterns checked against Go 1.26's messages (fails before: `""` registers); the Go backend (std/rt/http.go checkPattern) the same, std/rt TestPatternError (fails before: no patternError)

## 2026-11-20: fix: the Router matches the escaped path, unescaping each segment once

- Kind: fix, security
- Commit: this push
- Found by: the owner's v0.51.1 evaluation, b35 (task #238)
- Go reference: net/http ServeMux (findHandler: r.URL.EscapedPath() cleaned; routing tree segments and `{p...}` unescaped once; matchOrRedirect)
- Change: the Router cleaned and matched the decoded path, then unescaped its segments again, so `/admin%2Fx` matched `GET /admin/{p...}` and `/%2561dmin/x` became `/admin/x`: a rule on the raw path was bypassed. It now matches the escaped path as Go's ServeMux: `%2F` stays inside its segment (`/files/a%2Fb` gives name `a/b`, `/admin%2Fx` is 404), `%2541` is `%41`, a rest parameter is unescaped once, and the redirect to the cleaned path carries it escaped again (`/static/x/../b%2Fc` to `/static/b%252Fc`, as Go)
- Measured: not applicable
- Test: std/native/http_test.xo "the router matches the escaped path and unescapes each segment once", 11 cases checked against Go 1.26 net/http (fails before: `/admin%2Fx` 200); the Go backend (std/rt/http.go dispatch) the same, golden http_router_paths under TestGoldenGoParity (fails before: `/a/%41/b/%2F` gives `[A] [/]`)

## 2026-11-20: fix: an idle PING that fails closes its connection instead of pooling it due at once

- Kind: fix
- Commit: this push
- Found by: task #474's repro of http_idle_pings on darwin/arm64 (1 run in about 100 stuck with "idle pings no"); `xo debug` on the stuck process showed the pinger task running in idle_ping_take and h2_begin's write, again and again
- Go reference: net/http's http2 healthCheck closes the connection on any ping error (closeForLostPing)
- Change: an idle PING that failed without marking the connection broken (a RST_STREAM on stream 0, a read error other than EOF, a failed write) put the connection back in the pool with its ping time unchanged, so it was due at once and the pinger took it again in a busy loop, leaving the live connections behind it unpinged. A failed idle PING now closes the connection
- Measured: not applicable
- Test: golden http_idle_ping_dead (a server by hand answers each PING with a RST_STREAM on stream 0): more than 1 PING before, 6 of 6 runs; 1 after, 6 of 6 (darwin/arm64)

## 2026-11-20: fix: a request during an idle PING reuses the connection instead of dialing a second one

- Kind: fix
- Commit: this push
- Found by: TestGoldenTasks/http_idle_pings failing once at XO_THREADS=2 in an llvm gate on linux/arm64 ("with idle pings ... connections 2", task #474)
- Go reference: net/http's http2 Transport healthCheck pings a connection that stays usable for requests
- Change: Client.with_idle_pings' pinger takes an idle HTTP/2 connection out of the pool for the PING's round trip, so a request in that window found no idle connection and dialed. The pool now lists the connections out for a PING; a request whose only match is one of them waits for it (at most its ping_timeout, 15 s without one) and reuses it, or dials once the PING failed and closed it
- Measured: not applicable
- Test: http_idle_pings' new case (the proxy holds the PING's ack 300 ms and a request comes during it): connections 2 before, 1 after (native arm64 and llvm; the Go backend gave 1)

## 2026-11-20: fix: a duplex HTTP/2 body over TLS wakes the pump's read without touching the reader's TLS state

- Kind: fix
- Commit: this push
- Found by: reading the #456 fix (task #464); confirmed by TestGoldenTasks/http_duplex_h2tls under ThreadSanitizer, 2 of 40 on linux/arm64 host 2 (a data race in tlsio.save)
- Go reference: not applicable (Xo's own wake of h2_pump's read, task #293)
- Change: the feeder of a duplex body, on another thread, ended the pump's TLS read with tlsio.set_when, which loads, changes and saves the boxed TLS state the reading thread also saves (both released the same box), and the read waited on its own copy's deadline anyway. The TLS handle now holds a wake word beside the box; the feeder stores only that word and kicks the descriptor, and the read's waits treat a set word as a past deadline
- Measured: not applicable
- Test: TestGoldenTasks/http_duplex_h2tls under TSan, -count=40 on host 2 (fails before: 2 of 40)

## 2026-11-20: fix: a duplex HTTP/2 body's wake no longer races the pump's read deadline

- Kind: fix
- Commit: this push
- Found by: stdproven race (internal/llvm TestGoldenTasks/http_duplex under ThreadSanitizer, 2 of 20 on linux/arm64 host 2; task #456), bisected to 48f4957fa (task #293)
- Go reference: not applicable (Xo's own wake of h2_pump's read)
- Change: the feeder of a duplex body, another task on another thread, ends the pump's read by putting the connection's deadline in the past; that word was a plain store racing the read loop's plain load. Every access to the deadline word is now a relaxed atomic (the wake stays ordered by pd_kick under the descriptor's lock)
- Measured: not applicable
- Test: TestGoldenTasks/http_duplex under TSan, -count=40 on host 2 (fails before: a data race in poll_source's feeder)

## 2026-11-19: fix: file_server answers 403 for a directory it may not read

- Kind: fix
- Commit: this push
- Found by: the owner's v0.51.1 evaluation, b31 (task #237)
- Go reference: net/http FileServer (toHTTPError of os.Open's EACCES)
- Change: a directory whose listing the Fs refuses is `403 Forbidden`, before a redirect or an index.html, as Go's FileServer whose open of it fails; it was 500 "Error reading directory" on both backends. The directory is read once and its entries reused for the listing
- Test: internal/llvm/testdata/golden/http_file_server_unreadable_dir (fails before: 500)

## 2026-11-19: security: the HTTP/2 client checks the server's SETTINGS values (GO-2026-4918)

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #398), a Go vulnerability database entry fixed after Go 1.26.0
- Go reference: net/http/internal/http2 frame.go Setting.Valid and transport.go processSettings (Go 1.26.11, the fix for GO-2026-4918)
- Change: a SETTINGS frame whose length is not a multiple of 6 is FRAME_SIZE_ERROR; ENABLE_PUSH or ENABLE_CONNECT_PROTOCOL over 1, or MAX_FRAME_SIZE outside 16384 to 16777215, is PROTOCOL_ERROR; INITIAL_WINDOW_SIZE over 2^31-1 is FLOW_CONTROL_ERROR. Each fails the connection, and the request gets `protocol error: ... connection error: CODE`, as Go's. Before, the client took any value (a MAX_FRAME_SIZE of 0 or a window past 2^31-1 then drove its writes)
- Measured: not applicable
- Test: golden http_h2_client_bad_settings (arm64, LLVM): eight SETTINGS frames from a raw server; every bad one printed "status 200" before the change
- Affected: Xo 0.54.0 and earlier, native backends: the HTTP/2 client (https with h2, and h2c prior knowledge)
- Shipped in: not yet released
- Remote trigger: a server the client connects to

## 2026-11-19: security: a plain server closes a connection that sends nothing after its read header timeout (GO-2026-6089)

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #398): the GO-2026-6089 guard for h2c's preface read found the wider case
- Go reference: net/http server.go conn.serve and readRequest (Go 1.26.11: ReadHeaderTimeout and ReadTimeout run from accept for the first request) and serverHandshake for unencrypted HTTP/2 (the fix for GO-2026-6089)
- Change: until a connection's first response, its wait for a request is the smaller positive of the read and read header timeouts, not the idle timeout (which falls back to the read timeout). Before, a server with only `with_read_header_timeout` kept a connection that sent no byte open with no deadline (HTTP/1.1, and HTTP/1.1 with h2c); the h2c preface read already took the header timeout
- Measured: not applicable
- Test: golden http_h2c_sniff_header_timeout (arm64, LLVM): six cases, HTTP/1.1, HTTP/1.1 with h2c and h2c only, each with 0 bytes and part of the preface; the two 0 byte cases with HTTP/1.1 were "open after 3 s" before the change
- Affected: Xo 0.54.0 and earlier, native backends: `http.server` with a read header timeout and no read or idle timeout
- Shipped in: not yet released
- Remote trigger: any client (connections held open: a denial of service)

## 2026-11-19: security: not affected by GO-2026-6612, GO-2026-6617 and GO-2026-6859 (h2 flow control refund, HPACK encoder race, MaxBytesReader header race)

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #398), Go vulnerability database entries fixed after Go 1.26.0
- Go reference: net/http/internal/http2 server.go closeStream and noteBodyRead (6612), processSetting's encoder table size (6617), server.go MaxBytesReader's Connection: close (6859), Go 1.26.11
- Change: none; Xo was not affected. 6612: h2srv's drop_unread empties a reset stream's buffer under the connection lock as it gives the window back, so body_next, also under the lock, has nothing left to refund. 6617: SETTINGS_HEADER_TABLE_SIZE is queued in H2Conn.sizes and applied by the connection's one encoder before its next block (H2Conn.encode); no other task holds the encoder. 6859: a body over the limit sets a flag on the connection's record and the 413 is a new Response value; a handler's headers are values, never a map the server writes
- Measured: not applicable
- Test: none new (code review; the paths are covered by TestH2Diff and the http goldens)
- Affected: no release
- Shipped in: not yet released

## 2026-11-18: fix: a Content-Length of Int's largest value no longer faults the client

- Kind: fix
- Commit: this commit
- Found by: TestHttpResponseFuzz with the hostile dictionary (task #352): "Content-Length: 9223372036854775807" faulted with "integer overflow: 9223372036854775800 + 55" (the ASCII digit was added before 48 was taken off)
- Go reference: net/http transfer.go parseContentLength (strconv.ParseUint of 63 bits: 9223372036854775807 is a length, 9223372036854775808 an error)
- Test: std/native/llrt/http1_test.xo "a Content-Length at Int's top is that length, one past it is an error (Go's ParseUint of 63 bits)"
- Shipped in: not yet released

## 2026-11-18: fix: an XO_HTTP_MAX_BODY past Int no longer faults

- Kind: fix
- Commit: this commit
- Found by: review of the `v * 10 + c - 48` parsers after the Content-Length overflow (task #352)
- Go reference: none (XO_HTTP_MAX_BODY is Xo's own; it reads as C's atoll, which saturates at LLONG_MAX)
- Test: std/native/llrt/http1_test.xo "XO_HTTP_MAX_BODY's digits past Int are Int's largest, as atoll saturates (task #352)"
- Shipped in: not yet released

## 2026-11-18: feature: Request.gone closes when an HTTP/2 client is gone

- Kind: feature
- Commit: this push
- Found by: decision 0718 (the grpchealth Watch leak, xw question 153)
- Go reference: net/http Request.Context (the server cancels it when the client's connection closes or its HTTP/2 stream resets)
- Test: std/native/http_test.xo "Request.gone closes when the HTTP/2 client resets the stream"
- Shipped in: not yet released

## 2026-11-17: perf: a chunked response body no longer copies the buffered input for each chunk

- Kind: perf
- Commit: this commit
- Found by: decision 125 (std/sse stress heap profile: raw.str_at under cbody_next was 59% of its allocation)
- Go reference: net/http/internal/chunked.go (chunkedReader reads the size line with bufio.Reader.ReadSlice, no copy of what follows)
- Test: std/native/http_test.xo "a chunked body of many small chunks in one buffer is read without copying the buffer per chunk" (50,000 one byte chunks behind an 800 KB header: 289 to 472 ms before, 24 ms after, budget 150 ms)
- Timing: the client's CRLF check copies at most 2 bytes and its size line at most 4098; the trailer of the last chunk still reads all the buffered input, once per body
- Shipped in: not yet released

## 2026-11-17: feature: Client.with_idle_pings pings idle HTTP/2 connections

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc-go's keepalive.ClientParameters PermitWithoutStream true needs pings with no stream open)
- Go reference: golang.org/x/net/http2 transport.go (ReadIdleTimeout: healthCheck on a connection with no stream, closed when the ack misses PingTimeout)
- Test: internal/llvm/testdata/golden/http_idle_pings (an idle pooled connection gets PINGs; a dead one leaves the pool and the next request goes out at once, where without the call it waits ping_timeout on the dead one)
- Timing: none (one task per client; each sweep walks the HTTP/2 pool under its lock)
- Shipped in: not yet released

## 2026-11-17: feature: HTTP/2 server connection age limit (H2Config max_connection_age, max_connection_age_grace)

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc-go's keepalive.ServerParameters MaxConnectionAge and MaxConnectionAgeGrace)
- Go reference: google.golang.org/grpc v1.79.2 internal/transport/http2_server.go keepalive (Drain("max_age"), the grace's close, the +-10% jitter of server.go)
- Test: std/grpc_test.xo "keepalive_server ends a connection at max_connection_age after its grace, as grpc-go's"
- Timing: none (one comparison per loop turn of a connection)
- Shipped in: not yet released

## 2026-11-17: perf: a duplex request's piece written by another task wakes the pump's read

- Kind: perf
- Commit: this commit
- Found by: task #293, the follow-up to #286 (a piece written while the pump waited in its 10 ms read tick went out after the tick)
- Go reference: net/http2 Transport writes a request body from its own goroutine (transport.go writeRequestBody), so a piece goes out when written
- Test: std/grpc_test.xo "a message another task sends while recv waits does not wait for the h2 read tick" (300 rounds within 1.5 s; over 1.5 s before)
- Timing: none beyond the test (one lock and, while the pump waits, a deadline store and a descriptor kick per piece)
- Shipped in: not yet released

## 2026-11-17: feature: Client.with_dial_addr

- Kind: feature
- Commit: this commit
- Found by: task #236 (std/grpc's unix: targets, grpc.behavior.unix_targets)
- Go reference: net/http Transport.DialContext (a dialer that ignores the address asked for)
- Test: std/native/http_test.xo "with_dial_addr dials one address for every request, a Unix socket included" (the URL's host kept, an attenuated Net refusing), arm64 and LLVM; golden http_cross_origin
- Timing: none (a client without it dials as before)
- Shipped in: not yet released

## 2026-11-17: feature: HTTP/2 PING rate enforcement (H2Config min_ping_interval, ping_without_stream)

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc-go's keepalive.EnforcementPolicy needs a PING rate check in the h2 server; decision 83)
- Go reference: google.golang.org/grpc v1.79.2 internal/transport/http2_server.go handlePing (maxPingStrikes 2, defaultPingTimeout 2 h, resetPingStrikes on HEADERS and DATA); Go's net/http has no such check
- Test: std/grpc_test.xo "keepalive_server closes a connection that pings too often, as grpc-go's enforcement policy" (three PINGs acked with no GOAWAY, the fourth acked then GOAWAY ENHANCE_YOUR_CALM "too_many_pings")
- Timing: none (one branch per received PING)
- Shipped in: not yet released


## 2026-11-17: perf: a duplex request's next piece goes out without waiting for the 10 ms read tick

- Kind: perf
- Commit: this commit
- Found by: task #286, the grpcreflect perf twin (a gRPC send then recv on one stream took 11.1 ms a round against grpc-go's 0.1 ms)
- Go reference: net/http2 Transport writes a request body from its own goroutine (transport.go writeRequestBody), so a piece goes out when written
- Test: std/grpc_test.xo "a bidi stream's send then recv rounds do not wait for the h2 read tick" (300 rounds within 1.5 s; 3.3 s before)
- Timing: the Mac, one stream: 2,000 send then recv rounds 22.07 s before, 118 ms after; 500 against grpc-go's server 5.53 s before, 49 ms after (grpc-go's client: 44 ms); a stream that sends once and receives 10,000 messages 2.4 to 3.5 ms before, 2.2 to 2.8 ms after
- Shipped in: not yet released
## 2026-11-17: feature: a Date set empty sends no Date

- Kind: feature
- Commit: this commit
- Found by: task #236 (grpc.behavior.response_head: grpc-go's server head has no Date)
- Go reference: net/http server.go (a handler's Header["Date"] = nil suppresses the Date, chunkWriter.writeHeader; x/net/http2 writeResHeaders the same)
- Test: std/native/http_test.xo "a Date set empty sends no Date" over HTTP/1.1 and h2c (an empty Date field was sent before), arm64 and LLVM
- Timing: none (one more header test per response head)
- Shipped in: not yet released

## 2026-11-17: fix: a WINDOW_UPDATE after a stream's flow control reset no longer ends the HTTP/2 connection

- Kind: fix
- Commit: this push
- Found by: h2spec v2.6.0 on linux/arm64 host 2 (6.9.1 #3), the h2c server against Go's net/http twin
- Go reference: Go 1.26.11 net/http's HTTP/2 server (a frame on a closed stream is ignored)
- Test: TestH2Diff probe "stream window overflow twice" (two WINDOW_UPDATEs of 2^31-1 in one write): RST_STREAM FLOW_CONTROL_ERROR with the connection open, as the Go backend; it read GOAWAY FLOW_CONTROL_ERROR before
- Timing: none

The native HTTP/2 server reset a stream whose window a WINDOW_UPDATE pushed past 2^31-1, as RFC 9113 6.9.1 says,
but a second WINDOW_UPDATE read in the same batch found the reset stream, took its window for one a SETTINGS had
pushed past the limit, and ended the whole connection with GOAWAY FLOW_CONTROL_ERROR. A stream the server reset now
ignores the frames still in flight for it.

## 2026-11-17: feature: the client's view of the TLS handshake

- Kind: feature
- Commit: this push
- Found by: task #236 (grpc-go's authority validation needs the server certificate the client saw)
- Go reference: Go 1.26.11 net/http (Response.TLS, a tls.ConnectionState)
- Test: golden tls_mtls (get and open over HTTPS report TLS 1.3, the server leaf and one verified chain; a Response built by hand reports none)
- Timing: none (the state is read once per exchange)

`Response.tls_state()` and `ClientStream.tls_state()` return what the client's handshake negotiated, as
`Request.tls_state()` does on the server: the version, ALPN, the server's certificates and the verified chains.
None over a plain connection, as Go's nil resp.TLS.

## 2026-11-17: feature: headers set from a streamed response's function, and a full duplex head sent late

- Kind: feature
- Commit: this push
- Found by: task #89 (decision 0699: grpc-go's SetHeader and SendHeader)
- Go reference: Go 1.26.11 net/http (w.Header() until the first Write or Flush; ResponseController.EnableFullDuplex sends nothing)
- Test: golden http_set_header over HTTP/1.1, HTTP/2 and Router.call; the Go backend, native and LLVM print the same
- Timing: none (one check per write)

`BodyWriter.set_header(name, value)` sets a header until the head goes out (the first write or flush, or the
function's return) and answers false after. `Response.with_late_head()` is `with_full_duplex` with the head left
to the first write or flush; `with_full_duplex` still sends it at once.

## 2026-11-17: fix: a native server's memory no longer grows with each streamed response

- Kind: fix
- Commit: this push
- Found by: task #199: the std/sse stress (decision 0616) grew its resident set; split into a server and a client process, a plain `http.stream` handler's server grew from 26 MB to 138 MB mapped in 60 s while the client stayed at 10 MB
- Go reference: none (Xo's runtime table)
- Test: std/native/llrt/hserve_test.xo (`xo test --std-module=native/llrt/hserve`): 1,000 streams one after another use one slot (1,000 before), a taken stream's number never finds a later stream
- Timing: none

The native runtime keeps the function of each streamed response
(`http.stream`, and each idle connection's park) in a table until the
response is sent. A taken slot was never used again, so the table grew
by a slot per response, doubling its array, for the life of the
server. A taken slot is now used by the next stream, and a stream's
number carries its slot's generation, so a number already taken (a
Response value sent twice) finds nothing rather than a later stream. A
server answering 4.2 million streamed responses in 60 s now stays at
6 to 7 MB mapped.

## 2026-11-17: fix: an HTTP/2 response's NO_ERROR reset follows its trailers

- Kind: fix
- Commit: this push
- Found by: task #115: the std/grpc stress (std/evidence/grpc/stress) saw a 50 ms deadline call end with "stream error ... NO_ERROR; received from peer" instead of DeadlineExceeded
- Go reference: golang.org/x/net/http2 server (RST_STREAM NO_ERROR after the response when the request is still open; RFC 9113 8.1)
- Test: golden http_h2_rst_after_trailers (arm64 and llvm): a stream error and no trailers before, the trailers after
- Timing: none

A full duplex HTTP/2 handler that wrote its head and body, let them go
out, and then ended with trailers while the client was still sending
its request body had its RST_STREAM NO_ERROR sent at once, before the
trailers (the reset waited only for queued head and data, not for the
end of the stream). The client then saw a stream error and no
trailers; a gRPC call past its deadline lost its grpc-status this way.
The reset now waits for the trailers (or the empty DATA that ends the
stream).

## 2026-11-16: fix: a traced send on the Go backend delivers its WroteHeaders and WroteRequest

- Kind: fix
- Commit: this push
- Found by: task #151: internal/llvm TestGoldenGoParity/http_client_trace failed in the 6 h tier on host 4 and passed alone
- Go reference: net/http/httptrace (the hooks run on the connection's writer goroutine: http2 writeRequest, HTTP/1 writeLoop)
- Test: internal/llvm TestGoParityUnderLoad (XO_TEST_GO_PARITY_LOAD=N, every CPU busy): http_client_trace differed in 5 of 20 and 6 of 20 runs on host 1 before, 0 of 30 after; http_max_idle 0 of 30
- Timing: none

On the Go backend `send` (and `open` at the head) could return before
the connection's writer goroutine recorded WroteHeaders and
WroteRequest, most often for an HTTP/2 request under CPU load, so the
traced function missed them or got them with a later call. Delivery
now waits (at most a second) for WroteRequest once a connection was
got, as the native backends, which write the request on the calling
task, always had it. The goldens http_client_trace and http_max_idle
also run a part again (up to 5 times) when Go's pool timing dropped a
connection (a request written more than 50 ms before its writer
reported it is not reused) or the writer recorded its events after the
response.

## 2026-11-16: feature: HTTP/2 extended CONNECT (RFC 8441), off by default

- Kind: feature
- Commit: this push
- Found by: task #89 (decision 0687 stage 1)
- Go reference: Go 1.26.11 net/http h2_bundle.go (http2disableExtendedConnectProtocol, GODEBUG=http2xconnect=1; newWriterAndRequest) and internal/httpcommon NewServerRequest
- Test: internal/llvm TestH2ExtConnect: the Go backend's server with GODEBUG=http2xconnect=1 and the native ones (llvm, arm64) give the same SETTINGS entry and the same answers to 11 raw frame requests (extended CONNECT with and without :path, :scheme, :authority, a body, a query, a relative path, an empty :protocol; a plain CONNECT; GET with and without :protocol); TestH2Diff's ":protocol" case keeps the default off
- Timing: none (one word read per request's pseudo fields)

`http.H2Config{extended_connect: true}` sends SETTINGS_ENABLE_CONNECT_PROTOCOL 1 and admits a `:protocol`, which
handlers read as `Request.protocol()`. Off (the default, as Go's), a `:protocol` stays a stream error.

## 2026-11-16: fix: http.server on FakeNet serves raw connections

- Kind: fix
- Commit: this push
- Found by: task #120 (aws-43's #90 race work): a websocket.dial to an http.server on an in memory listener deadlocked
- Go reference: net/http Server.Serve (every accepted connection is served)
- Test: std/websocket_test.xo "a websocket client on FakeNet reaches http.server's upgrade route" (XO-F001 deadlock before, passes on arm64 and LLVM); golden internal/gen test_websocket_fakenet on the Go backend (faulted at dial before: "an in memory connection is read and written through its task"), with a reader and a writer task on one connection and a raw HTTP/1.1 request
- Timing: none

A served in memory listener routed client requests in process but left
the raw connections `os.net.dial` made to it in the backlog, so a
WebSocket client, which writes its own handshake, waited forever. The
server now accepts them and serves each through the real HTTP/1.1 path
(llrt hconn reads and writes the test world's in memory end). On the
Go backend they are served by an HTTP/1.1 loop in tasks of the server's
scope (std/rt memserve.go), and std/websocket's connections over FakeNet
read and write through the task using them, so `websocket.dial` on
FakeNet works there at all.

## 2026-11-16: feature: dump_request, dump_request_out, dump_response (httputil Dump*)

- Kind: feature
- Commit: this push
- Found by: task #89: stdaudit gaps httputil.DumpRequest, DumpRequestOut, DumpResponse
- Go reference: net/http/httputil dump.go (Go 1.25); the Go backend calls it
- Test: golden http_dump (go, arm64, LLVM): bodies on and off, two fields of a name, with_host, a query with no path, User-Agent, Content-Length, Accept-Encoding and Range rules, HEAD, an ftp URL, 204 and an unknown status
- Timing: none

The three dumps give a request or response as HTTP/1.1 text, the fields
sorted by name, as Go's httputil writes them.
## 2026-11-16: feature: timeout_handler (Go's TimeoutHandler)

- Kind: feature
- Commit: this push
- Found by: task #89: stdaudit gap http.TimeoutHandler
- Go reference: net/http server.go TimeoutHandler and timeoutHandler.ServeHTTP (Go 1.25)
- Test: golden http_timeout_handler (go, arm64, LLVM): a fast handler passes with its status and headers; a sleeping one gets 503 with Go's page, a text message and an HTML message (sniffed Content-Type), its later step never runs; a 404 passes
- Timing: none

The middleware runs the chain under task.with_timeout. Unlike Go, a
handler that computes without blocking is canceled at its next
cancellation point (core 7.2), not at the deadline.

## 2026-11-16: feature: http.encoded_responses and BodyCoder (decision 0674)

- Kind: feature
- Commit: this push
- Found by: task #89: std/brotli's responses (decision 0666) needed gzip_responses' rules for another Content-Encoding without std/http importing std/brotli
- Go reference: klauspost/compress gzhttp's rules (as gzip_responses); andybalholm/brotli's HTTPCompressor
- Test: golden http_brotli_responses (go, arm64, LLVM; a token of its own with a BodyCoder that marks write, flush and finish); golden http_gzip_responses unchanged
- Timing: none

`http.encoded_responses(token, min_size, whole, stream)` applies
gzip_responses' rules for any Content-Encoding token, with `whole` for a
buffered body and a BodyCoder (write, flush, finish; `uses sync`) for a
stream. gzip_responses is now `encoded_responses("gzip", ...)`.
## 2026-11-16: feature: client trace events (`Request.with_trace`, decision 0677)

- Kind: feature
- Commit: this commit
- Found by: task #55 (client_golang's InstrumentRoundTripperTrace needs Go's httptrace), the 0655 audit's open map.txt rows
- Go reference: net/http/httptrace ClientTrace (go1.26.11): GetConn, GotConn, DNSStart, DNSDone, ConnectStart, ConnectDone, TLSHandshakeStart, TLSHandshakeDone, WroteHeaders, WroteRequest, GotFirstResponseByte, Got100Continue, PutIdleConn
- Test: golden http_client_trace (fresh, reused, POST, redirect, a response closing its connection, refused dial, a streamed body read to its end and closed early, a name looked up, TLS fresh and reused; arm64 and LLVM equal to the go backend)
- Affected: every backend; a wasip2 command dials through its host (one ConnectStart and Done, no DNS events); FakeNet exchanges record none
- Shipped in: not yet released

`req.with_trace(on)` records the exchange's events as the transport reaches
them, each with `at`, the instant it saw it, and calls `on` for them in
order when `send` returns or `open` returns the head (or either fails), and
for the rest (PutIdleConn last) when an opened body is read to its end or
closed. HTTP/2's WroteRequest and GotFirstResponseByte are recorded when the
response head arrives on the native backends. WroteHeaderField,
Wait100Continue and Got1xxResponse are not offered.
## 2026-11-16: feature: Request.basic_auth, with_basic_auth, without_header (BasicAuth, SetBasicAuth, Header.Del)

- Kind: feature
- Commit: this push
- Found by: task #89 (features Proven): stdaudit gaps http.Request.BasicAuth, SetBasicAuth and Header.Del; DetectContentType mapped to std/mime.detect_content_type, which is Go's sniffing already
- Go reference: net/http request.go (BasicAuth, parseBasicAuth, SetBasicAuth), header.go (Del)
- Test: golden http_basic_auth (go, arm64, LLVM): net/http's TestSetBasicAuth, TestGetBasicAuth and TestParseBasicAuth cases, and Del of a repeated header in any case on a request and a response
- Timing: none

`req.basic_auth()` returns the user and password of an `Authorization:
Basic` header as Go's BasicAuth does (the scheme in any case, split at the
first colon), `with_basic_auth(user, password)` sets it, and
`without_header(name)` removes every value of a header from a request or
a response.

## 2026-11-15: fix: callback hooks may record what they see (decision 0662)

- Kind: fix
- Commit: this commit
- Found by: decision 0662 made a closure capturing a Mutex, Chan or Atomic perform `sync`; the tls and http goldens (tls_verify, tls_keylog, tls_certsel, tls_resume, tls_verify_conn, http_request_guards, test_fakenet_tls) failed XO0701 on main
- Go reference: none
- Test: internal/llvm goldens tls_verify, tls_keylog, tls_certsel, tls_resume, tls_verify_conn, http_request_guards; internal/gen test_fakenet_tls
- Shipped in: not yet released

`Client.with_verify_conn` and `ReverseProxy.with_rewrite` take `uses sync` functions, so a hook may record what it saw in a captured Mutex or Chan (decision 0662). A pure hook still fits.

## 2026-11-15: breaking: a failed TLS handshake is `ClientErr.Tls(err: tls.TlsErr)`

- Kind: breaking
- Commit: this push
- Found by: the lang3 crypto/tls audit (T12), option (2) of ADR 0644, the owner's decision through the lead (2026-11-15)
- Go reference: net/http's client errors wrapping crypto/tls's (errors.As with *tls.CertificateVerificationError, tls.RecordHeaderError, *tls.ECHRejectionError; go1.26.11)
- Test: golden http_tls (every certificate failure is Tls with its kind, CertificateVerification with the x509 UnknownAuthority, CertificateInvalid Expired or Hostname; arm64 equal to the go backend); golden error_text_http (the Tls display)
- Affected: every backend but a wasi:http component (its host does TLS)
- Shipped in: not yet released

A request whose TLS handshake fails in the client (a certificate that does
not verify, a first record that is not TLS, a rejected ECH, the client's
own tls errors) returns `ClientErr.Tls(err)`, where it returned
`Protocol(msg)`: `err.kind` is the typed tls error and `err.msg` the old
Protocol text, so `e.display()` is unchanged. A server's alert stays
`Connect("remote error: tls: ...")` and a plain HTTP server
`Protocol(...)`, as Go's types. Migration: an exhaustive match on
`ClientErr` adds a `Tls(e)` arm (`http.ClientErr.Tls(e) => e.msg` keeps
the old Protocol text); a library that must build on 0.51 too ends the
match with a wildcard arm instead.

## 2026-11-15: feature: `Url.to_url()` gives std/url's full `Url`

- Kind: feature
- Commit: this push
- Found by: owner decision through the lead (2026-11-15)
- Go reference: net/http Request.URL (a *url.URL from url.Parse)
- Test: golden http_url_to_url (arm64, LLVM and Go backends; the want text is Go's net/url output for the same URLs, the query as Values.Encode sorts it); std/native/http_test.xo "to_url gives the url.Url of the same text, its query sorted as Values.encode" (native and LLVM)
- Affected: every backend
- Shipped in: not yet released

`to_url` brackets an IPv6 host (its zone decoded, as url.parse gives it) with `:port` when set, carries `user` and `password` as a `Userinfo` (none when both are unset), keeps the decoded path with an empty `raw_path`, and writes the query as `raw_query` with its keys sorted. An escaped slash in the path (`/x%2Fy`) is lost, since `http.Url` holds the decoded path only.
## 2026-11-14: fix: a client request to a URL that does not parse reports Go's parse error

- Kind: fix
- Commit: this push
- Found by: aws-43, while fixing zone escapes in client URLs (`http://[fe80::1%25xo%2Fzone]/`, whose zone escape Go refuses)
- Go reference: net/http NewRequest and Client.Get (url.Parse's error)
- Test: golden http_client (native and Go backends), cases "bad escape" and "bad zone escape"
- Affected: every release (every backend)
- Shipped in: not yet released

`new_request` keeps a URL that does not parse as a path, and `send`, `get` and `open` refused it as `absolute URL required: URL`, which hid why. They now report url.Parse's error, as net/http does (`invalid URL: parse "http://h/%zz": invalid URL escape "%zz"`); a URL that parses but has no scheme or host (`/inspect`) is still `absolute URL required`.
## 2026-11-14: fix: a client request to an IPv6 literal with a zone keeps the zone escaped

- Kind: fix
- Commit: this push
- Found by: aws-43, checking the SSRF impact of the url zone fix (be1a6c8d7) (`client.get("http://[fe80::1%25eth0]/y")`)
- Go reference: net/url URL.String (a host's `%` escaped as `%25`, encodeHost)
- Test: golden http_client_zone (native and Go backends; fails before the fix on both: `invalid URL escape "%xo"`)
- Affected: every release with RFC 6874 zones in client URLs (every backend)
- Shipped in: not yet released

The client rebuilds the URL it sends from the parsed URL, whose host holds the zone unescaped (`fe80::1%eth0`), and wrote it back inside brackets as it was, so `http://[fe80::1%25eth0]/y` became `http://[fe80::1%eth0]/y` and the request failed as `invalid URL: parse ...: invalid URL escape "%et"` before any dial. The rebuilt text now escapes the host as Go's URL.String does (`%25`, and any other byte a host does not keep), so it parses back to the same host and the request dials it, as net/http's does.

## 2026-11-14: feature: Client.with_max_idle_per_host (Go's Transport.MaxIdleConnsPerHost)

- Kind: feature
- Commit: this push
- Found by: Xo Lang 1 (32 concurrent clients to one backend on a 28-core host left about 27,500 TIME_WAIT sockets per benchmark run: the client kept at most 2 idle HTTP/1.1 connections per host and redialed the rest); owner decision 2026-11-14: Go's name and default
- Go reference: net/http Transport.MaxIdleConnsPerHost, DefaultMaxIdleConnsPerHost (2; 0 the default, negative keeps none)
- Test: golden http_max_idle (arm64, LLVM, Go parity): a raw server counts accepts; 4 sequential requests use 1 connection by default and 4 with -1; two rounds of 8 concurrent requests use at most 8 with 8 (the default makes more: 3 of 3 control runs, darwin/arm64)
- Timing: none
- Shipped in: not yet released

`with_max_idle_per_host(n)` sets how many idle HTTP/1.1 connections the client keeps per host (its address, and for https its server name) between requests: 0 is the default, 2, and a negative n keeps none. The native pool is process-wide; each connection carries the limit of the client that returned it (hclient P_MAX_IDLE), and the whole pool still keeps at most 100 (MaxIdleConns). HTTP/2 connections are multiplexed and not affected.

## 2026-11-14: security: a streaming client decodes a gzip response 4 KiB of input at a time

- Kind: security
- Commit: this push
- Found by: Xo Lang 2 and the lead, from the std/compress security review (decision 0616): what one Decompressor write can hold for a std caller
- Go reference: net/http's gzipReader (the caller's Read buffer bounds what one Read decodes)
- Affected: Xo 0.51.0 and earlier, native backends: ClientStream.read and read_all of a gzip response the client asked for
- Test: golden http_gzip_hostile (arm64, LLVM, Go parity): about 1 MB of gzip that inflates to 1000 MB, read through ClientStream.read(64 KiB) and read(1 MiB); heap peak under 50 MB (fails without the change: 1409 MB)
- Timing: that response read whole in 0.82 s at 23 MB RSS on darwin/arm64 (0.81 s at 1064 MB before)
- Shipped in: 0.51.1

The client gave its Decompressor each chunk it received in one write, and a write returns all the output its input completes: a body read whole or a large chunk of a hostile gzip response (DEFLATE gives up to about 1032 bytes a byte) became up to max_size (1 GiB) of output at once, held about twice while copied. The received bytes now go to the Decompressor at most 4 KiB at a time (GZ_SLICE), the next slice only once read has returned the last one's output, so one write's output stays near 4 MB. read_all still gathers up to its max_size (default 1 GiB) by design, as Go's io.ReadAll gathers all; a caller reading an untrusted response whole passes a smaller max_size.

## 2026-11-13: intended difference: a CONTINUATION far over the header list limit ends the HTTP/2 connection, where Go 1.26.11 keeps it open

- Kind: intended difference from Go (no change in Xo)
- Commit: this push
- What: a HEADERS or CONTINUATION fragment more than twice the size the header list may still hold ends the connection with GOAWAY PROTOCOL_ERROR (h2srv.xo, since the HTTP/2 server's first release). Go up to 1.26.1 did the same (readMetaFrame); Go 1.26.11 keeps the connection open and keeps reading the block.
- Why Xo keeps it: such a fragment can never complete a field the server will accept, so reading on only spends the server's CPU and the connection's time on a block that ends in 431 at best (the CONTINUATION flood class, CVE-2024-27316). Closing bounds what one client can make the server do; a client within the limit is not affected.
- Test: TestH2Diff's "header list far too large" case, where h2Intended (internal/llvm/h2_diff_test.go) maps the Go oracle's "open" to Xo's GOAWAY.
- Affected: none (no Xo behavior changed)

## 2026-11-13: security: an empty CONTINUATION frame costs the HTTP/2 server only its read

- Kind: security
- Commit: this push
- Found by: Lang 2's review of the GO-2023-1571 fix (decision 0616); no Go advisory (Go's hpack Decoder.Write returns at once on an empty write)
- Test: golden http_h2_empty_continuation (50000 empty frames after 800 KB of a field's value: 2.2 s before the fix, 3 ms after, on arm64; the request still answered)
- Affected: every release up to 0.50.1 (native and LLVM backends)
- Shipped in: not yet released
- Remote trigger: any HTTP/2 client (a denial of service: CPU)

Each CONTINUATION frame asked HPACK to decode again and copied the header bytes already waiting, even when the frame brought no bytes, so empty frames cost time in proportion to what was waiting. An empty CONTINUATION that does not end the block is now read and dropped; an empty HEADERS frame still opens its block (golden case: empty HEADERS, then one CONTINUATION with the whole block, answered 200; Lang 2's review).

## 2026-11-13: security: Request.query_all counts the parameters before splitting, and is empty past 10000

- Kind: security
- Commit: this push
- Found by: Lang 2's review of the std/http security fixes (decision 0616), the query_all half of GO-2026-4341 (CVE-2025-61726)
- Go reference: net/url ParseQuery (the parameter count checked before any part is made; Request.URL.Query() is then empty)
- Test: golden http_form (query_all of 10000 parameters gives 10000 values, of 10001 none; fails before the fix with 10001)
- Affected: every release up to 0.50.1, all backends
- Shipped in: not yet released
- Remote trigger: any client of a route that calls query_all (a denial of service: memory and CPU for a long run of `&`)

query_all split the raw query on every `&` before looking at any pair, and returned values past the 10000 parameter limit where Go's Query() returns none. It now counts the separators first and answers [] past the limit, as url.parse_query does since its own fix.

## 2026-11-14: security: an HTTP/2 connection's buffered request bodies are bounded by flow control

- Kind: security
- Commit: this push
- Found by: aws-43, the follow-up to the 2026-11-13 body budget entry (no Go advisory: net/http's server hands bodies to handlers as they arrive and returns the window as they read)
- Test: golden http_h2_body_budget, rewritten with a client that keeps to the windows (fails before the change, 3 of 3 runs: what it sent on unfinished streams passed four bodies' limit; Go parity file want_go.txt: net/http reads the bodies, refuses none)
- Affected: every release up to 0.51.1 (native and LLVM backends; the Go backend is net/http's)
- Shipped in: not yet released

A body read whole before its handler runs (a `handle` route) gave its connection window back as each DATA frame arrived, and only REFUSED_STREAM bounded the bodies buffered: four bodies' limit (`XO_HTTP_MAX_BODY`), plus the 1 MiB window the client still held. The window now comes back only while the bodies buffered plus the window the client holds stay within four bodies' limit; the rest is owed until a body is handed to its handler or dropped. A client that keeps to the windows is slowed instead of refused; a stream is refused (REFUSED_STREAM, before a handler saw it, so a client may retry it) only when the client has no window left and no buffered body can end, and still when the connection window alone is larger than the budget (a small `XO_HTTP_MAX_BODY`).

## 2026-11-14: security: an HTTP/2 connection holds at most its flow control window of unread streamed bodies

- Kind: security
- Commit: this push
- Found by: aws-43, measuring the 2026-11-13 body budget fix for handle_stream routes (no Go advisory: net/http's server returns the connection window as the handler reads, and a closed stream's unread bytes when it closes)
- Test: golden http_h2_stream_window (fails before the fix: the client never stalls, 200 parked streams held 200 MiB)
- Affected: every release up to 0.51.1 (native and LLVM backends; the Go backend is net/http's)
- Shipped in: not yet released

A handle_stream route's body came back to the client's connection window as each DATA frame arrived, and only its stream window as the handler read, so a client could open max_concurrent_streams (250) streams to handlers that do not read yet and send each a full stream window (1 MiB): about 250 MiB buffered on one connection. The connection window now comes back as the handler reads, as Go's does, and a stream that closes or is reset gives back its unread bytes and drops them. One connection then holds at most its window (1 MiB) of unread streamed bodies; the 2026-11-13 entry's note that handle_stream routes were unchanged held for the stream window only.

## 2026-11-13: security: an HTTP/2 connection buffers at most four bodies' worth of unfinished request bodies

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), an extra finding (no Go advisory: net/http hands a body to its handler as it arrives and returns the window as the handler reads)
- Test: golden http_h2_body_budget (fails before the fix: eight unfinished uploads on one connection all buffered)
- Affected: every release up to 0.50.1 (native and LLVM backends; the Go backend is net/http's)
- Shipped in: not yet released

A route that takes its body whole buffered each HTTP/2 request body until it ended, and gave the flow control window back at once, so one connection could hold max_concurrent_streams (250) bodies of up to the body limit (64 MiB) each. The unfinished bodies a connection buffers for streams no handler has yet are now capped together at four times the body limit (XO_HTTP_MAX_BODY, spec/std.md 4.6); the stream that would pass the cap is refused with RST_STREAM REFUSED_STREAM, which tells the client no handler saw it and it may retry. Routes with handle_stream are unchanged (their window comes back as the handler reads).

## 2026-11-13: security: an HTTP/1.1 server reads a slowly sent request head in linear time

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), an extra finding (no Go advisory: net/http reads a head line by line)
- Test: std/native/llrt/http1_test.xo "a head sent a byte at a time is scanned and parsed a bounded number of times"
- Affected: every release up to 0.50.1 (native and LLVM backends)
- Shipped in: not yet released
- Remote trigger: any client of the server (a denial of service: CPU)

The server looked for the end of an incomplete head from its start and parsed all of it again after every read, so a client sending a head of up to the 1 MiB limit a few bytes at a time cost the server time quadratic in its length. The scan now resumes where the last one ended, and an incomplete head is parsed again only when it has doubled (its early errors are still answered).

## 2026-11-13: security: an HTTP/1.1 server never sends a 100 Continue after the response head

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2021-0224 (CVE-2020-28362 class: net/http's canWriteContinue)
- Go reference: net/http server.go (expectContinueReader.Read writes 100 Continue only while canWriteContinue; WriteHeader clears it)
- Test: golden http_continue_after_head (fails before the fix: a 100 Continue followed the 200 head)
- Affected: every release up to 0.50.1 (native and LLVM backends; full duplex and streamed responses that read the body after their head)
- Shipped in: not yet released
- Remote trigger: any client sending `Expect: 100-continue` to a route whose response head goes out before it reads the body.

A handler whose response head went out before it read an `Expect: 100-continue` body made the server write `HTTP/1.1 100 Continue` after the final head, where the client reads it as body bytes. Writing the head now ends the chance of a 100 Continue, as in net/http; the change of state is atomic, and a head waits for a 100 Continue already being sent (net/http's writeContinueMu), since a full duplex handler may read and write from two tasks.

## 2026-11-13: security: CONNECT ends HTTP on its connection: the server after any answer, the client after sending it, and ReverseProxy refuses it

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2026-6605 (CVE-2026-56866), with Go 1.26.11's server rule for GO-2026-6613
- Go reference: go1.26.11 net/http server.go (closeAfterReply after any CONNECT; a 2xx answer without Content-Length, Transfer-Encoding or Connection), transport.go (no keep-alive after CONNECT), httputil reverseproxy.go (CONNECT answered 405)
- Test: golden http_request_guards (a GET after a CONNECT is not read; ReverseProxy answers CONNECT 405 on arm64, llvm and the Go backend); golden http_client_connect_pool (a request after a CONNECT, sent or opened as a stream, dials anew on every backend)
- Affected: every release up to 0.50.1; the server part native and LLVM backends, the client and ReverseProxy parts all backends (the Go backend's client sets Close on a CONNECT, which Go 1.26.1's transport did not do itself)
- Shipped in: not yet released

A CONNECT request turns its connection into something other than HTTP, but the client pooled the connection after the answer, and ReverseProxy forwarded CONNECT upstream like any request; a body sent with it could then be read as a request of its own (a desynchronization class). The client now closes the connection after a CONNECT whatever the answer, with send and with open, ReverseProxy answers CONNECT 405 as Go 1.26.11 does, and the server, which since the entry below closed only after a 2xx answer, closes after any answer to CONNECT and sends a 2xx one without framing or Connection fields.

- Remote trigger: an upstream or client in a position to desynchronize the connection; a program sending CONNECT itself.

## 2026-11-13: fix: an HTTP/2 server closes a failed connection at its linger deadline while input still arrives

- Kind: fix
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2022-0969 (CVE-2022-27664)
- Go reference: net/http h2_bundle.go goAwayTimeout (the connection closes a second after a GOAWAY of an error)
- Test: none fails before the fix: a loopback client flooding a failed connection still left the server idle reads, where the deadline was already checked (arm64, llvm); the review records the run
- Affected: none shown
- Shipped in: not yet released

After a GOAWAY of an error the server drops what the peer sends and closes a second later, but it checked that deadline only when a read found nothing. The deadline is now also checked after each read that brought data, so a peer that never pauses cannot hold the connection open.

## 2026-11-13: security: serve_content ignores a Range header of more than 200 ranges

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2026-6609 (CVE-2026-78667)
- Go reference: net/http fs.go parseRange (defaultMaxContentRanges 200, counted before parsing), go1.26.11
- Test: std/native/http_test.xo "a Range header of more than 200 ranges is ignored, as Go 1.26.11"
- Affected: releases with serve_content and file_server (decision 0306) up to 0.50.1, native and LLVM backends; the Go backend gets Go's limit with its move to go1.26.11
- Shipped in: not yet released

`serve_content` (and so `file_server`) parsed every range of a Range header, so one request could ask for a header's worth of tiny ranges and make the server parse and answer them all (a denial of service class). A header of more than 200 ranges is now ignored and the whole content is served, as in Go 1.26.11.

- Remote trigger: any client of `serve_content` or `file_server`.

## 2026-11-13: security: ReverseProxy forwards only the query its parse and rewrite hook saw

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2022-1038 (CVE-2022-2880) and GO-2026-4976 (CVE-2026-39825)
- Go reference: net/http/httputil reverseproxy.go cleanQueryParams (applied before Rewrite), go1.26.1
- Test: golden http_request_guards (a query with a bad escape and a semicolon reaches the upstream as the parsed `a=1`, a clean one as written; arm64, llvm and the Go backend)
- Affected: releases with http.reverse_proxy (decision 0404 stage D) up to 0.50.1, all backends
- Shipped in: not yet released

`ReverseProxy.serve` forwarded the incoming raw query as written while its parse matched what the request's query showed. Parameters the parse dropped (a semicolon, a bad percent escape, or any past the 10,000 parameter limit) were invisible to the rewrite hook but still reached the upstream (a query smuggling class). Such a query is now rebuilt from the parsed parameters, as Go's cleanQueryParams does; a clean query is still forwarded as written, keeping repeated keys and their order, as Go forwards it. `url.query` holds each key's first value only, so a hook that checks a key which may repeat reads `query_all` or `raw_query` (Lang 2's review; ReverseProxy's documentation says so).

- Remote trigger: any client of a server using `reverse_proxy`.

## 2026-11-13: security: a native server closes the connection after a 2xx answer to CONNECT

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2026-6613 (CVE-2026-94439)
- Go reference: GO-2026-6613 (net/http server kept reading requests after a 2xx CONNECT answer), fixed in go1.26.9
- Test: golden http_request_guards (a GET after a CONNECT answered 200 is not read; the Go backend's go1.26.1 still reads it, want_go.txt)
- Affected: every release up to 0.50.1, native and LLVM backends
- Shipped in: not yet released

A 2xx answer to an HTTP/1 CONNECT turns the connection into a tunnel for the client and any proxy in front, but the server went on reading HTTP requests from it. A proxy that forwarded the tunnel's bytes could have them served as requests (a request smuggling class). The server now closes the connection after such an answer; std/http has no server side tunnel, so nothing is lost.

- Remote trigger: any client, when a handler answers CONNECT with 2xx.

## 2026-11-13: security: an HTTP/2 client drops a response's connection specific fields and a malformed Content-Length

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2026-6610 (CVE-2026-78660)
- Go reference: net/http/internal/http2 transport.go (go.dev/cl/835145): connHeaders deleted from the response, Content-Length kept once only when every value agrees and parses
- Test: std/native/llrt/http1_test.xo "an HTTP/2 response's framing fields as Go's fix for GO-2026-6610 leaves them"; the HTTP/2 and reverse proxy goldens
- Affected: releases with the native HTTP/2 client up to 0.50.1, native and LLVM backends; the Go backend's HTTP/2 client too (Go 1.26.1's transport passed these fields; std/rt now drops them)
- Shipped in: not yet released

An HTTP/2 response's Connection, Keep-Alive, Proxy-Connection, Transfer-Encoding and Upgrade fields, and a Content-Length of any form, reached the program as received. A reverse proxy could then write a malformed Content-Length to an HTTP/1 client of a HEAD request or of HTTP/1.0 (a response smuggling class). These fields are now dropped, as in Go; Content-Length stays only as one run of digits all its values agree on.

- Remote trigger: an HTTP/2 server the program talks to. A Content-Length is kept only as Go's ParseUint(v, 10, 63) takes it: digits whose value is at most 2^63 - 1 (Lang 2's review: a longer run of digits passed before).

## 2026-11-13: security: a streamed request's declared trailer names are capped at 64

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2026-6603
- Go reference: GO-2026-6603 (HTTP/2 server memory from Trailer declarations), fixed in go1.26.9
- Test: std/native/http_test.xo "a request's declared trailer names are each kept once, at most 64 of them"
- Affected: releases with handle_stream trailers (decision 0433) up to 0.50.1, native and LLVM backends
- Shipped in: not yet released

A `handle_stream` route's body kept one string per name in the request's `Trailer` field. Over HTTP/2, many streams could each declare a header list's worth of short names, costing far more memory than the header bytes (a denial of service class). Names are now kept once each and at most 64 of them, the most trailer fields a body may end with, and the scan stops there.

- Remote trigger: any client of a server with a `handle_stream` route.

## 2026-11-13: security: an HTTP/2 server's SETTINGS and connection WINDOW_UPDATE frames no longer walk every open stream

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2026-6611 (CVE-2026-78669)
- Go reference: Go's fix (go.dev/cl/847186, go1.26.9): an INITIAL_WINDOW_SIZE change is O(1), each stream's window relative to it, an overflow a FLOW_CONTROL_ERROR when next used
- Test: the HTTP/2 goldens (http_h2_config, http_h2c, http_h2c_sniff, http_stream_body_h2, http_duplex_h2tls, grpc_calls and the other http_ and grpc_ programs, 52 of them on arm64 and llvm)
- Affected: every release with the native HTTP/2 server up to 0.50.1, native and LLVM backends
- Shipped in: not yet released

Each SETTINGS frame with SETTINGS_INITIAL_WINDOW_SIZE updated every open stream's send window, and each SETTINGS frame and connection WINDOW_UPDATE then visited every open stream again to wake it. A peer with many streams open could make each small frame cost work for every stream (a denial of service class). A stream's window is now kept relative to the peer's initial window, so the change is one store; a window it pushes past 2^31-1 fails the connection with FLOW_CONTROL_ERROR when next used, as in Go. Streams are woken only when one stopped on the window that grew.

- Remote trigger: any HTTP/2 client.

## 2026-11-13: security: an HTTP/2 server decodes a header field cut across CONTINUATION frames once

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2023-1571 (CVE-2022-41723)
- Go reference: golang.org/x/net/http2/hpack Decoder.parseFieldLiteral (the fix: both strings whole before either is decoded)
- Test: std/native/llrt/hpack_test.xo (a block fed at every cut decodes as the whole block; a field cut before its value ends decodes nothing of it)
- Affected: every release with the native HTTP/2 server up to 0.50.1, native and LLVM backends (the Go backend serves with Go's net/http)
- Shipped in: not yet released

The server's HPACK decoder decoded a literal field's name before it knew the value had arrived, and decoded it again with each later fragment while the value was incomplete. The CPU cost of a header block could grow with the square of its size (a denial of service class). A field is now decoded only once both of its strings are whole.

- Remote trigger: any HTTP/2 client.

## 2026-11-13: behavior: a server answer that closes after a request body too large: Connection: close after the handler's fields, and none on HTTP/1.0, as Go 1.26.11

- Kind: behavior
- Commit: this push
- Found by: TestHTTPParseDiff and TestHTTP1ParseDiff against the go1.26.11 oracle (every host on 1.26.11 since 2026-11-13)
- Go reference: net/http chunkWriter.writeHeader and requestTooLarge (go1.26.11: requestTooLarge no longer sets the handler's Connection header; a closing HTTP/1.0 answer sets setHeader.connection = "")
- Test: TestHTTPParseDiff (POST HTTP/1.0 keep-alive with Content-Length 1000000), TestHTTP1ParseDiff (OPTIONS * with Content-Length 5000); arm64, llvm

## 2026-11-13: behavior: a response with a malformed header field: the error quotes the line, as Go 1.26.2 and later

- Kind: behavior
- Commit: this push
- Found by: the Go 1.26.1 to 1.26.11 toolchain trial (owner item 9, 2026-11-13: TestGoldenGoParity's http_client_responses differed)
- Go reference: net/textproto readMIMEHeader as net/http's ReadResponse reports it (go1.26.11; go1.26.1 printed the text raw)
- Test: goldens http_client_responses (want.txt) and TestHTTP1ClientDiff (testdata/http1_client.txt) rewritten from the Go backend on go1.26.11; arm64, llvm, Go parity
- Timing: none (error text only)
- Shipped in: not yet released

The native client's `malformed MIME header line` and `malformed MIME header initial line` errors show the field line as a Go quoted string (`"X-Ctl: a\x01b"`), as net/http's do with Go 1.26.2 and later.
## 2026-11-13: security: a client never writes a CR or LF from with_host or User-Agent into the request

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2023-1878 (CVE-2023-29406)
- Go reference: net/http request.go (Request.write: httpguts.ValidHostHeader, and headerNewlineToSpace on User-Agent), go1.26.1
- Test: golden http_request_guards (arm64 and llvm want.txt; on the Go backend Go's net/http sends an empty Host and rejects the User-Agent value, want_go.txt)
- Affected: every release up to 0.50.1, native and LLVM backends (the Go backend sends with Go's net/http)
- Shipped in: not yet released

A request's Host (`Request.with_host`) and its `User-Agent` value were written into the HTTP/1 request head as given, outside the header writer that turns CR and LF into spaces. A program that put untrusted text into either could have it add header fields or a second request. A Host with a byte outside Go's ValidHostHeader set now fails the request with `http: invalid Host header` before it connects (Go sends an empty Host on plain HTTP/1, for Unix socket addresses this client does not dial). A User-Agent's CR and LF become spaces and the value is trimmed, as in Go.

- Remote trigger: none by itself; the program must pass untrusted text to `with_host` or the User-Agent header.

## 2026-11-13: security: a native server closes the connection after a request with both Transfer-Encoding and Content-Length

- Kind: security
- Commit: this push
- Found by: the std/http stress program (decision 0616, std/evidence/http/stress); the lead asked for RFC 9112's rule over Go's (2026-11-13)
- Go reference: net/http server.go (readTransfer drops Content-Length under chunked and keeps the connection open), go1.26.1; RFC 9112 6.3 item 3 (the server MUST close the connection after responding)
- Test: golden http_request_guards (a GET pipelined after the request is not answered; arm64 and llvm want.txt, the Go backend want_go.txt); internal/stdtest/httpsmuggle_test.go keeps the framing equal to Go's
- Affected: every release up to 0.50.1, native and LLVM backends; the Go backend serves with Go's net/http and still keeps the connection open
- Shipped in: not yet released

A request with both `Transfer-Encoding: chunked` and `Content-Length` was already framed by chunked alone, as in Go. The server now also answers it with `Connection: close` and closes the connection, so any bytes after the request on that connection are never read as another request. A front proxy that framed the same request by its Content-Length could otherwise have the bytes it took as body served as a request of their own (request smuggling).

- Remote trigger: any client.
- Behavior change: a client that pipelines requests after such a request gets no answer to them and must reconnect.

## 2026-11-12: feature: Client.with_jar and CookieStore

- Kind: feature
- Commit: this push
- Found by: decision 0617 B (the owner's high group of std features, 2026-11-12; the owner chose the installer pays, 2026-11-12)
- Go reference: net/http client.go (Client.Jar: send adds Jar.Cookies to each request and stores resp.Cookies() with Jar.SetCookies, redirects included), go1.26.1
- Test: golden http_client_jar (a redirect's cookie reaching the next hop, a final response's kept, the request's own Cookie first, no jar no cookies, a program's own store; arm64, llvm, Go parity)
- Timing: none (one store call each way a hop, only with a jar)
- Shipped in: not yet released

`with_jar(store, clock)` gives the client a `CookieStore` (`cookiejar.Jar`, or a program's own). Each hop asks the store for its URL's cookies, appended after the request's own `Cookie` field, and stores the response's `Set-Cookie` fields at the clock's time. Go's redirect rule that drops a request's own Cookie field when the jar changed a cookie of the same name is not ported: the request's own field is kept on same host hops and dropped on cross host ones, as without a jar.

## 2026-11-12: feature: Client.with_proxy and with_proxy_for; fix: the Go backend no longer reads HTTP_PROXY implicitly

- Kind: feature, fix
- Commit: this push
- Found by: decision 0617 B (the owner's high group of std features, 2026-11-12); the Go backend's implicit proxy found while porting it
- Go reference: net/http transport.go (connectMethod, dialConn's CONNECT and its error texts, Proxy, OnProxyConnectResponse), go1.26.1
- Test: golden http_client_proxy (a forward proxy over raw TCP: absolute form with Proxy-Authorization, a redirect asking the chooser again, https through CONNECT with the certificate verified, a chooser's None, Net.only refusing the proxy, a refused CONNECT; arm64, llvm, Go parity)
- Timing: none (a chooser call a request; the tunnel is one round trip on a new connection)
- Shipped in: not yet released

Plain http goes to the proxy in absolute form, https through a CONNECT tunnel with TLS to the server inside; an attenuated Net must admit the proxy; tunnels pool by target, proxy and credentials. The Go backend's transports were clones of Go's DefaultTransport, which reads HTTP_PROXY, HTTPS_PROXY and NO_PROXY on its own, so a Go backend program went through a proxy the native one did not use and Net.only never saw; now neither backend uses a proxy unless the program sets one.

## 2026-11-11: feature: Url user and password, display and redacted, Basic auth from the URL

- Kind: feature
- Commit: this push
- Found by: the std audit of 2026-11-11 (the url.Userinfo rows of scripts/stdaudit/map.txt), decision 0606
- Go reference: net/url url.go parseAuthority, Userinfo.String, URL.Redacted, shouldEscape (encodeUserPassword); net/http client.go send (go1.26.1)
- Test: the httpurl corpus (Go's URL.User, User.String and Redacted on the userinfo of Go's url_test.go inputs and 600 random ones, go, arm64, llvm); golden url_userinfo (display, redacted, the Authorization header a client sends; arm64, llvm, Go parity)
- Timing: none (a parse of the userinfo only when the URL has one)
- Shipped in: not yet released

http.Url gains user and password as defaulted fields, so every literal still compiles; parse_url used to drop them. A URL's password now reaches display: log redacted() instead. A client request to a URL with a user sends Authorization: Basic unless it sets its own. An empty userinfo (http://@host) reads as none, so display writes no "@" there where Go's String does.

## 2026-11-11: feature: file_server(fs, strip), Go's FileServer over an Fs

- Kind: feature
- Commit: this push
- Found by: std audit 2026-11-11 gap 10 (decision 0607)
- Go reference: net/http fs.go FileServer, FileServerFS, StripPrefix (go1.26.1)
- Test: http corpus FS_TREE and FS_REQS (35 requests: files, HEAD and POST, missing paths, directories with and without index.html, index.html and trailing slash redirects with the query, paths through a file, `..`, escaped and odd names, If-Modified-Since on files and listings, ranges, strip) against Go's FileServerFS over the same tree, on go, arm64, llvm
- Shipped in: not yet released

A handler for `Router.handle`. The Fs is the sandbox, so `os.fs.sub(dir)`,
an attenuated Fs or `embed.Dir.fs()` serves only what it holds. Files are
read whole and passed to serve_content until a streaming serve_content
exists. The Go backend runs net/http's FileServer over an http.FileSystem
that reads through the Fs; native code is a port of serveFile and dirList.

## 2026-11-11: feature: cross_origin, CrossOrigin.check and middleware (Go's CrossOriginProtection)

- Kind: feature
- Commit: this push
- Found by: std audit 2026-11-11 gap 14
- Go reference: net/http/csrf.go (go1.26.1)
- Test: http corpus TRUST (12 origins), CHECKS (500 requests over methods, Hosts, paths, Sec-Fetch-Site and Origin, with trusted origins and bypass patterns) and DENIED, from Go, on go, arm64, llvm
- Shipped in: not yet released

Go's protection as a value: `cross_origin(trusted, bypass)` checks the
origins as AddTrustedOrigin does (its errors), `check(req)` is Check
(its texts), and `middleware()` is Handler with http.Error's 403. Bypass
patterns are Router patterns. There is no SetDenyHandler: a program that
wants its own response calls `check` in its own middleware. The Go backend
runs net/http's CrossOriginProtection; native code is a port.

## 2026-11-11: fix: Request.host() is with_host's host on native backends

- Kind: fix
- Commit: this push
- Found by: the CrossOrigin corpus (native and Go disagreed)
- Go reference: Request.Host
- Test: http corpus, the host() line of the CrossOrigin test (go, arm64, llvm)
- Shipped in: not yet released

`r.with_host(h).host()` gave the Host the request came with ("" for one
built with new_request) on arm64, amd64 and LLVM, and `h` on the Go
backend. It is now `h` everywhere, as Go's Request.Host.

## 2026-11-11: behavior (Go backend): query_all reads the query with std/url's port

- Kind: behavior
- Commit: this commit
- Found by: decision 0597's url follow-up (the Go backend still parsed queries with Go's net/url)
- Go reference: net/url ParseQuery, URL.Query
- Test: golden http_form on arm64, LLVM and the Go backend (TestGoldenGoParity)
- Shipped in: not yet released

On the Go backend `Request.query_all` split the raw query with Go's `url.ParseQuery`, a map, and kept invalid UTF-8 as `%XX` afterward, so two keys that read as one name (`%FF` and `%25FF`) came back in map order. It now unescapes each pair in order with std/url's `query_unescape`, as the native backends do, so every backend gives the same values in query order.

## 2026-11-11: docs: the header says what the module is for

- Kind: docs
- Commit: this commit
- Found by: pkg.xolang.org and xolang.dev showed `xo doc std`'s summary of std/http as a spec reference or a note about the file (the Xo Lead, 2026-11-11)
- Go reference: none
- Test: cmd/xo TestDocStdSummaries
- Shipped in: not yet released

The header comment of std/http.xo opens with a sentence that says what the module is for, which `xo doc std` lists as its summary. No declaration changed.

## 2026-11-10: behavior (Go backend): BodyReader.multipart reads with std/multipart's Reader

- Kind: behavior
- Commit: this push
- Found by: decision 0597 part 3 (one multipart implementation)
- Go reference: mime/multipart Reader.NextPart and Part.Read (go1.26.1)
- Test: goldens http_multipart_stream, http_form, multipart_reader and multipart_basic on the Go backend (TestGoldenGoParity)
- Shipped in: not yet released

On the Go backend `PartReader` wrapped Go's mime/multipart.Reader; it now runs std/multipart's
`Reader`, generated into std/rt (decision 0597), as the native backends do, so a part's head, its
data and the error texts are the same on every backend.

## 2026-11-10: refactor: integer bounds as `Int.max` and `Int.min` (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt64 and MinInt64)
- Test: the std module tests and goldens of the gate; the self build

`9223372036854775807` and `-9223372036854775807 - 1` in std/http's code are
`Int.max` and `Int.min`; masks, Float literals, comments and texts keep their
digits. No behavior change.

## 2026-11-10: fix (Breaking): Router matches as Go 1.22's ServeMux: trailing slashes, path cleaning, HEAD

- Kind: fix
- Commit: this commit
- Found by: an owner tester (via the lead, 2026-11-10): `GET /healthz` also answered `/healthz/` and `/healthz///`, and HEAD on a GET route was a 405
- Go reference: net/http ServeMux (go1.26.1, checked with httptest on linux/arm64)
- Test: internal/stdtest corpus http, "Router matches as Go 1.22's ServeMux does" (10 pattern sets x 4 methods x 39 targets from Go's ServeMux)
- Timing: none (a route table of a few entries; the pick is one pass as before)
- Shipped in: not yet released
- Breaking: a program that relied on the slash leniency. `GET /x` no longer matches `/x/` (404); a pattern ending in `/` (`/dir/`) is now a subtree route (matches everything below it and redirects `/dir` to `/dir/`); `/f/{p...}` no longer matches `/f` (it redirects to `/f/`); `{name}` no longer matches an empty segment; a path with `//`, `.` or `..` is answered with a 307 to the cleaned path. Migration: register the slash-free pattern for the exact path and a `/dir/` pattern (or `{p...}`) for a tree; use `{$}` for "the root only".

`Router` now follows Go's matching rules: the request path is cleaned (307 to the cleaned path, query kept, a trailing slash kept); a path with no exact match whose slash form matches a subtree or rest route exactly is a 307 to the slash form; patterns ending in `/` are subtrees and `{$}` is the exact slash path; a `GET` route also takes `HEAD`; a 405's `Allow` is sorted, lists `HEAD` after `GET`, and also counts the routes of the path with a trailing slash. Go 1.26's redirects are 307 (Go 1.22 answered 301). Documented in spec/std.md 4.1 together with two behaviors that already matched Go: `req.json()` does not check Content-Type, and a duplicate JSON key takes the last value.

## 2026-11-09: fix: http.redirect's body ends with two newlines, as Go's does

- Kind: fix
- Commit: this commit
- Found by: Xo Lang 3 (the polarbearblog port's byte for byte diff against the Go app, a GET redirect)
- Go reference: net/http Redirect: `fmt.Fprintln(w, body)` with a body that already ends in "\n" (go1.26.1, checked with httptest)
- Test: std/native/http_test.xo "redirect" case (Found</a>.\n\n)
- Shipped in: not yet released

`http.redirect` for a GET wrote `<a href="URL">Found</a>.` and one newline; Go writes two. A client or test that compared the body bytes
saw the difference; headers were already equal.

## 2026-11-08: fix: under FakeNet, a client request reaches a bare Listener's accept loop

- Kind: fix
- Commit: this push
- Found by: Xo Azure 1 (aws repo docs/reports/xo-feedback.md, the test browser; lead, 2026-11-08)
- Go reference: net/http Client over net.Listen (a real socket); httptest-style servers
- Test: std/native/http_test.xo "a client request in a test reaches a bare Listener's accept loop" (was XO-F001 deadlock: every task is blocked)
- Timing: none (test world only)
- Shipped in: not yet released

In a test (FakeNet), `Client.send` and `get` waited for a router on a listener nobody served, as a real backlog does, so a request to a raw `Net.listen` accept loop deadlocked while a raw `Net.dial` worked. A listener a task accepts on (and no http.server serves) now takes the request as HTTP/1.1 over the fake TCP: `Connection: close`, the body sent whole, the response read to the end of the connection (Content-Length, chunked and close delimited bodies). Redirects, compression and streamed request bodies are not followed on this path. http.server listeners, FakeNet.handle and fail routes are unchanged.

## 2026-11-07: fix: a native server on Linux answers pipelined requests whose sender closed its side right after them

- Kind: fix
- Commit: this push
- Found by: internal/llvm TestHTTP1ParseDiff hung on linux/arm64 hosts (2026-11-07, at main and on every branch since 2026-11-06): each connection waited out its sender's 30 second deadline
- Go reference: internal/poll fd_unix.go Read (Go reads first, so it never waits here)
- Test: internal/llvm TestHTTP1HalfClose (64 half-closed connections of pipelined requests); TestHTTP1ParseDiff
- Shipped in: not yet released
- Affected: 0.43.0 (a seed, not a public release; 0.41.0, the latest public release, predates it), native backends on Linux; introduced by 1c9bc8e5f
- Known issue: 0.43.0, a native server on Linux can leave pipelined requests (or a request followed by more bytes) unanswered when the sender half-closes right after sending them

The read-skip of 2026-11-06 (the read after one that drained the socket waits for readiness first) waited forever when the requests and the sender's FIN came under one poller edge: the short read took the requests, the server answered the ones it had buffered, and the end of stream it left had no new edge to announce it. The poller now keeps a hangup mark per descriptor (EPOLLRDHUP, EPOLLHUP, EPOLLERR), and a read after a draining one does not wait once the peer has closed.

## 2026-11-07: fix: a FakeNet handler's http.stream body reaches Client.send and Client.open, and open reads it flush by flush

- Kind: fix
- Commit: this push
- Found by: aws-19: azcore's server-sent events tests: a `FakeNet.handle` handler answering `http.stream(...)` gave an empty body through both `send` and `open` (natively)
- Go reference: net/http/httptest ResponseRecorder for the whole body; an http.Response.Body that returns each flushed write for open
- Test: cmd/xo TestFakeNetStreamBody (Go backend, arm64, LLVM)
- Shipped in: not yet released

Natively, `send` now runs a `handle` handler's `http.stream` function into the body, as a served router's call already did; before, the body came back empty. On both backends `Client.open` under FakeNet now runs the handler in its own task for every request, not only one with a source body, so a streamed response reaches `read` flush by flush: a test can read one event before the handler writes the next. A request's whole body reaches the handler as its body, read whole or as a stream.

## 2026-11-06: fix: escaped_path escapes a path written with a space on the Go backend

- Kind: fix
- Commit: this push
- Found by: aws-19 (azblob: 4 of 27 tests failed on `--backend=go` for a blob name with a space)
- Go reference: net/url URL.setPath and URL.EscapedPath (RawPath used only while validEncoded) (go1.26.1)
- Test: internal/llvm/testdata/golden/http_escaped_path (every backend, Go parity)

On the Go backend, `http.new_request("GET", "http://h/x/y z.txt").escaped_path()`
returned `/x/y z.txt`: the request kept Go's RawPath, the path as
written, even when it is not a valid encoding. It now keeps RawPath only
when Go's EscapedPath would use it, so `escaped_path()` is `/x/y%20z.txt`,
as on the native backends; a valid escape the decoded path loses
(`a%2Fb`) is still kept. The client already sent the escaped path.

## 2026-11-06: feature: http.status_text, net/http's StatusText

- Kind: feature
- Commit: this push
- Found by: aws-19: azcore carries a copy of net/http's StatusText table because std/http has no public one
- Go reference: net/http StatusText (status.go go1.26.1)
- Test: testdata/corpus/http "http.status_text is Go's http.StatusText" (every code from -1 to 700 against Go's table; native, Go backend)
- Shipped in: not yet released

`http.status_text(code)` is the reason phrase of a status code (`Not Found` for 404, `I'm a teapot` for 418), empty for a code Go does not name. It is the table the native server writes in the status line.

## 2026-11-06: perf: a native server on Linux skips the empty read after one that drained the socket

- Kind: perf
- Commit: this push
- Found by: /proc/PID/io syscall counts of bench/perf/http's server under loadgen on linux/arm64 host 1 (2026-11-05): native 2.0 reads and 1 sendto per keep-alive request, one read of them empty (strace and perf tracepoints are not available on host 1). Go: 2.37 reads, 1.05 writes
- Go reference: internal/poll fd_unix.go Read: Go also reads first and waits on EAGAIN; it does not skip (its netpoller is edge triggered the same way), so this goes past Go
- Test: TestGoldenRun http_* (arm64), internal/llvm TestGolden http_*, internal/selfhost TestSelfhostWasm (http_*, conc_*)
- Timing: xo bench --ab on linux/arm64 host 1, bench/perf/httpkeep (32 clients, 30,000 requests each): wall 0.993 (0.98 to 1.005), CPU 0.988 (0.985 to 1.004), within noise; max RSS 0.98, better. Not a speedup claim. read(2) calls per request (/proc/PID/io syscr, bench/perf/http's server under loadgen, 32 keep-alive workers, 3 alternating rounds of 5 s on host 1): 1.96 to 2.00 before, 1.001 to 1.003 after
- Shipped in: not yet released

A plain HTTP/1.1 read that returned fewer bytes than it asked for drained the socket, so the next read on the connection found nothing and returned EAGAIN before waiting for readiness. On Linux the read after a draining one now waits first when no readiness edge came since (the poller is edge triggered and keeps an untaken edge in the descriptor). A parked connection clears the mark, since it resumes on an edge its resumer took. A pipelined response is still sent at once (decision 0074's 2026-11-06 addendum).

## 2026-11-06: fix: a half-close, read or write no longer hits another connection that reused the fd's number

- Kind: fix
- Commit: this push
- Found by: TestGoldenTasks http_reverse_proxy_ws under the held Linux skip-read change (a 502 on a proxied WebSocket dial)
- Go reference: none (Go's net.conn holds its fd through fd.incref for each operation)
- Test: the golden http_reverse_proxy_ws under the skip-read change, a 50-round repro of its two dials (0 failures with the fix); gotchas/shutdown-of-a-reused-fd.md
- Timing: none (one lock pair per shutdown)
- Shipped in: not yet released

## 2026-11-06: perf: a header name's case insensitive compare steps 8 bytes at a time

- Kind: perf
- Commit: this push
- Found by: the SIMD survey of std's byte paths (bench/results/simd-survey-2026-11-06.md)
- Go reference: net/textproto, strings.EqualFold (go1.26.1)
- Test: std/native/llrt/scan_test.xo "fold_eq_words and case_run match a byte loop at each byte", `xo test --std-module=native/llrt/http1`
- Timing: the same loop as Str.equal_fold: bench/perf/simdscan fold_32 0.212 of main's wall on linux/arm64
- Shipped in: not yet released

std/native/llrt/http1.xo equal_fold compares 8 byte words while they are ASCII and equal with capitals lowered (scan.xo fold_eq_words).

## 2026-11-06: feature: Request.param_opt, and a second FakeNet.handle replaces the first

- Kind: feature
- Commit: this commit
- Found by: Xo Azure 1 (azure repo 4bbedcc)
- Go reference: net/http Request.PathValue returns "" for a missing name (Xo's param faults; param_opt is the Option form)
- Test: native/http "a second FakeNet.handle for the same pattern replaces the first, and param_opt answers None for a missing segment"

`req.param_opt(name) -> Str?` answers None where `req.param(name)` faults (the route has no such segment).
`FakeNet.handle` with the same method, URL prefix and path pattern as an earlier one now replaces it (last wins); before,
the first kept serving and the second was ignored silently. Go's ServeMux panics on a duplicate pattern; Xo takes last wins
because a test overrides a default handler it set up earlier, and a panic would make that impossible.

## 2026-11-06: behavior: the client sends header names as the caller stored them

- Kind: behavior
- Commit: this push
- Found by: aws-19 (Azure Storage): `x-ms-meta-project` went out as `X-Ms-Meta-Project`, so Azure stored the metadata name `Project`
- Go reference: net/http writes a Header map's keys as they are; only Header.Set and Add canonicalize
- Test: internal/llvm/testdata/golden/http_client_raw_header_names (the request head on the wire, native, LLVM and Go)
- Shipped in: not yet released

`Client.send` and `Client.open` no longer canonicalize the names of `req.headers`. `http.new_request(..., headers)` and `req.with_header` still canonicalize (Go's Header.Set); to send a non-canonical name, assign the map directly: `req with {headers: {"x-ms-meta-project": "a"}}`. The redirect rule that drops Authorization, Cookie and the like still matches names in canonical form, as Go's shouldCopyHeaderOnRedirect.

## 2026-11-06: fix: FakeNet and Router match escaped paths on their unescaped segments

- Kind: fix
- Commit: this push
- Found by: aws-19 (Azure Storage blob names with a slash, a space or a non-ASCII character)
- Go reference: net/http ServeMux (go1.22 patterns): the path is split on its escaped slashes, each segment unescaped, and a pattern's literal segments are unescaped too
- Test: std/native/http_test.xo "FakeNet matches a pattern on the escaped path's unescaped segments"
- Shipped in: not yet released

A client request's `path` is decoded, so `/obj/x%2Fy` split into two segments and matched nothing. FakeNet now splits the escaped path (`raw_path` when set) before unescaping each segment, so `{name}` binds `x/y`; a pattern written `/dir/a%20b/leaf` matches the segment `a b` (the same unescaping now applies to a Router's patterns).

## 2026-11-05: fix: a native server's answers after a stop say Connection: close

- Kind: fix
- Commit: this push
- Found by: the stop-test template (internal/llvm/testdata/golden/http_stop_keepalive): the Go backend's answer to a request in flight at a stop carried Connection: close and native's did not
- Go reference: net/http server.go: Shutdown turns keep-alives off (doKeepAlives false), so a response sets closeAfterReply and adds Connection: close
- Test: internal/llvm/testdata/golden/http_stop_keepalive (arm64, llvm, Go parity): a request in flight at the stop is answered with Connection: close
- Timing: none
- Shipped in: not yet released

A stopping native server already closed each HTTP/1.1 connection after its current response, but the response did not say so, so a client could send its next request on a connection about to close. The response now has Connection: close (and an HTTP/1.0 keep-alive request's response no longer says keep-alive), as net/http's after Shutdown.

## 2026-11-05: fix: a native server stops when a kept-alive connection answered a request just before the stop

- Kind: fix
- Commit: this push
- Found by: the stability program's soak (decision 0520 phase 1): stability/notes did not exit within 20 s of SIGTERM on 5 of 8 two-minute runs; a task dump showed serve waiting with no connection tasks
- Go reference: net/http Server.Shutdown (closes idle connections, then polls until every connection is idle or closed)
- Test: internal/llvm/testdata/golden/http_stop_keepalive (arm64, llvm): four kept-alive connections, a request each, a stop; serve returns before the 2 s grace period and each connection is closed
- Timing: none
- Shipped in: not yet released (the bug: 0.36.0 to 0.40.0; 0.35.0 did not park idle connections)

A kept-alive HTTP/1.1 connection that answered a request waits up to 20 ms on its task before it parks idle (decision 0449). A stop in those 20 ms found it busy and left it open, and the parked-connection resumer, seeing nothing parked, ended; the connection then parked with no resumer and was never closed, so `serve` waited for it until the grace period canceled it, or for ever with none (SIGTERM never stopped such a server: 10 of 10 runs of a one-request repro on 0.36.0, 0.39.0 and 0.40.0). A connection now checks for a stop under the resumer's lock before it parks, and closes instead (gotchas/park-after-stop-check-then-act.md).

## 2026-11-05: perf: a pass-through connection reads into a 32 KiB block, not a 64 KiB one

- Kind: perf
- Commit: this push
- Found by: decision 0506 (bench/results/size-class-waste-2026-11-04.md: a Bytes of n bytes takes n + 24 of a block, so a power of two buffer fell into the class twice its size)
- Go reference: none (Go's size classes are about four per doubling, so its 16 and 32 KiB buffers waste about 1%)
- Test: internal/llvm/testdata/golden/http_reverse_proxy_ws and http_reverse_proxy (arm64, llvm)
- Timing: none (memory: half the block per pass-through direction)
- Shipped in: not yet released

The pass-through (a proxied upgrade or CONNECT) read buffer is 32,736 bytes, which fills the 32 KiB size class; 32,768 took the 64 KiB one.

## 2026-11-05: feature: Request.with_expect_continue sends the head, waits for the 100, then sends the body

- Kind: feature
- Commit: this commit
- Found by: aws-19 (S3 PutObject over 2 MB needs Expect: 100-continue)
- Go reference: net/http Transport.ExpectContinueTimeout, transfer.go (expectContinueReader), persistConn.writeLoop
- Test: internal/llvm/testdata/golden/http_expect_continue (100 then 200, a 401 before any 100 with no body sent, no answer until the timeout, a 103 and a 100; the Go backend, native and LLVM print the same)

`with_expect_continue(timeout = 1s)` sets `Expect: 100-continue` and the wait. The client sends the head alone, then the body after a `100 Continue` or when the timeout passes; a final response first is returned and the body is withheld (the connection closes, as Go does); other 1xx are skipped. Client.send over HTTP/1.1 only: an HTTP/2 request, Client.open and a request without a body send as before. A with_body_reader body is not read until the 100 (or the timeout), and never after a final response. A request that sets the Expect header by hand with with_header still sends its body at once.

## 2026-11-05: fix: an h2c server installed by two threads at once no longer frees the losing table at a wrong address

- Kind: fix
- Commit: (this commit)
- Found by: reading the inlined code of the 2026-11-05 darwin race stress report in srvh2c.table
- Go reference: none (the native runtime's own records)
- Test: none deterministic (the losing side of a race between two first installs); libcmem.xo heap_release's prefix check ends the program if it runs
- Affected: 0.36.0 to 0.39.0, native and LLVM backends: srvh2c.table released its rt.heap_large block at the result instead of the prefix (result minus 8) when another thread published the table first (gotchas/heap-large-prefix-not-malloc-address.md)
- Shipped in: not yet released

## 2026-11-05: security: a native server's response trailers no longer corrupt the runtime's heap

- Kind: security
- Commit: cbe600955
- Found by: the 2026-11-05 race stress (http_h2_config, http_trailers and http_server_limits stopped on TSan's allocator CHECK under `--race`, 24 of 24 runs)
- Go reference: none (the native runtime's own records)
- Test: TestGoldenRun http_trailers, http_h2_config, http_server_limits, which now fail without the fix (libcmem.xo heap_release's prefix check)
- Affected: 0.36.0 to 0.39.0, native and LLVM backends (not the Go backend); introduced by e0444461a (trailers, decision 0433) and 4d83e777b (HTTP/2 settings, decision 0434), 2026-10-30
- Shipped in: not yet released

A server's runtime freed three of its blocks 8 bytes past their start (gotchas/heap-large-prefix-not-malloc-address.md). The free read a stale word as the block's size class, so it could put an offset block on a free list (two later allocations then share memory), write past the thread cache's class table, or unmap the wrong range.

- Remote trigger: a client can trigger it. Every response whose handler calls `BodyWriter.set_trailer` (a streaming handler's trailers, HTTP/1.1 or HTTP/2) freed its trailer block this way when the response's sink was freed, and again for each trailer after the first. A client only has to request such an endpoint; it cannot choose the stale word.
- Settings block: a server built with HTTP/2 settings (`Server.with_h2_config`) freed its settings block the same way once, when the server closed. This is not client-driven.
- Workaround on affected versions: do not set response trailers from native handlers. The settings block costs one bad free at shutdown.

`--race` builds take every block from the C library's malloc, so the same frees made TSan's malloc return misaligned blocks. They are now released at the prefix. `rt.heap_release` of an address that is not 16 byte aligned now ends the program (std/changes/prelude.md).

## 2026-11-04: fix: Client.open of a piped request is full duplex under the fake net

- Kind: fix
- Commit: this push
- Found by: aws-19's issue 9 (a full duplex http.pipe test deadlocked under `xo test`; it passed with `--real`)
- Go reference: net/http's transport sends the body while it reads the response; Go's httptest servers are real
- Test: test_http_fake_duplex (native `xo test` and the Go backend: duplex echo, a client that closes early, a body read to its end first)
- Shipped in: not yet released

Under FakeNet (`os.net.listen` in memory listeners), `Client.open` read the whole request body (`src_whole`) before the handler ran and returned the whole response, so a test whose body writer waits for the response deadlocked. A request with a body source now runs the handler in a task with the source as its request body; the head and a streamed response's writes come back through channels, so the answer to each piece is readable while the pipe stays open. Requests without a body source and FakeNet `handle` handlers are unchanged. On the Go backend `http.pipe` made in a test world is now scheduler visible (its reads and writes wait on a channel instead of a blocking io.Pipe call, which the test scheduler reported as a deadlock), so the exchange stays deterministic under `--seed` and replay.


## 2026-11-04: fix: a request to an IPv6 literal host keeps the brackets in its URL text

- Kind: fix
- Commit: this push
- Found by: aws-19's full duplex repro under `xo test --real` (Url.host holds "::1" without brackets; the client rebuilt `http://::1:45517/echo` and refused it: invalid port)
- Go reference: net/url's URL.String brackets an IPv6 host
- Test: golden http_ipv6_url (every backend; a server on [::1], Client.get of its own address)
- Shipped in: not yet released

`request_url_string` and `url_string_path` (native) and std/rt `urlStringPath` (Go backend) wrote the host as stored. A host containing a colon and no leading bracket is now written in brackets, so `Client.get("http://[::1]:PORT/...")` reaches a listener on `[::1]` instead of failing with `invalid URL`.


## 2026-11-04: security: an HTTP/2 server's header list limit follows with_max_header_bytes

- Kind: security
- Commit: this push
- Found by: an H2Config differential against Go's net/http for the owner's v0.38.1 "not tested yet" list (Xo Lang 2, a raw frame probe on linux/arm64)
- Go reference: net/http's http2 serverConn.maxHeaderListSize (MaxHeaderBytes plus 10 fields of 32 bytes) for SETTINGS_MAX_HEADER_LIST_SIZE, the header block budget and the HPACK string limit
- Test: golden http_h2_max_header_bytes (every backend)
- Shipped in: not yet released

The native HTTP/2 server advertised and enforced a header list of 1,048,896 bytes whatever `with_max_header_bytes` said, so a server limited to 8 KB of headers on HTTP/1.1 took 1 MB per request on HTTP/2. It now uses `with_max_header_bytes` plus 320, as Go: a request whose fields add up past it gets 431, and a single field longer than it ends the connection with GOAWAY COMPRESSION_ERROR. A server with no `with_max_header_bytes` keeps 1,048,896.

## 2026-11-04: fix: the Go backend's "absolute URL required" message keeps a hostless URL as written

- Kind: fix
- Commit: this push
- Found by: full tier 46 (TestGoldenGoParity/http_client): the raw path change (dec3975c9) made the Go backend print `not%20a%20url`, the native backends and want.txt `not a url`
- Go reference: none (Xo's own message)
- Test: TestGoldenGoParity http_client, http_raw_path, http_server_request
- Shipped in: not yet released

requestURLString wrote a URL with no host through EscapedPath; it now
writes the path as given, as the native backends do.

## 2026-11-04: fix: a server finishes a streamed request body under its lock, so a reverse proxy's body sender no longer races the connection

- Kind: fix
- Commit: this push
- Found by: Xo Lang 2's ThreadSanitizer rounds of TestGoldenTasks (2026-11-04): http_reverse_proxy_retry, XO_THREADS=2, a data race of http1.body_next (the proxy's full duplex sender reading the request body, decision 0433) against serve_h1's body_finish closure
- Cause: stream_finish copied the body's finish function out under a read lock and ran it unlocked, while BodyReader.read runs body_next under the body's lock: the server could finish (and move the connection on to its next request) while a read on another task was still in body_next
- Go reference: net/http transfer.go body.Close takes body.mu, the lock Read holds, so a close waits for an in-flight read; a read after it is "http: invalid Read on closed Body"
- Fix: stream_finish runs finish under the body's lock, then drops the body's reader; a later read gets net/http's closed body error (never the next request's bytes, never a silent end that would cut a proxied upload short)
- Tests: TestGoldenRun http_reverse_proxy*, http_stream*, http_duplex*, http_trailers, http_h2c*, http_server*, http_pipe and others (21); ThreadSanitizer rounds of http_reverse_proxy_retry
- Severity (2026-11-05, golden http_proxy_body_next_race): a reverse proxy forwarded the next pipelined request's bytes upstream as part of another client's upload in 17 of 27 runs before the fix on linux/arm64 (plain builds at 2 and 8 threads too, not only --race), and left second requests unanswered in 20; 0 of 27 on main. Present in v0.36.0 to v0.38.1.

## 2026-11-04: fix: the client sends a request's path as written (RawPath), and http://host/ reaches a listener on host:80

- Kind: fix
- Commit: this push
- Found by: aws-19 (2026-11-04, docs/reports/xo-issues.md entry 2): `new_request` kept only the decoded path and the client escaped it again, so `/bucket/a%20b%2Bc` went out as `/bucket/a%20b+c` (a SigV4 signature over the first fails on the second), and `%2F` became `/`
- Cause: url_parts returned the decoded path only; Request.raw_path was set by the server side alone
- Go reference: net/url URL.setPath (RawPath kept when escaping Path gives something else) and URL.EscapedPath (RawPath returned while validEncoded and it unescapes to Path), which Client.Do writes as the request target
- Test: golden http_raw_path (arm64, LLVM, Go backend; want.txt is Go's own output through net/http for the ten paths: %2B, %2F, %2f, %20, +, UTF-8 escapes, `//`, `!*'()`, %25, %7E, a raw space); http_server_request's want.txt follows Go (`/esc/a%20b%2B`); golden test_http_default_port (`xo test`, both backends)
- Timing: none (a path kept as a string; the default form still goes through escape_path)
- Shipped in: not yet released

`new_request` keeps Go's RawPath (url_parts' seventh element, "" when the
default escaping of the path gives the text as written), and the client
sends `escaped_path()`: the path as written while it is a valid encoding
of the decoded one, else the decoded path escaped. Request.escaped_path
on a server was already so.

The in memory network of a test (and the Go backend's fakeNet) looked a
listener up by host and the URL's explicit port only, so
`os.net.listen("host:80")` was not reached by `http://host/`; it now
uses 80 (443 for https) when the URL has no port, as a real dial does.
The real client already did.

## 2026-11-04: fix: full duplex over HTTP/2 on TLS (native client)

- Kind: fix
- Commit: this push
- Found by: the owner's v0.36.0 evaluation (b24): an HTTP/2 over TLS request whose body is an http.pipe got its head, but the server saw no more of the body until it ended, so a full duplex exchange (decision 0433) timed out on its first read; HTTP/1.1, h2c, the Go backend and Go's client were fine
- Cause: the h2 pump polls a duplex body between reads with a 10 ms deadline (and the PING keepalive uses one too) set by hclient.put_deadline, which set only the socket's deadline; a TLS connection's reads wait on tlsio's own, so the read waited for the request's deadline instead
- Go reference: net/http h2_bundle.go clientStream.writeRequestBody (the body is written as it is read, independent of the response's reads)
- Test: golden http_duplex_h2tls (arm64 and LLVM): three ping-pong exchanges over HTTP/2 by ALPN on TLS, the second on the same connection, the third with a PING keepalive configured; origin/main's std timed out after the first echo on both
- Timing: none (a missing wakeup, no hot path changed)
- Shipped in: not yet released

## 2026-11-03: fix: the client pools a connection after a request whose body came from a source

- Kind: fix
- Commit: this push
- Found by: Xo Lang 1 (2026-11-03): a streamed request with a body source ended through hclient.end_shared, which always closed the connection
- Go reference: net/http transport.go persistConn.readLoop (a kept alive response read to its end and `pc.wroteRequest()`)
- Test: golden http_client_pool_body (arm64, LLVM, Go parity): six POSTs with body sources (Client.open chunked and with a Content-Length, Client.send) and two GETs on one connection, where the native client dialed four
- Timing: bench/results/http-client-pool-body-2026-11-03.md: 2000 keep-alive POSTs with body sources through Client.open, 0.199 of the wall time (0.194 to 0.225) and 0.124 of the CPU time on linux/arm64; Client.send within noise (it already pooled)
- Shipped in: not yet released

A request whose body came from a source (Request.with_body_reader) sent
through Client.open went full duplex (decision 0433) and its connection
was closed at the response's end, since the sender task might still be
writing. The sender now marks the body sent in full after its last
write, and the connection goes back to the pool when the response kept
it alive, was read to its end, and the body was marked sent, as Go's
Transport does. Since a server answers once the body's last byte has
arrived, the reader may finish first; it waits up to 50 ms for the mark
(net/http's maxWriteWaitBeforeConnReuse) and closes the connection if
the body is still not sent.

## 2026-11-03: fix: the proxy's tunnel keeps the target connection until its client-to-target copy ends

- Kind: fix
- Commit: this commit
- Found by: the Lead's review of the entry below (it avoided the path instead of fixing the lifetime)
- Go reference: net/http/httputil reverseproxy.go handleUpgradeResponse
- Test: golden http_reverse_proxy_ws (now an upgrade without a body source) as a wasip2 command and on arm64, LLVM and Go parity
- Timing: none

tunnel marks its client stream shared, so when the target side ends the
stream closes only the connection's descriptor and the connection is
freed with the client-to-target task's reference. A proxied upgrade
goes without a body source again, like any request without a body.

## 2026-11-03: fix: http.reverse_proxy no longer writes to a freed connection after a proxied upgrade ends

- Kind: fix
- Commit: this commit
- Found by: the Lead's wasip2 command run: http_reverse_proxy_ws trapped 5 of 5 ("unknown handle index" in wasi_sock_write) after the previous entry's fix
- Go reference: net/http/httputil reverseproxy.go handleUpgradeResponse (the backend connection lives until both copies end)
- Test: golden http_reverse_proxy_ws as a wasip2 command (internal/selfhost TestWasmCommandGoldens), on arm64, LLVM and Go parity
- Timing: none

The previous fix sent a request without a body source when it had no
body, which included a WebSocket upgrade. Without a source the client
made no full duplex exchange, so when the tunnel's target side ended,
the connection was freed while the tunnel's client-to-target task still
wrote on it. An upgrade keeps its source again.

## 2026-11-03: fix: http.reverse_proxy sends a request without a body without one, so a GET is retried on a fresh connection

- Kind: fix
- Commit: this commit
- Found by: the http_reverse_proxy_ws golden's flake (Lead's queue, 2026-11-03): under the full arm64 golden load 1 to 3 runs in 200 failed ("dial tcp ...: connection refused", `protocol error: Get ".../bye": EOF`, or a bad handshake with no proxy log)
- Go reference: net/http/httputil reverseproxy.go (`if req.ContentLength == 0 { outreq.Body = nil }`), net/http transport.go shouldRetryRequest and Request.isReplayable
- Test: golden http_reverse_proxy_retry (arm64, LLVM, Go parity): a target that closes a kept connection on its next request is retried on a new one, a POST's body is still forwarded, a bodiless request goes without a body; http_reverse_proxy_ws 50 and 100 times and an instrumented copy 800 times under the full arm64 golden load on the second linux/arm64 host, no failure
- Timing: none

The proxy handed every incoming request's body reader to its client,
so even a GET without a body went to the target as `Transfer-Encoding:
chunked` with an empty chunk, and, having a body source, was not
replayable: when the pooled connection it took had been closed by the
target, the client did not send it again on a new connection (decision
0303's rule, which Go's Transport has) and the proxy answered 502. A
request the server read no body for (HTTP/1.1 Content-Length 0 or
neither it nor chunked, net/http's ContentLength 0) now goes on with no
body, as httputil sets `outreq.Body = nil`; the Go backend's proxy
(std/rt http_proxy.go) does the same with net/http's NoBody. Requests
with a body are unchanged (not replayable, as in Go).

## 2026-11-03: feature: http.Client reuses connections in a wasip2/wasm command

- Kind: feature
- Commit: this commit
- Found by: decision 0447 R2g
- Go reference: none
- Test: golden http_client_keepalive as a wasip2/wasm command (TestWasmCommandGoldens)
- Timing: none

http.Client in a wasip2/wasm command keeps idle HTTP/1.1 and HTTP/2
connections and reuses them, as natively (up to 100 idle, 2 per host for
HTTP/1.1, 90 s), instead of dialing (and, for https, a TLS handshake) for
every request.

## 2026-11-03: feature: HTTP/2 server in a wasip2/wasm command

- Kind: feature
- Commit: this commit
- Found by: decision 0447 R2f
- Go reference: none
- Test: goldens http_h2c, http_h2c_sniff, http_trailers, http_duplex, http_h2_config, http_conn_fault as wasip2/wasm commands (TestWasmCommandGoldens)
- Timing: none

http.Server serves HTTP/2 in a wasip2/wasm command: h2c (with_protocols
UnencryptedHttp2) and over TLS when ALPN chooses h2, with streamed
bodies and trailers. http.Client in a command speaks HTTP/2 too (ALPN h2
over https, prior knowledge with UnencryptedHttp2), one connection per
request (no connection pool on wasm).

## 2026-11-03: feature: https in a wasip2/wasm command

- Kind: feature
- Commit: this commit
- Found by: decision 0447 R2d, R2e
- Go reference: none
- Test: goldens http_tls, http_tls_keys, http_tls_state, tls_client, tls_coalesced_finish, tls_deadline, tls_mtls, tls_peer_certs, websocket_tls, websocket_tls_deadline as wasip2/wasm commands (TestWasmCommandGoldens)
- Timing: none

http.Server.with_tls and with_client_auth serve TLS in a wasip2/wasm
command, and http.Client does https there (with_roots and with_cert
included), over wasi:sockets with the native TLS code; HTTP/1.1 only (no
HTTP/2 on wasm yet). There are no system roots on wasm: pass roots with
with_roots. A wasi:http component still refuses with_roots and with_cert
(its host does TLS).

## 2026-11-03: feature: full duplex http.Client requests in a wasip2/wasm command

- Kind: feature
- Commit: this commit
- Found by: decision 0447 R2c
- Go reference: none
- Test: goldens http_pipe, http_reverse_proxy, http_reverse_proxy_ws
- Timing: none

A streamed request body in a wasip2/wasm command is sent from a task while
the response is read, as natively (it was sent whole first): a wasm server
record now has a detached task scope (rt.wasi_scope_new), which holds the
sender, and closing the record cancels and waits for it. A request's
remote_addr is now the peer's address in a command too (it was empty):
wasi:sockets' tcp-socket.remote-address (rt.wasi_sock_peer).

## 2026-11-03: feature: http.Client in a wasip2/wasm command

- Kind: feature
- Commit: this commit
- Found by: decision 0447 R2b
- Go reference: none
- Test: goldens http_client, http_client_body_reader, http_client_policy, http_client_stream, http_fault, http_form, http_gzip, http_gzip_responses, http_server, http_server_request, multipart_basic, http_client_responses, http_stream, websocket, websocket_deadline on wasip2/wasm commands (TestWasmCommandGoldens) and natively
- Timing: none

A wasip2/wasm command's http.Client is the native client over wasi:sockets
(hclient's wasm arms), streamed request and response bodies included; a
wasi:http component's client is unchanged. https and HTTP/2 return an error
saying they are not on wasm yet, each request dials (no pool), and a streamed
request body is sent before the response is read (no full duplex yet).

## 2026-11-03: feature: http.Server in a wasip2/wasm command

- Kind: feature
- Commit: this commit
- Found by: decision 0447 R2a (lead-approved 2026-11-03)
- Go reference: none
- Test: goldens http_wire, http_multipart_stream, http_stream_body on wasip2/wasm commands (TestWasmCommandGoldens) and natively
- Timing: none

A wasip2/wasm command (a program that does not call http.serve_component) can
serve HTTP/1.1 with http.Server over wasi:sockets: the native server's code runs
unchanged (parsing, headers, response writing, error texts), and only its
connection I/O and runtime records have wasm arms (decision 0447 "http.Server in
a command"). Not yet on wasm: HTTP/2, TLS, the peer address (remote_ip is
empty), idle connection parking, half-close.

## 2026-11-03: perf: parse_set_cookie and Expires dates no longer lower case copies

- Kind: perf
- Commit: this commit
- Found by: bench/perf/cookie setcookie 1.52 of Go's wall; profile: cookie_date 36%, unicode.case_append 14%
- Go reference: net/http cookie.go (go1.26.1)
- Test: bench/perf/cookie (twincheck), `xo test --std-module=native/http`, internal/stdtest http corpus

Attribute names, SameSite values, the weekday and the month compare with `equal_fold` against constant
names (the values are ASCII there, so the result is the lower cased compare's) instead of allocating a
lower cased copy each time; the weekday and month lists are consts. Xo / Go wall of setcookie: 1.52 to 1.02 (host 1, 15 rounds).

## 2026-11-02: fix: an HTTP/2 request's trailers were copied from freed memory

- Kind: fix
- Commit: this commit
- Found by: Lang 1's XO0915 lint draft (xo vet --cost, a raw address used after its value was released), after the 2026-11-02 race stress found the class in std
- Go reference: none
- Test: cmd/xo TestVetCostStd with XO0915 (the lint's own push; it reports these lines without the fix)
- Timing: none
- Shipped in: every release with HTTP/2 request trailers, through v0.35.0

A native HTTP/2 server joined each request trailer into a line and copied
it with `put(..., raw.data(line), line.len())`, the line's last use, so it
was released before the copy (gotchas/raw-address-outlives-bytes.md). The
handler saw the right trailers while nothing reused the block; the line
now stays alive past the copy, as does the Content-Length value parsed
the same way (shared with the header list, so only its count dropped).

## 2026-11-02: fix: a chunked request body was copied from freed memory

- Kind: fix
- Commit: this commit
- Found by: Lang 1's race stress (http_wire and http_client_body_reader built with --race on linux/arm64: a heap-use-after-free in http1.x_put)
- Go reference: none
- Test: internal/llvm TestRaceStdNoUseAfterFree/http_wire (a --race build reports the use after free before the fix)
- Timing: none
- Shipped in: v0.12.0 (bedead10b, http1.xo) through v0.35.0

A native HTTP/1.1 server decoded a chunked request body into a string and
appended it to the request's body buffer with
`x_put(..., raw.data(c.body), c.body.len())`; the string's last use was in
those arguments, so it was released before the copy
(gotchas/raw-address-outlives-bytes.md). The handler saw the right body
as long as nothing reused the block in between; a --race build reported
it on every chunked request. The string now stays alive past the copy.

## 2026-11-02: fix: an HTTP/2 response's content-length was copied from freed memory

- Kind: fix
- Commit: this commit
- Found by: Lang 1's race stress (every golden that serves HTTP/2 built with --race on linux/arm64: a heap-use-after-free in h2w.field, http_h2c_sniff, http_h2c, http_conn_fault, the tls goldens)
- Go reference: none
- Test: internal/llvm TestRaceStdNoUseAfterFree/http_h2c_sniff (a --race build reports the use after free before the fix)
- Timing: none
- Shipped in: v0.12.0 (b8cc0fe48, h2w.xo) through v0.35.0

A native HTTP/2 response whose handler set no Content-Length got one
from its body's length, formatted into a string whose last use was in
the arguments of the call that copied it (`field(..., raw.data(cl),
cl.len())`), so the string was released before the copy
(gotchas/raw-address-outlives-bytes.md). The copy read the right bytes
as long as nothing reused the block in between, which is why no output
showed it; a --race build, whose heap is the C library's, reported it on
every such response. The string now stays alive past the copy.

## 2026-11-02: perf: a native Response no longer carries the wasm stream's field (decision 0447)

- Kind: perf
- Commit: this commit
- Found by: Xo Lang 3 (the /alloc drop at d71e1b442), Xo Lang 4 and Xo Lang 2 (measured at two data layouts)
- Go reference: none
- Test: native/http's tests, the http goldens (internal/arm64 TestGoldenRun), the wasm component tests (internal/selfhost TestWasmComponent*); bench/perf/jitter /alloc on the linux/arm64 host
- Timing: bench/perf/jitter /alloc on the first linux/arm64 host, one job (l4pts13, 3 rounds): req/s 146,450 against main's 131,181 at 32 connections (1.116) and 148,761 against 133,049 at 256 (1.118), CPU a request 0.891 and 0.894; the experiment that removed the field measured the same (143,480 and 149,392)

decision 0447 gave every Response a hidden `ws: rt.Any?` for a wasm
`http.stream`'s function; a native server paid for the word on every
response. The function now lives in the `stream` field, which on native
holds the stream's number (as an Any of Int, made only for a streamed
response).

## 2026-11-02: perf: a slow keep-alive connection stops lingering before it parks (decision 0449)

- Kind: perf
- Commit: this commit
- Found by: Xo Lang 2's memory review of the 20 ms linger
- Go reference: none
- Test: Xo Lang 2's linger-mem runs (think time 10 and 30 ms at 2,000 and 10,000 connections, a 40,000 connection burst) and bench/perf/jitter /alloc on the linux/arm64 host
- Timing: 30 ms think time at 2,000 connections: RssAnon 70 to 71 MB to 56 to 63 MB, req/s 64k to 52 to 56k; busy connections unchanged (178k req/s); /alloc req/s 1.072 at 32 connections and 1.037 at 256 against main in the same job, CPU a request 0.965 and 0.961 (bench/perf/jitter, first linux/arm64 host, 3 rounds, 2026-11-02, both on main with a1 P, 25d23d18e, since reverted)

A connection whose 20 ms linger timed out parks at once on its later
idles, until it comes back within 20 ms of its last park, so slow
keep-alive traffic no longer holds a stack for 20 ms of every gap.

## 2026-11-02: fix: an HTTP/2 request whose trailers arrive late no longer hangs its streaming handler

- Kind: fix
- Commit: this commit
- Found by: Xo Lang 1, http_trailers under load (1 run in about 1,900, 2026-11-02)
- Go reference: net/http's http2 server (processTrailerHeaders ends the body and wakes its reader)
- Test: internal/llvm TestH2Diff's raw "late trailers" case (HEADERS and DATA, a 300 ms pause, then the trailers): the native server never answered before this fix
- Timing: none

A trailing HEADERS frame that ended a request's stream marked the body
done but did not wake a `handle_stream` handler already waiting for more
of it (a DATA frame's END_STREAM did), so a request whose trailers came
in a later read than its last DATA hung until the client gave up. The
code is the same in v0.35.0, where a client sending HTTP/2 request
trailers (a gRPC client, for one) to a `handle_stream` route could hit
it.

## 2026-11-02: perf: an idle HTTP/1.1 connection parks only after 20 ms without a request (decision 0449)

- Kind: perf
- Commit: this commit
- Found by: xo-lang-4, the /alloc regression bisect for 0.36 (Lead, 2026-11-02)
- Go reference: none (net/http keeps a goroutine per connection and never parks)
- Test: bench/perf/jitter /alloc on the linux/arm64 host (alloc-points, exclusive, 3 rounds) and the idle connection tests (bench/perf/idleconn at 2,000 and 40,000 connections)
- Timing: /alloc req/s against v0.35.0, c32 0.775 to 1.023, c256 0.651 to 1.027; CPU a request 1.327 to 0.972 and 1.536 to 0.973 (linux/arm64, 2026-11-02)

A plain HTTP/1.1 keep-alive connection decided to park from the gap since
its last response (2 ms). Under load on Linux, readiness reaches a
connection one poll later, so busy connections looked idle and parked on
most requests (57% at 32 connections, 91% at 256), each park and resume
costing a closure, the server's parked list and a task. Now the
connection, after its peek finds no bytes, waits on its own stack with a
20 ms timer and parks only when nothing came. Idle connections still
park, 20 ms later. TLS and HTTP/2 connections are unchanged.

## 2026-11-02: feature: handle_stream and trailers in a wasi:http component (decision 0447)

- Kind: feature
- Commit: this commit
- Found by: xo-lang-4, decision 0447's next stage (owner, 2026-11-02)
- Go reference: net/http's Request.Body and Request.Trailer, and the TrailerPrefix response header
- Test: internal/selfhost TestWasmComponentHTTP (the stub host: a body in pieces, a declared and an undeclared trailer, a streamed response in two writes with a trailer and a forbidden one) and TestWasmComponentServe (wasmtime serve: 100,000 bytes in several reads, a body in three pieces 50 ms apart read as they arrive, a request trailer, a response trailer, a 1 MiB streamed response, a route that answers after one read)
- Timing: none (the host holds the connection)

On `--targets=wasip2/wasm`, a `handle_stream` route's `BodyReader` reads the
request body from the host's input-stream as it arrives, in place of the whole
body read first, and `BodyReader.trailers()` has the trailers the request's
`Trailer` field declared (`incoming-body.finish`), as the native server keeps
them. A route that answers without reading to the end leaves the rest to the
runtime. An `http.stream` response goes to the host as it is written: its
head with the first write or flush (a missing Content-Type detected from
those bytes, as net/http does), its body through the output-stream, then
`BodyWriter.set_trailer`'s trailers through `outgoing-body.finish`, names a
trailer may not carry dropped (a host may send only declared trailers, and only to a
client that sent `TE: trailers`, as wasmtime serve does). In process (`Router.call`) the stream is
collected as before, its trailers as Go TrailerPrefix headers. A client's
request trailers still fail.

## 2026-11-02: feature: http.Client in a wasi:http component (decision 0447)

- Kind: feature
- Commit: this commit
- Found by: xo-lang-4, decision 0447's next stage (owner, 2026-11-01)
- Go reference: none (Go has no wasi:http client in net/http)
- Test: internal/selfhost TestWasmComponentClient (wasmtime serve against a Go server)
- Timing: none (the host holds the connection; no native comparison)

On `--targets=wasip2/wasm`, `Client.send` and `Client.open` go through
`wasi:http/outgoing-handler`, with the same redirects, Net.only checks,
Authorization stripping and gzip as native. Limits of this stage: a request
blocks the instance while it runs; request and response are held whole, so `open`
reads its response before it returns and a piped body is read before it is sent;
each timeout is the host's per-phase one, not one deadline across redirects;
request trailers fail; `with_roots` and a client with `with_cert` fail, since the
host does TLS. A component that does not reach the client imports nothing new.

## 2026-11-01: fix: an HTTP/2 connection whose idle park was refused re-reads before it waits (decision 0449 stage 1c)

- Kind: fix
- Commit: this commit
- Found by: TestH2Diff (a raw case answered nothing for 30 s under load, native "open" where Go answers)
- Go reference: none (net/http's http2 server blocks in a goroutine and has no park)
- Test: internal/llvm TestH2Diff, 3 rounds of 4 concurrent runs on the Mac: 12 of 12 clean (about 39 to 41 s each), where the default failed about 1 in 4 and ran 79 s once; XO_THREADS=1 and parking off were clean
- Timing: none

hconn.park_ready clears the socket's read readiness and peeks; bytes the peek found refuse the park, but no edge announces them any more, and the h2 loop waited at once, so the connection sat silent until a deadline. The loop now reads once more after a refused park.

## 2026-11-01: feature: http.serve_component builds a whole wasi:http component, with no other tools (decision 0447)

- Kind: feature
- Commit: this commit
- Found by: xo-lang-4, decision 0447, the stage the owner accepted 2026-11-01
- Go reference: none (Go's wasip2 handlers come from componentize-go or TinyGo with ydnar/wasi-http-go)
- Test: internal/selfhost TestWasmComponentGoldens (18 native goldens answered the same under `wasmtime serve`), TestWasmComponentTargets, TestWasmComponentServe (testdata/wasm_http_serve under `wasmtime serve`, after `wasm-tools validate`; skips where they are not installed), TestWasmComponentHTTP (the core module under a stub host in Node)
- Timing: hello program under `wasmtime serve`, linux/arm64, 32 connections, 3 rounds, median: Xo 83,339 req/s, 281,733 bytes; Rust 89,794 req/s, 79,127 bytes; TinyGo 29,114 req/s, 2,910,541 bytes (ADR 0447)

`xo build --targets=wasip2/wasm` of a program calling `http.serve_component`
writes the component itself (XO1514 on wasip1/wasm, XO1515 for files, processes
or sockets, XO1516 with no router): wasm-tools and the preview 1 adapter are gone
from the path, and `wasmtime serve` takes the output as it is, with only the
wasi:http/proxy world. The runtime's system calls use WASI 0.2 in place of
preview 1: stdout, stderr, clocks and random work; arguments and the
environment are empty; a read of stdin faults. A request now reaches the router
as the native server's does (escaped path, repeated fields, Host), the response
keeps repeated fields and sniffs a missing Content-Type as the server does, and
`http.stream` works, going out whole. A route that faults ends the
request with an error from the host and the next request gets a new instance.

## 2026-11-01: fix: a parked idle connection answers its next request on Windows (decision 0449)

- Kind: fix
- Commit: this commit
- Found by: the Lead's tier, windows/amd64 sample at 28a0dbcf2 (http_server, http_tls)
- Go reference: none (the runtime's own poller)
- Test: goldens http_server and http_tls on windows/amd64 (`OFFLOAD_ENV=offload-win.env amd64-run.sh REV NAME http_server http_tls`)

On Windows the poller watches only descriptors someone waits on, and a
connection parked between requests counted as nobody, so its next request
was never seen and the client timed out.
A parked connection is now watched for reads, with the AFD poll and with
WSAPoll. Other systems are not affected: their poller registers every
descriptor when it opens.
## 2026-11-01: fix: no continuation record outlives a stopped server (decision 0449)

- Kind: fix
- Commit: this commit
- Found by: the Lead's tier, TestGoldenTasks/http_conn_fault (1 live at exit)
- Go reference: none (parking is Xo's own)
- Test: golden http_conn_fault, repeated: 0 of 600 runs leak in its two cut down forms that leaked 8 to 9 and 5 of 200 before

An HTTP/2 connection that fired, or parked, after the stopping server's
resumer had taken its last look left its 64 byte record on the server's lists
with no one to free it, so XO_LEAKCHECK sometimes reported 1 live block at
exit. The server now frees what is left when it is freed.

## 2026-11-01: feature: http.serve_component serves a wasi:http component's request, wasm (decision 0447)

- Kind: feature
- Commit: this commit
- Found by: xo-lang-4, decision 0447 step 1
- Go reference: none (Go's wasip2 handlers come from componentize-go or TinyGo with ydnar/wasi-http-go)
- Test: internal/selfhost TestWasmComponentHTTP (testdata/wasm_http: a stub wasi:http host under Node, an instance per request and one for every request)
- Timing: the hello handler under wasmtime serve, linux/arm64 offload host, one 20 s loadgen run at 32 connections: Xo 75,620 req/s, Rust 85,410, TinyGo 28,109 (Go has no row: standard Go needs componentize-go); decision 0447 Step 1 results

A program whose main builds a router and calls `http.serve_component(r)`
builds, on the wasm backend, as the core module of a `wasi:http/proxy`
0.2 component: it exports `wasi:http/incoming-handler@0.2.0#handle` and
`cabi_realloc` in place of `_start`, runs main for each request, and
answers through `Router.call`. The request's method, path with query,
fields (keyed by Go's canonical name, a repeated name's first value) and
body reach the router; the response's status, fields and body go back.
Step 1 keeps the preview 1 imports of the rest of the runtime, so the
host wraps the module with the preview 1 adapter (wasm-tools component
embed and new). Off wasm, serve_component faults.

## 2026-11-01: perf: idle HTTP/2 connections with a ping interval or deadline park (decision 0449 stage 1c)

- Kind: perf
- Commit: this commit
- Found by: decision 0449 (idle connection memory)
- Go reference: net/http's http2 server keeps a goroutine per idle connection; this has no Go counterpart
- Test: internal/llvm/testdata/golden/http_h2_config (server pings on a parked connection), http_h2c, http_h2c_sniff, http_stream_body_h2
- Timing: none; the 40k idle h2 check is internal/stdtest TestIdleConnections40kH2

An idle h2 connection whose H2Config has send_ping_timeout, ping_timeout or a deadline used to keep its task. It now parks with the timer, and the timer resumes the open connection to send the ping or end it.

## 2026-10-31: feature: http.Status and the status code constants (decision 0269 stage A)

- Kind: feature
- Commit: this commit
- Found by: decision 0269 (open sets as newtypes with named constants)
- Go reference: net/http's StatusOK ... StatusNetworkAuthenticationRequired (62 codes)
- Test: internal/llvm/testdata/golden/http_status_consts (arm64, LLVM, Go parity): the constants' values, constant patterns, a range arm, equality
- Timing: none (compile time constants)

`http.Status` is `type Status struct(Int)` with a constant per code Go names. It is additive:
no signature changes yet (`status: Int` stays), so no existing program changes.

## 2026-10-31: perf: idle HTTP/2 connections park (decision 0449 stage 1c)

- Kind: perf
- Commit: this commit
- Found by: decision 0449 (an idle h2 connection held a fiber stack, 32 KB resident, two mappings)
- Go reference: Go 1.28 parks idle HTTP/2 connections
- Test: internal/stdtest TestIdleConnections40kH2 (XO_TEST_IDLE40K=1, linux)
- Timing: linux/arm64 host, 40,000 idle h2 connections over TLS, each with a second request answered: 470 server mappings, RssAnon 918,892 kB (about 23 KB each); before, an idle h2 connection held a fiber stack (two mappings, 32 KB resident) so a server stopped near 32,000

An HTTP/2 connection with no open stream, nothing buffered or to send, and no
ping interval or deadline parks while it waits for its next frame: its task
ends and a resumer restarts the frame loop on bytes. Connections with a ping
interval (Server config) do not park yet.

## 2026-10-31: perf: a small TLS read no longer pins its 16 KiB buffer (decision 0449)

- Kind: perf
- Commit: this commit
- Found by: the TLS memory survey of decision 0449 (50 KB an idle TLS connection against 6 KB plain)
- Go reference: crypto/tls reads into a pooled buffer and copies out records
- Test: internal/stdtest TestIdleConnections40kTLS (XO_TEST_IDLE40K=1, linux)
- Timing: linux/arm64, 40,000 idle TLS connections, server RssAnon 2,029,152 kB to 752,584 kB (about 18.8 KB each), 362 mappings

A TLS read of at most 4,096 bytes is copied to a block of its own size, so
the ClientHello's views (sni, alpn, record bytes) no longer keep the 16 KiB
read buffer alive for the life of the connection.

## 2026-10-31: perf: idle keep-alive connections park, on plain and TLS HTTP/1.1 (decision 0449 stage 1)

- Kind: perf
- Commit: this commit
- Found by: the owner, accepting decision 0449 (an idle connection held a fiber stack, two mappings, so a server stopped near 32,000 idle connections at the default vm.max_map_count)
- Go reference: net/http holds an idle connection in a goroutine whose stack is heap; Go 1.28 parks idle HTTP/2 connections
- Test: internal/stdtest TestIdleConnections40k and TestIdleConnections40kTLS (XO_TEST_IDLE40K=1, linux: 40,000 idle connections, every one answers a second request, under 20,000 mappings: 327 and 626)
- Timing: bench/perf/http CRUD server, 32 busy connections, linux/arm64, 5 runs: 189,308 to 188,129 req/s (-0.6%, within noise), CPU 11.68 to 11.76 us per request; idle h1 RssAnon 6.4 KB a connection (plain), 50 KB (TLS)

A connection that waits for its next request with nothing buffered no
longer holds a task and its stack: the server parks it in the poller and
starts a task when bytes arrive (a stack from the cache), or closes it at
the idle timeout. A connection whose last gap between requests was under
2 ms keeps its fiber, so a busy keep-alive client pays nothing. TLS
connections park once the engine holds no plaintext and no partial record.
HTTP/2 connections do not park yet.

## 2026-10-30: fix: Router.call builds for wasm (decision 0447)

- Kind: fix
- Commit: this commit
- Found by: xo-lang-4, starting decision 0447's wasi:http component (a router program's wasm build failed)
- Go reference: none (Go's ServeMux has no in-process call; net/http/httptest's recorder is the nearest)
- Test: internal/selfhost TestSelfhostWasm http_router_paths, http_router_hooks, http_handler_fault (off wasm_unsupported.txt)
- Timing: none

A program that dispatched through `Router.call` failed its wasm build
("the wasm backend does not support the call `rt.heap_big`"): the
collection of a streamed body reached the native server's buffer sink,
which allocates with llrt's heap. No stream is made on wasm, so the
collection is skipped there by a test the build decides, and the sink
is not built.

## 2026-10-30: behavior: http.pipe() holds at most 64 KiB before its reader's first read, every backend (decision 0444)

- Kind: behavior
- Commit: this commit
- Found by: the owner, accepting decision 0444
- Go reference: io.Pipe holds nothing (every Write waits for a Read); the cap bounds Xo's pre-read window
- Test: internal/llvm/testdata/golden/http_pipe ("cap": 8 writes of 32 KiB from a task wait before open, then all 256 KiB arrive; arm64, LLVM, Go parity)
- Timing: none

Writes before a pipe's reader starts are held up to 64 KiB; a write that
would pass that waits for the reader, as every write does once the
reader has started. A writer task running ahead of a late `open` no
longer grows memory without bound.

## 2026-10-30: fix: a full duplex client request no longer frees its connection under the body's sender, native (decision 0433)

- Kind: fix
- Commit: this commit
- Found by: the lead's tier 302 on the linux/arm64 offload host (ThreadSanitizer: "data race in x.hclient.end_keep", the previous read in x.hclient.send; http_reverse_proxy, tls_mtls)
- Go reference: net/http's persistConn closes the connection, and a writeLoop still writing gets an error; the connection's memory lives on with its last user (Go's collector)
- Test: TestGoldenTasks (ThreadSanitizer) http_reverse_proxy, tls_mtls, http_pipe, http_duplex; goldens on arm64 and LLVM
- Timing: none

A request streamed from a task (`Client.open` with a BodyReader body)
ended its connection when the response ended or failed, freeing its TLS
state and clearing the connection's record while the sending task could
still be writing on them. Now that end only closes the descriptor (the
sender's write fails) and records the failure; the rest is freed with the
exchange's last reference, after the sender is gone.

## 2026-10-30: fix: a client done with a request closes its piped body, every backend (decisions 0433, 0444)

- Kind: fix
- Commit: this commit
- Found by: Xo lang 5, while gating decision 0444 (a pipe writer that never closes, to a server that drains the body before it answers)
- Go reference: net/http's Transport closes Request.Body when it is done with the request; io.PipeReader.Close makes the writer's Write return io.ErrClosedPipe
- Test: internal/llvm/testdata/golden/http_pipe ("unclosed": open times out after 1 s, the next write fails "io: read/write on closed pipe"; arm64, LLVM, Go parity)
- Timing: none

A request whose body is an `http.pipe()` reader, where the writer never
closes it, hung when the client gave up (a timeout, an error): the Go
backend's transport waited for its body copy, which read the pipe
through a body it could not close, and the native client's exit waited
for its sending task, blocked on the pipe. The client now closes the
pipe's reading end when it is done with the request (an error, the
response's end, `ClientStream.close`, after `send`), so a waiting write
and every later one fail with `io: read/write on closed pipe`. The server
side is unchanged and matches net/http: after a handler leaves a body
unread it drains up to 256 KiB, waiting for a body that never ends.

## 2026-10-30: fix: a pipe write before the first read is held, every backend (decision 0444)

- Kind: fix
- Commit: this commit
- Found by: Xo lang 5's gRPC client (agent survey 2026-10-30, item 3: write the first message, then Client.open, hung)
- Go reference: io.Pipe (each Write waits for a Read); Xo departs from it before the first read
- Test: internal/llvm/testdata/golden/http_pipe ("prewrite": two writes and a close in the task that then opens the request; arm64, LLVM and the Go backend)
- Timing: none (the held pieces are the bytes the writer gave)

`PipeWriter.write` before the BodyReader's first read now holds the
piece and returns; the reader takes the held pieces first, then waits
on the writer as before. The Go backend waited forever on the first
such write and the native backends on the second.
Also native: a `Client.open` stream with a piped body, read to its end
without `close()`, kept its sending group live until exit (one
allocation under XO_LEAKCHECK); it now closes when the body ends or
fails, as Go's transport is done with the request then.

## 2026-10-30: fix: an undeclared trailer after a short streamed body, Go backend (decision 0433)

- Kind: fix
- Commit: this commit
- Found by: Xo lang 5's header and trailer probe across backends (agent survey 2026-10-30, item 3)
- Go reference: net/http's chunkWriter.writeHeader (a handler done within the buffer gets a Content-Length from the headers seen at WriteHeader)
- Test: internal/llvm/testdata/golden/http_trailers ("h1 short": `write("hi")` then `set_trailer("Grpc-Status", "0")`; the Go backend's output equal to the native one's)
- Timing: one flush when an HTTP/1.1 streamed response sets a trailer

On HTTP/1.1 the Go backend's server wrote a streamed response's status
before running its function, so net/http fixed the framing from the
headers it had then: a body short enough to end with the handler went
out with a Content-Length, and a trailer set without
`with_trailer_names` was dropped. The native server sends such a
response with a body and a trailer chunked and delivered the trailer.
The Go backend now flushes the head when a trailer is set after a body
byte (or after the next write, for one set first), so it goes out
chunked too and its trailers follow the last chunk; a streamed
response without trailers keeps its Content-Length, and one with no
body keeps Content-Length: 0 and drops undeclared trailers, as before.
Header and trailer names were already canonical on every backend, in
both directions and over a raw peer's lowercase names.

## 2026-10-30: feature: Client H2Config PING keepalive, native (decision 0434)

- Kind: feature
- Commit: this commit
- Found by: the 0434 open list (the client ignored send_ping_timeout and ping_timeout)
- Go reference: net/http's Transport.HTTP2.SendPingTimeout and PingTimeout ("http2: client connection lost")
- Test: internal/llvm/testdata/golden/http_h2_config ("client ping": a raw server never answers; it sees the client's PING and the request fails; native output equal to the Go backend's)
- Timing: none unless set (the read keeps its deadline)

While a request waits for the server's next frame, a read idle for
send_ping_timeout sends a PING, and a further silence of ping_timeout (0:
15 s) fails the request with "http2: client connection lost" and drops
the connection. Go pings from a reader of the connection even with no
request; the native client has no such task, so an idle pooled
connection is not probed.

## 2026-10-30: feature: Client H2Config.max_read_frame_size, native (decision 0434)

- Kind: feature
- Commit: this commit
- Found by: the 0434 open list (the native client always sent MAX_FRAME_SIZE=16384)
- Go reference: net/http's Transport.HTTP2.MaxReadFrameSize (the SETTINGS_MAX_FRAME_SIZE the transport sends and the frame size it accepts)
- Test: internal/llvm/testdata/golden/http_h2_config ("client tuned" now reads MAX_FRAME_SIZE=65536; native output equal to the Go backend's)
- Timing: none (one setting per connection)

The native client sends the configured size (16384 to 16777215, 0 the
default 16384) in its SETTINGS and accepts frames up to it; a larger
one is FRAME_SIZE_ERROR as before. A different size is a different
pooled connection.

## 2026-10-30: fix: a 431 or 413 reply survives unread request bytes on Linux, native server

- Kind: fix
- Commit: this commit
- Found by: TestGoldenRun/http_server_limits on the linux/arm64 host ("big header: error" where macOS got the 431)
- Go reference: net/http's closeWriteAndWait (CloseWrite, then a wait before Close)
- Test: internal/llvm/testdata/golden/http_server_limits (arm64, LLVM, Go parity), on the linux/arm64 host
- Timing: none (the lingering read is on the error path only)

The server answered 431 (head over with_max_header_bytes) and 413 (body
over with_max_body), shut down its sending side and closed with the
rest of the request still unread; on Linux that close sends a RST, which
can discard the reply from the client's receive buffer, so a client
still writing a 100 KB header saw a connection error. The server now
reads and discards what the peer still sends (at most 500 ms or 1 MiB,
until the peer closes) before it closes, as net/http does.

## 2026-10-30: feature: H2Config.max_encoder_header_table_size, native server (decision 0434)

- Kind: feature
- Commit: this commit
- Found by: the 0434 open list (the native server ignored the field)
- Go reference: net/http's http2.Server.MaxEncoderHeaderTableSize
- Test: http_h2_config still equal to want.txt (no probe: the cap only shows as a dynamic table size update in a response's first header block)
- Timing: none

The HPACK encoder of a connection keeps its dynamic table within the
setting (0 or over 4096: 4096) and the peer's SETTINGS_HEADER_TABLE_SIZE,
whichever is smaller; a cap below 4096 is announced with a table size
update in the first block, as Go.

## 2026-10-30: feature: H2Config.write_byte_timeout, native server (decision 0434)

- Kind: feature
- Commit: this commit
- Found by: the 0434 open list (the native server ignored the field)
- Go reference: net/http's http2.Server.WriteByteTimeout
- Test: http_h2_config still equal to want.txt; no stalled-reader probe (the kernel's socket buffers make when a write blocks depend on the host, so a golden would not be stable)
- Timing: none (the default writes as before)

With the timeout set, the HTTP/2 server writes its pending output in
16 KiB pieces that each must finish within it, and closes the connection
when one does not (no write progress). Unset: one write, no deadline.

## 2026-10-30: feature: Client.with_h2_config, native (decision 0434)

- Kind: feature
- Commit: this commit
- Found by: the 0434 open list (the client stored its H2Config and ignored it)
- Go reference: net/http's Transport.HTTP2 (HTTP2Config): MaxReceiveBufferPerStream, MaxReceiveBufferPerConnection, MaxDecoderHeaderTableSize; the SETTINGS and WINDOW_UPDATE net/http's HTTP/2 transport opens a connection with
- Test: internal/llvm/testdata/golden/http_h2_config (a raw server reads a client's first frames; native output equal to the Go backend's)
- Timing: none (settings written once per connection)

The native client sends its H2Config in the connection's SETTINGS
(INITIAL_WINDOW_SIZE, HEADER_TABLE_SIZE when not 4096) and connection
WINDOW_UPDATE, sizes its HPACK decoder and flow windows by it, and keeps
clients with different configs on different pooled connections. The
default connection now opens as net/http does: MAX_FRAME_SIZE=16384 in
the SETTINGS, and a WINDOW_UPDATE of the whole 1 GiB (the window was
the same 1 GiB less 65535 before: now 65535 above it, as Go). Not applied
by the native client: max_read_frame_size (its frames stay 16 KiB),
the PING keepalive and write_byte_timeout. The golden also pins max_concurrent_streams: a second stream while
one is open gets RST_STREAM REFUSED_STREAM, as Go.

## 2026-10-30: feature: HTTP/2 client full duplex, native (decision 0433)

- Kind: feature
- Commit: this commit
- Found by: xo-lang-5's gRPC interop program (ping_pong deadlocked: "every task is blocked")
- Go reference: net/http's HTTP/2 transport writes the request body from its own goroutine while the response is read
- Test: internal/llvm/testdata/golden/http_duplex (an h2c row next to the h1 one); the gRPC interop client against the Xo server, 9 of 9 cases
- Timing: none on a request without a piped body

`Client.open` with a piped body (`http.pipe`) over HTTP/2 returns at the
response head while the body is still written. The h2 pump pulled the
body source with a blocking read, which waited for a message that the
program writes only after a response arrives. A feeder task now pulls
the source into a queue, and the pump polls the queue and reads the
socket with a 10 ms deadline while it is empty (the request's own
deadline is put back).

## 2026-10-30: feature: h2c and HTTP/2 settings, native (decision 0434)

- Kind: feature
- Commit: this commit
- Found by: the gRPC readiness survey of 2026-10-30, gap 10
- Go reference: net/http's Protocols (UnencryptedHTTP2), HTTP2Config (MaxConcurrentStreams, MaxReadFrameSize, MaxReceiveBufferPerConnection/Stream, MaxDecoderHeaderTableSize, SendPingTimeout, PingTimeout)
- Test: internal/llvm/testdata/golden/http_h2c, http_h2c_sniff, http_h2_config (native output equal to the Go backend's)
- Timing: none on the request path (a 24 byte preface peek on a plain connection that allows h2c); `xo bench --ab` on the linux/arm64 host (OFF_EXCLUSIVE, 10 rounds, bench/perf/h2loop: 3000 h2 TLS requests over 200 connections, base c51c9f4f1 and the per-connection settings 15febcd33): wall 226.7 to 227.6 ms (1.004, interval 0.993 to 1.015), CPU 225.0 to 230.0 ms (1.022), max RSS 44.5 to 45.7 MB (1.027), all within noise

A plain server with `UnencryptedHttp2` in `with_protocols` sniffs the
HTTP/2 preface and serves h2c next to HTTP/1.1 (h2c only: other
connections close); a client with it speaks prior knowledge, and its
idle pooled connections are kept apart from HTTP/1.1 ones. ALPN follows
the protocol sets on both sides (an h2 only TLS server closes a
connection that did not negotiate h2). `with_h2_config` sets each
server connection's settings, and `send_ping_timeout` / `ping_timeout`
send a PING after that much read silence and close when no ack follows.
Requests on h2c report `tls() == false` and scheme `http`.

## 2026-10-30: feature: protocol sets and HTTP/2 settings (with_protocols, with_h2_config, h2c)

- Kind: feature
- Commit: this commit
- Found by: decision 0434 (gRPC behind a mesh sidecar speaks h2c with prior knowledge)
- Go reference: net/http Protocols, Server.Protocols, Transport.Protocols, HTTP2Config (go1.26.1)
- Test: golden http_h2c (an h1 + h2c server answering both clients on one port, an h2c only server, ALPN with one protocol removed, an empty set)

`Server.with_protocols` and `Client.with_protocols` take a set of
`Protocol` (`Http1`, `Http2`, `UnencryptedHttp2`), Go's
`http.Protocols`; `UnencryptedHttp2` is HTTP/2 with prior knowledge on a
plain connection. `with_h2_config(H2Config)` sets Go's `HTTP2Config`
(streams, frame size, windows, HPACK tables, PING keepalive, write
timeout). Go backend only for now: the native backends store the set
and config until decision 0434's native step lands.

## 2026-10-30: feature: mutual TLS (with_client_auth, with_cert, verified_chains)

- Kind: feature
- Commit: this commit
- Found by: decision 0433 (gRPC over TLS and service meshes need mTLS)
- Go reference: crypto/tls Config.ClientAuth, ClientCAs, Certificates; ConnectionState.VerifiedChains (go1.26.1)
- Test: golden tls_mtls (each of the five modes against no certificate, another CA's, one without the clientAuth usage, and a good one)

`Server.with_client_auth(mode, roots)` asks a TLS client for its
certificate in one of Go's five modes and verifies it against `roots`
(the system's when None); `Client.with_cert(cert)` presents one when a
server asks; `TlsState.verified_chains` has the chains that verified the
client's certificate. The native TLS 1.3 server asks and verifies as Go
does (CertificateRequest with the CAs' names, the client's Certificate
and CertificateVerify, the clientAuth usage, Go's alerts); a native
client presents its certificate only when a named CA issued it
(Client.with_cert keeps the pool apart with a copy of the roots, the
system's too; TLS 1.2 clients and servers do client certificates since
the std/tls entry of 2026-10-30). Also on the native backends, `with_tls` keeps
the server's earlier settings (read timeouts, header and body limits)
instead of resetting them.

## 2026-10-30: feature: full duplex and pipe (with_full_duplex, pipe, PipeWriter)

- Kind: feature
- Commit: this commit
- Found by: decision 0433 (gRPC bidirectional streams)
- Go reference: net/http ResponseController.EnableFullDuplex, io.Pipe and PipeWriter.CloseWithError (go1.26.1)
- Test: golden http_pipe (a piped request body read in pieces by the server, a body cut with an error, a local reader's max and error), the same output on the Go and native backends

`Response.with_full_duplex()` lets a streamed handler read the request
body while it writes over HTTP/1.1 (HTTP/2 streams always may), as
`EnableFullDuplex`. `http.pipe()` returns a PipeWriter and the
BodyReader it fills (Go's io.Pipe): each write waits for the reader,
`close` ends the body, `close_with_error(e)` makes the reader's next
read `Err(e)`, and a write after close is `Io("io: read/write on closed
pipe")`. With `Request.with_body_reader` and `Client.open` one task
writes a request while another reads the response. The native HTTP/1.1
full duplex wire part (server respond, client open with a body sender
task; golden http_duplex) is in; the native HTTP/2 client's non-blocking
pipe pump is still to come; `pipe` works on every backend.

## 2026-10-30: feature: trailers (decision 0433)

- Kind: feature
- Commit: this commit
- Found by: the gRPC readiness survey of 2026-10-30, gap 1 (grpc-status and grpc-message are trailers)
- Go reference: net/http's TrailerPrefix, Header "Trailer", Request.Trailer, Response.Trailer; httpguts badTrailer; h2 writeChunk (trailers with no body: the response HEADERS, then the trailing HEADERS)
- Test: internal/llvm/testdata/golden/http_trailers (HTTP/1.1 and HTTP/2, native output equal to the Go backend's: want.txt equals want_go.txt)
- Timing: none (no hot path changes; a trailer is a header write after the body)

`BodyWriter.set_trailer`, `Response.with_trailer_names`,
`BodyReader.trailers`, `ClientStream.trailers` and
`Request.with_trailers(names, f)` send and read fields after a body, as
net/http does: names canonical and sorted, Go's forbidden names dropped,
a request's trailers declared in its head (Go's HTTP/2 server keeps only
declared ones), and an HTTP/1.1 streamed response with no body carrying
only the trailers it declared. The Go
backend maps them to net/http. The native wire (Xo Lang 3): the server
starts a chunked response whenever trailers are declared or set (HTTP/2:
a trailing HEADERS frame with END_STREAM), the client keeps a chunked
trailer section and an h2 trailing HEADERS, and a request's trailers go
out as the chunked trailer section or an h2 trailing HEADERS (a streamed
h2 body sends no content-length: 0). A server keeps a request's trailers
only when its Trailer field declared them; the parsed head carries that
field (Req.trailer, H2Req.trailer) since Go removes it from the header.
Names sort with `x = x.sort()` (List.sort returns a new list).

## 2026-10-30: fix: a header field folded over several lines read its first byte wrong on Linux

- Kind: fix
- Commit: this commit
- Found by: internal/llvm TestHTTP1ParseDiff on linux/arm64 (the lead's offload host list, 2026-10-29)
- Go reference: net/http's textproto.Reader.ReadMIMEHeader joins an obsolete line fold with one space
- Test: http1_test.xo "an obsolete line fold joins the lines with one space"; gotchas/raw-address-outlives-bytes.md

The request parser read a folded field's value through a raw address after
the joined text was released, so on Linux the allocator's free-list word
overwrote its first byte ("Accept:a\r\n b" gave "b b"); the text is kept
alive until the value is copied.

## 2026-10-29: perf: a streamed response body is read in large pieces straight into their bytes

- Kind: perf
- Commit: this commit
- Found by: bench/results/httpproxy-2026-10-29.md (the proxy 6x Go's time)
- Go reference: bufio.Reader.Read's fast path (a read of at least the
  buffer's size goes straight into the caller's slice), io.Copy's 32 KiB
  buffer; decision 0404
- Test: http_client_stream, http_reverse_proxy goldens; xo bench --ab in
  bench/results/httpproxy-direct-2026-10-29.md

ClientStream.read reads a piece of 16 KiB or more straight from the
connection into its own bytes when nothing is buffered (one system call, no
copy), and the reverse proxy reads 64 KiB pieces: 1 GiB through the proxy in
187 ms against 581 ms before, and 219 ms for Go's httputil.ReverseProxy.

## 2026-10-29: fix: tls_state no longer reads the TLS connection's state from the handler's task (a data race over HTTP/2)

- Kind: fix
- Commit: this commit
- Found by: internal/llvm TestGoldenTasks/http_tls under ThreadSanitizer, 3 of 3 runs on main after edd6fd640 (Xo Lang 2's bisect): tlssrv load in the handler's task against the connection's write on another thread
- Go reference: crypto/tls's ConnectionState is read under the connection's handshake mutex; Xo records it once instead
- Test: TestGoldenTasks/http_tls and http_tls_state (XO_THREADS 1, 2 and default), TestGoldenRun/http_tls and http_tls_state

`Request.tls_state` (edd6fd640) read the connection's TLS state with
tlssrv.negotiated, which loaded the Conn from the connection's block in
the request's task while an HTTP/2 connection's writer, on another
thread, was moving the same Conn out and back (take_conn, stash).
The handshake now records what it negotiated once, when it completes,
in a third word of the connection's block (an Any, as the server's
SrvTls), before any request's task exists; negotiated reads that word
and never the Conn, and free releases it. The values are the same.

## 2026-10-30: test: the http_tls golden expects url.scheme "https" over TLS (on purpose, unlike Go)

- Kind: test
- Commit: this commit
- Found by: main red on golden http_tls after ea6f13462 (want.txt stale since 53b878858 set the scheme over TLS)
- Go reference: net/http's server leaves URL.Scheme empty on a request it parses (NewServerRequest parses the request target alone); Xo differs on purpose
- Test: golden http_tls (both backends, arm64 and LLVM, Go parity), TestH2Diff

A request served over TLS has `url.scheme` "https" on both backends
(spec std.md, `tls()`: "url.scheme is then https"), whether it came by
HTTP/1.1 (53b878858) or HTTP/2 (ea6f13462); a plain request keeps "".
This differs from Go, whose server leaves URL.Scheme empty, so a handler
that forwards the request or builds a redirect does not have to consult
`tls()` itself. The golden's want.txt was re-recorded; no behavior
changed.

## 2026-10-30: feature: router not_found and method_not_allowed hooks, Allow on a 405, error_html

- Kind: feature
- Commit: this commit
- Found by: the HTTP server gaps survey (part 3): the 404 and 405 were fixed JSON, a 405 carried no Allow
- Go reference: net/http 1.22's ServeMux (Allow on a 405 lists the pattern methods of the path); chi's NotFound and MethodNotAllowed; html/template-free pages as Go's Error gives text
- Test: golden http_router_hooks (both backends)

`r.not_found(h)` and `r.method_not_allowed(h)` answer a miss in place
of the `{"error":"not found"}` and `{"error":"method not allowed"}`
JSON; a hook runs as a handler (inside the middleware, an error a
response, a fault a 500). A 405, default or a hook's without one,
carries `Allow` with the methods of the routes that match the path in
registration order without repeats. A mounted router's hooks are not
copied: its misses are the outer router's. `http.error_html(status,
title, detail)` is an HTML page (text/html, nosniff) with the title in
<title> and <h1> and the detail in <p>, both escaped.
## 2026-10-30: feature: Request.tls_state, what the connection's handshake negotiated

- Kind: feature
- Commit: this commit
- Found by: the HTTP server gaps survey (part 3; Go's r.TLS had only `tls()`)
- Go reference: net/http's Request.TLS (tls.ConnectionState: Version, CipherSuite, ServerName, DidResume, PeerCertificates)
- Test: golden http_tls_state (HTTP/1.1 and HTTP/2 over TLS, plain, a struct literal)

`req.tls_state()` is `Some(TlsState)` over TLS: the version ("TLS 1.2"
or "TLS 1.3"), the suite's name as Go's CipherSuiteName, the server name
the client asked for (SNI; "" for an IP address), whether the handshake
resumed a session, and the client's certificates (std/x509; empty: the
server asks the client for none, as Go's default ClientAuth). None over
plain HTTP and for a request built as a struct literal. Native: the
connection's tlssrv state is read once when the request is built
(tlssrv.negotiated, hidden field tls_neg); Go: from hr.TLS.

## 2026-10-30: fix: an HTTP/2 request's url.scheme is https when the :scheme pseudo header is missing

- Kind: fix
- Commit: this commit
- Found by: TestH2Diff on windows/amd64 (CI run 40926030751: native `scheme=` against Go's `scheme=https`)
- Go reference: net/http's HTTP/2 server fills URL.Scheme from :scheme
- Test: internal/llvm TestH2Diff (the Mac), golden http_server_request

stream_request (std/native/http.xo) takes "https" when h2srv's request
has no scheme; HTTP/2 is reached through with_tls only, so the scheme is
known. The HTTP/1.1 path got the same from the connection's TLS state in
53b878858.
## 2026-10-30: fix: the server's timeouts reach TLS connections (server gaps, part 3 item 1)

- Kind: fix
- Commit: this commit
- Found by: the lead's review of part 2 (a slow client held an HTTPS connection open for ever: the slowloris case)
- Go reference: net/http's ReadTimeout and ReadHeaderTimeout apply to a TLS conn's handshake and reads
- Test: golden http_server_limits (a client that connects to the HTTPS server and sends nothing is closed after the head timeout)

hconn.recv_until gives the TLS connection its deadline (tlssrv.set_deadline)
around each record read, and a timed out wait is the same -2 as a plain
socket's; the handshake, which hserve.hc_h2 runs before the connection's
limits are stored, gets net/http's handshake deadline (the smaller of the
read and head timeouts, http.xo handshake_deadline) and fails past it, so
the connection closes without a reply. Before, a TLS read waited without
a deadline; a first draft that set it only in recv_until left the
handshake unbounded, and the golden's silent client hung the recording
(gotchas/tls-handshake-before-limits.md).

## 2026-10-29: feature: server timeouts and limits (server gaps, part 2)

- Kind: feature
- Commit: this commit
- Found by: std-coverage.md rank 11 (the lead's list)
- Go reference: net/http Server.ReadTimeout, ReadHeaderTimeout, IdleTimeout, MaxHeaderBytes, MaxBytesReader (go1.26.1)
- Test: golden http_server_limits (a 431 over the header cap, a 413 over the body cap and through max_body, a late head closed without a reply), identical on both backends

`with_read_timeout`, `with_read_header_timeout`, `with_idle_timeout`,
`with_max_header_bytes` (431 over it) and `with_max_body` (413 before the
handler, the connection closed) on Server, and the `max_body(n)`
middleware (413 with Go's text). Natively the limits sit on each connection's parse record
(http1.Limits) and the reads take a deadline (hconn.recv_until); the Go
backend sets net/http's fields.

## 2026-10-29: feature: Request host, tls, raw_query, escaped_path; redirect, error_page, not_found (server gaps, part 1)

- Kind: feature
- Commit: this commit
- Found by: std-coverage.md rank 11 (the lead's list)
- Go reference: net/http Request.Host, Request.TLS, URL.RawQuery, URL.EscapedPath, Redirect, Error, NotFound (go1.26.1)
- Test: std/native/http_test.xo (Go's TestRedirect table, Error's text, escaped_path cases), internal/llvm golden http_server_request

`req.host()`, `req.tls()` (and `url.scheme` "https" over TLS, for a proxy's
X-Forwarded-Proto), `req.raw_query()`, `req.escaped_path()`; `http.redirect`
(Go's relative resolution and Location escaping), `http.error_page`,
`http.not_found`. Part 2: the server's timeouts, header and body limits.

## 2026-10-29: feature: WebSocket and other protocol switches through http.reverse_proxy

- Kind: feature
- Commit: this commit
- Found by: decision 0404 stage E (a gateway in front of a WebSocket service)
- Go reference: net/http/httputil reverseproxy.go handleUpgradeResponse,
  upgradeType; decision 0404 stage E
- Test: internal/llvm/testdata/golden/http_reverse_proxy_ws (native and Go)

ReverseProxy.serve keeps a requested `Upgrade` on the outgoing request and, on
the target's 101, hands the client's connection over and copies bytes both ways
until either side ends: a WebSocket echo, a 100 KB binary message, the
subprotocol and a server close pass through. A switch to another protocol than
the one asked for is 502. A client stream on a 101 now reads the connection's
raw bytes (llrt/http1.xo read_head).

## 2026-10-29: feature: a reverse proxy (http.reverse_proxy)

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-29 std survey (std-coverage.md): an API gateway
- Go reference: net/http/httputil reverseproxy.go (ReverseProxy, Rewrite,
  ProxyRequest.SetURL and SetXForwarded, removeHopByHopHeaders,
  joinURLPath/singleJoiningSlash, flushInterval); decision 0404 stage D
- Test: internal/llvm/testdata/golden/http_reverse_proxy (native and Go)

`http.reverse_proxy(client, target)` and `ReverseProxy.serve(req, body)` for a
`handle_stream` route: path joined and query merged as SetURL does, hop-by-hop
fields dropped both ways, X-Forwarded-For/-Host/-Proto set, a `with_rewrite`
hook, both bodies streamed (decision 0404 stages B and C), redirects passed
through, event streams flushed, 502 and 504 on failures. Not yet: Upgrade
tunnels (stage E).

## 2026-10-29: feature: a request body sent as it is read (Request.with_body_reader)

- Kind: feature
- Commit: this commit
- Found by: decision 0404 stage C (a proxy or upload relay had to hold the
  whole request body)
- Go reference: net/http NewRequest with an io.Reader body (ContentLength
  -1, no GetBody: transfer.go chunked writing; client.go redirectBehavior
  returns a 307/308 without GetBody); decision 0404 stage C
- Test: internal/llvm/testdata/golden/http_client_body_reader (native and Go)

`Request.with_body_reader(b)` sends a BodyReader's bytes as they are read,
chunked unless the request gives Content-Length, over HTTP/1.1 and HTTP/2
(DATA frames as the window allows). The body is never sent twice: a 307 or
308 is returned, a 303 is followed as a GET without it.

## 2026-10-29: fix: std builds for separate compilation again after Client.open

- Kind: fix
- Commit: this commit
- Found by: xo-lang-6 (`xo dev stdobj` failed with XO0510 in std/native/http.xo)
- Go reference: none (an Xo checker rule, core 5.3)
- Test: `xo dev stdobj` in the gate; http_client_stream and http_tls goldens

ClientStream.read moved its gzip Decompressor (move only) inside its loop,
which the full check of std rejects; default builds fell back to the
whole-program build. The decoder now moves in a helper outside the loop.

## 2026-10-29: feature: an HTTP/2 response body read as it arrives

- Kind: feature
- Commit: this commit
- Found by: decision 0404 stage B2 (B1 buffered an HTTP/2 body whole)
- Go reference: net/http h2_bundle.go transportResponseBody.Read and
  Close (RST_STREAM CANCEL); decision 0404 stage B2
- Test: internal/llvm/testdata/golden/http_tls (stream big, stream early,
  after early; native and Go)

`Client.open` over https with h2 no longer reads the whole body first:
each `read` returns the next DATA frame's bytes, so memory stays flat as the
body grows. `close` before the end sends RST_STREAM CANCEL and keeps the
connection pooled for the next request.

## 2026-10-29: feature: a response body read as it arrives (Client.open)

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-29 std survey (std-coverage.md): a download, a
  proxy or an event stream had to hold the whole body
- Go reference: net/http Response.Body (transfer.go body, chunked.go
  chunkedReader), Transport's gzip reader; decision 0404 stage B1
- Test: internal/llvm/testdata/golden/http_client_stream (native and Go)

`Client.open(req)` returns a `ClientStream` once the head has arrived:
`head()`, `read(max)`, `read_all(max_size)` and `close()`. A Content-Length,
chunked or until-close body is read in pieces natively (a body cut short is
`Protocol`, `unexpected EOF`), gzip is decoded as it is read, and
`Request.with_idle_timeout(d)` limits each read while the client's timeout
bounds only the head. A body read to its end returns its connection to the
pool; one closed or dropped early closes it. `send` is unchanged. Not yet:
an HTTP/2 response's body is still buffered whole before `open` returns
(stage B2), so memory grows with the body over https with h2.

## 2026-10-29: feature: the client's redirect policy and a request's own time limit

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-29 std survey (std-coverage.md): an API gateway could
  not pass a 3xx through
- Go reference: net/http client.go Client.CheckRedirect (ErrUseLastResponse,
  defaultCheckRedirect), Client.Timeout; decision 0404 stage A
- Test: internal/llvm/testdata/golden/http_client_policy (native and Go)

`Client.with_redirects(max)` follows at most max redirects: 0 returns the 3xx
as it came with its Location untouched (a proxy passes it through), and past
max the request fails with `Protocol` (`stopped after MAX redirects`). The
default stays 10 and now follows 10 (the spec's "up to 10"; Go's
defaultCheckRedirect counts requests and followed 9 here before).
`Request.with_timeout(d)` gives one request its own limit for the whole
exchange in place of its client's. A redirect to another host already
dropped Authorization and cookies; spec 4.5 now says so.

## 2026-10-26: fix: an Expires date outside Time's range has no Expires on the Go backend

- Kind: fix
- Commit: this commit
- Found by: the corpus's range rows on the Go backend (a four digit year
  outside 1678 to 2262)
- Go reference: net/http cookie.go ParseSetCookie, whose time.Time holds any
  year up to 9999; Xo's Time is int64 nanoseconds (decision 0364)
- Test: internal/stdtest/testdata/corpus/http (SET_COOKIE_LINES, go, arm64
  and LLVM)

`xoCookie` (std/rt/cookie.go) converted net/http's Expires with UnixNano,
which wraps a date outside Time's range to a different year, so the Go
backend reported an Expires for "Wed, 16 Dec 9999 09:51:07 GMT" where
native's `cookie_date` has none (time.instant refuses it). A date outside
the range now leaves Expires unset on both. net/http still holds the date,
so the corpus's oracle drops it for Xo. The range's ends are held: "Fri, 01
Jan 1678 00:00:00 GMT" and "Thu, 10 Apr 2262 00:00:00 GMT" both read.

## 2026-10-26: fix: a cookie date's month is read in any case, as Go reads it

- Kind: fix
- Commit: this commit
- Found by: the seeded cookie table (internal/stdtest/testdata/corpus/http) on
  go, arm64 and LLVM
- Go reference: net/http cookie.go readSetCookies through time.Parse's month
  lookup (format.go lookup and match: ASCII case folding, the three letter
  names only); go1.26.1
- Test: internal/stdtest/testdata/corpus/http (COOKIE_LINES, SET_COOKIE_LINES
  and the seeded rows, go, arm64 and LLVM)

`cookie_date` compared the month field with "Jan" to "Dec" exactly, so
"Sun, 29 JUN 2021 22:46:55 GMT" kept no Expires where Go's parser reads June
(Go compares the first three bytes under ASCII case folding). The comparison
now folds case, which matches Go for every spelling: "JUN", "jun" and "juN"
read, and "June" still does not, since Go's lookup matches "Jun" and leaves
the "e" for the layout's next space to refuse. The corpus's cookie tables are
now seeded as well: 2020 Cookie values and 2050 Set-Cookie values built from
every separator, bare token, quoted and escaped value, control byte, and an
Expires in all three of Go's date shapes with every weekday, month and zone
spelling.

## 2026-10-26: fix: a header name with a non-token byte is matched exactly

- Kind: fix
- Commit: this commit
- Found by: the seeded header corpus (internal/stdtest/testdata/corpus/http)
  on go, arm64 and LLVM
- Go reference: net/http Header.Get through textproto.CanonicalMIMEHeaderKey
  (a name with a byte that is not a token is canonicalized to itself, so its
  lookup is exact); go1.26.1
- Test: internal/stdtest/testdata/corpus/http (HEADERS and REPEAT_HEADERS,
  plus "a struct literal's headers read the way the spec says")

`header` (and `header_values`, which reads the same way) canonicalizes the
lookup name and, when that key is absent, still falls back to a
case-insensitive scan of the stored names, which is the documented behavior
(std.md 4.3) and what a struct literal's `headers: {"content-type": ...}`
relies on. The fallback is now limited to lookup names that are RFC tokens:
a name with a byte outside httpguts.ValidHeaderFieldName's set matches the
canonical key only, as Go's Header.Get reads it, since Go's canonical name
for such a name is the name itself. So with the field `"\tType"` stored,
`header("\tTYPE")` is None as in Go, while `header("CONTENT-TYPE")` still
reads a field stored as `content-type`. The HTTP/1.1 and HTTP/2 parsers
canonicalize a received name already, so they read the same.

## 2026-10-26: fix: a cookie date's weekday and zone are checked as Go checks them

- Kind: fix
- Commit: this commit
- Found by: the cookie corpus's follow-up rows, xo-lang-4's review of the
  Expires fix below
- Go reference: net/http cookie.go readSetCookies with the cookie TimeFormat,
  through time.Parse's weekday and zone parsing; cookie_zone_len is a port of
  parseTimeZone, parseGMT and parseSignedOffset (go1.26.1
  src/time/format.go, over bytes as Go does)
- Test: internal/stdtest/testdata/corpus/http (SET_COOKIE_LINES, go, arm64 and
  LLVM)

`cookie_date` read the weekday without looking at it and the zone without
looking at it either, so "Xyz, 09 Jun 2021 10:18:14 GMT" and
"Wed, 09 Jun 2021 10:18:14 gmt" both became expiry dates. Go leaves Expires
unset for both, and so does Xo now. The weekday is one of the seven three
letter names in any case ("wed" and "WED" read). The zone is what Go's parser
reads in full, ported from the standard library: three to five capitals where
a fourth or fifth must end in T ("UTC", "CEST", "AKDST"), a fourth may also be
"WITA", "ChST" and "MeST" are the only zones with a lower case letter, "GMT"
takes a sign and an hour of 23 or less ("GMT+8", "GMT-23"), and a bare sign is
an hour of 23 or less with nothing after it ("+05", "+0023"). A lowercase
"gmt", a numeric "123", a bare sign in front of four digits ("+0100", 100
hours), "GMT+24", "UTC+8", "ABCD", and a non ASCII zone all leave Expires
unset, exactly as in Go. The time itself is still read as UTC.

## 2026-10-26: fix: an Expires date in the standard cookie format is no longer dropped

- Kind: fix
- Commit: this commit
- Found by: the new cookie corpus (internal/stdtest/testdata/corpus/http) on
  arm64 and LLVM; the Go backend never had the bug
- Go reference: net/http cookie.go readSetCookies, which parses Expires with
  the cookie TimeFormat (go1.26.1)
- Test: internal/stdtest/testdata/corpus/http (SET_COOKIE_LINES, go, arm64 and
  LLVM)

`parse_set_cookie` read an Expires value through cookie_date, which split the
date on spaces and accepted four fields after the weekday or three. Go's cookie
TimeFormat leaves five ("02 Jan 2006 15:04:05 GMT"), so every standard
Set-Cookie date returned None and the cookie lost its expiry: a value handed to
a browser again kept a session cookie that should have expired. The hyphenated
form with a four digit year ("02-Jan-2006 15:04:05 GMT") still reads, as it does
in Go, whose parser is lenient about the separator; a two digit year (RFC 850), a
date with no zone, and the ANSIC form leave Expires unset, which is also what Go
does.

## 2026-10-23: fix: http.new_request's path on the Go backend

- Kind: fix
- Commit: this commit
- Found by: TestStdCorpora on the Go backend (added the same day; before it a -run with /go/ matched nothing)
- Go reference: net/url URL.Path and URL.EscapedPath
- Test: internal/stdtest/testdata/corpus/httpurl on the Go backend

`http.new_request` set `req.path` to the loose parse's path on the Go
backend: "/" for a URL with no path (`http://www.google.com`), the escaped
form for a path with escapes (`/a%20b`). The native backends, and Go, give
"" for no path (and for an opaque URL), the decoded path otherwise, and
`%XX` only for bytes that are not UTF-8 (`/é/%FF`). The Go backend now
does the same. `req.url.path` was already right.

## 2026-10-23: behavior: HttpErr, ClientErr, UrlErr, CookieErr and TlsErr print plain messages (decision 0358)

- Kind: behavior
- Commit: this commit
- Found by: the Intel field report on 0.26.0 (error texts nested Debug output)
- Go reference: net/http, net/smtp and text/template error texts
- Test: golden error_text_http (arm64, LLVM, Go parity)

`Display` printed the Debug form (`Connect(msg: "...")`, `UrlErr(msg: ...)`).
It prints plain text now: `HttpErr` the message of an `Io` and `canceled`;
`ClientErr` `invalid URL: MSG`, MSG for a `Connect`, `request timed out`,
`protocol error: MSG`, `canceled`; `UrlErr`, `CookieErr` and `TlsErr` their
message. `Debug` and value comparison are unchanged; a program that
matches the old text must change.

## 2026-10-23: test: parse_url and new_request against Go's net/url

- Kind: test
- Commit: this commit
- Found by: Go's url_test.go inputs and 4,000 seeded random URLs and 1,200 queries run through url.Parse and ParseQuery
- Go reference: net/url url_test.go (Copyright 2009 The Go Authors, BSD-style license), url.go (go1.26.1)
- Test: internal/stdtest/testdata/corpus/httpurl (TestStdCorpora, arm64 and LLVM)

The corpus compares parse_url (scheme, host, port, path, first value of each
query key, and its three error texts) and new_request (path, url path, query)
with Go. It found the postgres multi-host gap fixed in std/url.

## 2026-10-23: perf: query_parts reads a plain query in place

- Kind: perf
- Commit: this commit
- Found by: XO_PROF=cpu of http.new_request (query_parts was 18% of it)
- Go reference: net/url url.go parseQuery (go1.26.1)
- Test: std/native/http_test.xo "a plain query is read in place", internal/stdtest/testdata/corpus/url (TestStdCorpora), goldens http_form and http_router_paths

`http1.query_parts` counted the `&` bytes one at a time, searched each pair
with a string find, and ran every key and value through `neturl.unescape`
(a byte loop and a UTF-8 check each). It now finds `&` with
`scan.find_byte`, checks for a `;` once, and when the whole query has no
`%` or `+` and is valid UTF-8 (three word-at-a-time scans) every key and
value is a view of the query. `xo bench --ab`, 300k `new_request` calls on
four URLs with plain queries: 0.756 instructions and 0.821 wall against the
old code (156.6 to 128.7 ms), and against Go's `http.NewRequest` with
`URL.Query()` 0.827 instructions, wall within noise, peak memory 0.17;
the mixed row of 400k calls (two queries, one with `%20` and one with
`+`): 0.937 instructions, 0.98 wall, Go 0.722 instructions, 0.704 wall.
bench/results/query-parts-2026-10-23.md.

## 2026-10-23: perf: new_request and parse_url parse the URL once, and url_parse scans a word at a time

- Kind: perf
- Commit: this commit
- Found by: XO_PROF=cpu of http.new_request (url_parts was 47% of it, called twice)
- Go reference: net/url url.go Parse (go1.26.1); http.NewRequest
- Test: internal/stdtest/testdata/corpus/url (TestStdCorpora), golden http_router

`new_request` and `parse_url` called `http1.url_parts` twice for one URL;
they now share one result. `neturl.url_parse` finds the control-byte check
with `scan.ctl_at`, the query with `scan.find_byte`, and the path's escape
with `scan.find_byte` instead of per-byte loops, and the raw query is a
view. `xo bench --ab` of 400k `new_request` calls on four URLs: 2.94 G to
2.06 G instructions (0.699) and 164 ms to 114 ms for the parse-once change,
then 2.06 G to 1.83 G (0.890, wall 0.882) for the scans. Against Go's
`http.NewRequest` the same row is 0.779 of its instructions and 0.838 of
its wall time (bench/results/url-parse-2026-10-23.md).

## 2026-10-23: perf: a router's path parameters skip the range clamp

- Kind: perf
- Commit: this commit
- Found by: Xo Lang 3's router dispatch row (three routes, 200,000 dispatches) against Go's ServeMux
- Go reference: net/http ServeMux.PathValue (a substring of the path)
- Test: none (same output; the dispatch row prints the same checksum before and after)

`bind_in` binds a parameter with `raw.str_cut` (the bounds are the segment
bounds already checked) instead of `raw.str_slice`, which clamped both ends
again. Dispatch of a prepared request: 905 M to 864 M instructions,
`xo bench --ab` instructions 0.954 (interval 0.954 to 0.955), wall within
noise (0.968, n=10).

## 2026-10-22: perf: the HTTP date layout is parsed once

- Kind: perf
- Commit: 8ddf1bbe0
- Found by: bench/results/time-format-cache-variants-2026-10-22.md (the layout parse was 62% of a text-layout format)
- Go reference: none (Go's time.Format has no parsed layout type; this is the lazy const of decision 0332)
- Test: golden http_cookies (the Expires text), http_serve_content (Last-Modified)

`Cookie.display`'s Expires and the Last-Modified header format their date with
a lazy `const HTTP_DATE_LAYOUT: time.Layout` instead of parsing the layout
text on every call. Set-Cookie with an Expires over 300,000 cookies: 3,079 M
to 1,320 M instructions, `xo bench --ab` wall 0.427x (interval 0.403 to 0.465),
the same output.

## 2026-10-22: perf: a server's connection fibers no longer hold 2 MiB each of resident memory

- Kind: perf
- Commit: d08537802
- Found by: bench/perf/netgo comparison (CRUD server peak RSS at 1024 connections: Xo 2.1 to 2.3 GB, Go 66 to 78 MB)
- Go reference: none (goroutine stacks start small)
- Test: none (a memory figure of the Linux runtime: /proc/PID/smaps, gotchas/fiber-stacks-huge-pages.md)

Each fiber has a 64 MiB reserved stack. On a Linux with transparent huge
pages set to `always` (Docker Desktop's VM and the default of several
distributions) the first touch of a stack's top faulted in a whole 2 MiB
page, so every live connection cost 2 MiB of resident memory. The runtime
now marks fiber stacks MADV_NOHUGEPAGE: the CRUD server at 1024
connections holds 47 to 57 MB (64 connections: 21 MB against 158 MB), and
its throughput did not change within the run to run noise.

## 2026-10-21: perf: a large streamed write goes out as one chunk

- Kind: perf
- Commit: f0aae00e5
- Found by: bench/perf/tlsrate (TLS bulk over HTTP/1.1: Xo 220 MB/s against Go's 2,000 MB/s on the same TLS code; HTTP/2 downloads were at parity)
- Go reference: net/http response.Write through bufio.Writer.Write (a write larger than the buffer's room goes around an empty buffer)
- Test: internal/llvm/testdata/golden/http_stream (a 3000 byte write: one chunk bb8, not 800 and 3b8)

BodyWriter.write was bufio's WriteString: it filled a 2 KiB buffer and
sent a chunk (head, data, CRLF: three TLS records over TLS) per 2 KiB, so
a body written in 64 KiB pieces made 32 chunks each. It now follows
Write: a write larger than the room left goes out whole when the buffer
is empty (HTTP/1.1 one chunk, HTTP/2 DATA frames of the same data).

## 2026-10-21: fix: a streamed body's read error sticks

- Kind: fix
- Commit: b5d9c4c66
- Found by: review after the websocket close fix (the same Mutex.with pattern)
- Go reference: net/http body (a read error is returned again)
- Test: internal/llvm/testdata/golden/http_stream_body (bad chunk), http_multipart_stream

On the native backends, `BodyReader.read` after a failed read, and
`PartReader.next` or `read` after a failed one, read the connection
again instead of returning the same error.

## 2026-10-21: feature: BodyReader.multipart (multipart parts from the stream)

- Kind: feature
- Commit: 942699fbf
- Found by: decision 0310 phase 3
- Go reference: net/http Request.MultipartReader; mime/multipart Reader.NextPart and Part.Read; mime/quotedprintable (go1.26.1)
- Test: internal/llvm/testdata/golden/http_multipart_stream (native identical to the Go backend)

A `handle_stream` route can read a `multipart/form-data` body part by
part as it arrives: `b.multipart(req)` returns a `PartReader` whose
`next()` gives each part's name, file name, and headers
(`header_values` for repeated ones) and whose `read(max)` gives the
part's data, so an upload is never held in memory whole.

## 2026-10-21: feature: streamed request bodies over HTTP/2

- Kind: feature
- Commit: 8ac517e64
- Found by: decision 0310 phase 2
- Go reference: golang.org/x/net/http2 server (requestBody, the stream's inflow returned as the handler reads, RST_STREAM NO_ERROR for an unread body; go1.26.1's bundled h2_bundle.go)
- Test: internal/llvm/testdata/golden/http_stream_body_h2 (300,000 byte bodies over a 64 KiB stream window, small reads, a body read halfway and one not read; native identical to the Go backend)

A `handle_stream` route on an HTTPS server now reads an HTTP/2 request
body as its DATA frames arrive: the native server hands the request
over at its HEADERS and gives the stream's window back as the handler
reads, as net/http's.

## 2026-10-21: feature: Router.handle_stream (streamed request bodies)

- Kind: feature
- Commit: f2358842
- Found by: owner's request (2026-10-21), decision 0310
- Go reference: net/http's Request.Body (body, chunkedReader, expectContinueReader, chunkWriter.writeHeader's discard; go1.26.1)
- Test: internal/llvm/testdata/golden/http_stream_body (17 exchanges: Content-Length and chunked bodies read 3 bytes at a time, in parts as they arrive, read_all, unread bodies small and large, 100-continue read and unread, malformed chunks; native identical to the Go backend)

`r.handle_stream(pattern, fn(req, body) { ... })` calls the handler
before the body is read; `body.read(max)` and `body.read_all()` read it
as it arrives, as Go's `r.Body`. The native HTTP/1.1 server reads the
connection's input on demand, sends 100 Continue on the first read, and
after the handler discards an unread rest under 256 KiB or closes.

## 2026-10-21: feature: http.gzip_responses

- Kind: feature
- Commit: 4cddcc7b
- Found by: decision 0305 (approved by the owner, 2026-10-21)
- Go reference: none in Go's standard library; the rules of klauspost/compress gzhttp
- Test: internal/llvm/testdata/golden/http_gzip_responses

`r.wrap(http.gzip_responses())` compresses responses with gzip when the
request accepts it. It skips small bodies, compressed content types,
206s, and responses that already have a Content-Encoding. It adds
`Vary: Accept-Encoding`, weakens ETags, and compresses streamed bodies
through a Compressor that each flush reaches.
## 2026-10-21: feature: http.serve_content

- Kind: feature
- Commit: 5ff295e6
- Found by: owner's request (2026-10-21)
- Go reference: net/http ServeContent, serveContent, checkPreconditions, scanETag, parseRange (go1.26.1)
- Test: internal/llvm/testdata/golden/http_serve_content (35 requests: ranges, conditional requests, HEAD, content types; the native backends match the Go backend's net/http byte for byte, the multipart boundary aside)

`http.serve_content(req, name, modtime, content, headers)` returns the
response Go's ServeContent writes: Range requests (one range as 206
with Content-Range, several as multipart/byteranges), If-Match,
If-Unmodified-Since, If-None-Match, If-Modified-Since and If-Range
against modtime and the ETag in `headers`, 416 for a range outside the
content, and the Content-Type from `headers`, the name's extension, or
the content (decision 0306).

## 2026-10-21: feature: Request.client_ip behind trusted proxies

- Kind: feature
- Commit: b37efc91
- Found by: survey (client addresses behind load balancers; with Xo Lang 3)
- Go reference: net/netip (Prefix.Contains, Addr.Unmap); RFC 7239; the walk of chi's and gorilla's proxy headers middleware
- Test: internal/llvm/testdata/golden/http_client_ip (every backend)

`client_ip(trusted, header)`: the peer, or the rightmost address of the
named proxy header outside the trusted prefixes, with only that header
read and the first untrusted hop ending the walk (None when it is hidden,
unknown, or does not parse; reviewed with Xo Lang 3).

## 2026-10-21: feature: the client keeps HTTP/1.1 connections alive

- Kind: feature
- Commit: 04ea3e47
- Found by: per-line profile of bench/perf/httpclient (Xo Lang 3)
- Go reference: net/http Transport (getConn, tryPutIdleConn, persistConn.readLoop, shouldClose, isReplayable, shouldRetryRequest; go1.26.1)
- Test: internal/llvm/testdata/golden/http_client_keepalive (connections a raw server accepted, request by request, as the Go backend's); TestHTTP1ClientDiff (457 responses, llvm, go, arm64)

Natively, an HTTP/1.1 connection (plain or TLS) goes back to a pool
after a response read in full that leaves it open, and the next request
to the same scheme, address and server name takes it: at most 2 idle
per host, 100 in all, 90 s idle, as Transport's defaults. A response
with Connection: close, an HTTP/1.0 one without keep-alive, a body that
ends at EOF, or a 101 closes it; a connection the server closed while
idle is dropped when taken, and a replayable request that met a dead
pooled connection is sent once more on a new one. The client bench's
HTTP/1.1 workloads against a keep-alive server: 1,119M to 520M
instructions for 3000 requests (decision 0303).

## 2026-10-21: fix: the native client reads responses as net/http does

- Kind: fix
- Commit: c9dad995
- Found by: differential test against Go
- Go reference: net/http ReadResponse, readTransfer (parseTransferEncoding, fixLength, fixTrailer, shouldClose), internal/chunked.go; net/textproto readMIMEHeader (go1.26.1)
- Test: internal/llvm/testdata/golden/http_client_responses (349 raw responses: net/http's parsing cases and 300 random header blocks; arm64, LLVM, and the Go backend agree); internal/llvm TestHTTP1ClientDiff's 457 random responses now agree with the Go backend on every one

The native HTTP/1.1 client was lenient where Go's is strict, and
reported other texts. It took a bad or negative Content-Length, two
different ones, or one like `2, 2`; a Transfer-Encoding other than
chunked; a field line without a colon, with an empty or invalid name,
or with a control byte; and kept only the first line of a folded field.
Each is now Go's error (`net/http: HTTP/1.x transport connection
broken: bad Content-Length "x"`, `unsupported transfer encoding:
"gzip"`, `malformed MIME header line: ...`), a folded field is joined
with a space, equal Content-Length fields read as one, a closing
HTTP/1.1 response has no `Connection` field (as net/http removes it),
and the body's errors (`unexpected EOF`, `invalid byte in chunk length`)
come without the request, as Go's body reads give them. An error text
keeps a zero byte of the line it quotes (it was cut there), a status
line's bytes are quoted as Go's %q (`"\xff"`), and a Location that
url.Parse rejects is Client.Do's `Get "URL": failed to parse Location
header ...`. On the Go backend, an error text quoting a field line with
bytes that are not UTF-8 now has U+FFFD for them (decision 0259), as
natively. TestHTTP1ClientDiff now holds every backend to the Go
backend's output on all 457 of its responses (testdata/http1_client.txt
is the Go backend's).

## 2026-10-21: speedup: Router matching without a string per path segment

- Kind: speedup
- Commit: 73612e39
- Found by: per-line callgrind of bench/perf/http (Xo Lang 3)
- Go reference: none
- Test: internal/llvm/testdata/golden/http_router_paths (124 method and path cases, the same answers as before the change)

Natively, a request path without escapes is matched against the routes
where it is: its segments' offsets are found once and each route's
literals compared in place, so no segment strings or unescaped copies
are made (a path with escapes is matched as before). The plain HTTP
server's router code took 177 fewer instructions a request (callgrind,
arm64).

## 2026-10-21: fix: a request's repeated Set-Cookie fields

- Kind: fix
- Commit: a6a1e92a
- Found by: differential test against Go
- Go reference: net/http request parsing (readRequest, textproto ReadMIMEHeader) as the Go backend's fieldView shows it (go1.26.1)
- Test: internal/llvm/testdata/golden/http_header_fields (a request with two Set-Cookie fields); 467 raw requests (net/textproto and net/http parsing cases and 400 random header blocks) gave the same status, header Map, and body natively as on the Go backend

The native servers (HTTP/1.1 and HTTP/2) joined a request's repeated
Set-Cookie fields with ", " in `headers`; decision 0288 keeps the first,
as the Go backend and the client do (`header_values` gives each).

## 2026-10-21: fix: parse_url's host and fragment checks and error texts

- Kind: fix
- Commit: b2ef88de
- Found by: differential test against Go
- Go reference: net/url Parse, parseHost, unescape (encodeHost, encodeZone), setFragment (go1.26.1)
- Test: std/native/http_test.xo (1,586 URLs: url_test.go's inputs and 1,500 seeded random ones, with the Go backend's results)

Natively, `parse_url` accepted 11 URLs Go rejects (a bad escape in the
fragment, which Go's setFragment checks) and rejected an IPv6 literal
with an escaped zone Go accepts (`[fe80::1%25%65%6e%30]`, RFC 6874), and
every bad host was `invalid host "..."` instead of Go's reason (`invalid
port ":0x" after host`, `missing ']' in host`, `invalid character " "
in host name`, netip's text for a bad IPv6 literal). The native host
parser is now a port of Go's parseHost; the same texts reach an x509
certificate's URI name errors.

## 2026-10-20: feature: header fields with repeated names; fix: Set-Cookie

- Kind: feature
- Commit: 33fec016
- Found by: survey
- Go reference: net/http Header.Add, Header.Values, SetCookie, Response.Cookies (go1.26.1)
- Test: internal/llvm/testdata/golden/http_header_fields (HTTP/1.1 and HTTP/2; arm64, LLVM, and the Go backend agree)

`header_values` and `add_header` on Request and Response, and
`Response.with_cookie` and `cookies` (decision 0288, part 2): several
fields of one name are sent and received each. A fix with it: a client
response with several `Set-Cookie` fields was one value joined with ", "
(which `Expires` dates also contain); `headers` now shows the first, and
`header_values` or `cookies()` give all. The HTTP/2 client also kept the
last of a repeated field in the Map instead of joining them.

## 2026-10-20: feature: cookies

- Kind: feature
- Commit: 54da082a
- Found by: survey
- Go reference: net/http/cookie.go Cookie.String, ParseCookie, ParseSetCookie, readCookies, Request.Cookie, Cookies, AddCookie (go1.26.1)
- Test: internal/llvm/testdata/golden/http_cookies (the inputs of Go's cookie_test.go tables; arm64, LLVM, and the Go backend's net/http agree); std/native/http_test.xo (Go's TestCookieSanitizeValue, TestCookieSanitizePath, writeSetCookiesTests' domains and names)

`http.Cookie` with `display()` (the Set-Cookie value), `parse_cookie`,
`parse_set_cookie`, and `Request.cookie`, `cookies`, and `with_cookie`
(decision 0288, part 1). Bytes and domains Go drops with a log line are
dropped silently.
## 2026-10-20: change: form() parses the Content-Type as Go does

- Kind: change
- Commit: 11afca47
- Found by: review (Xo Lang 3)
- Go reference: net/http/request.go parsePostForm, TestParseFormUnknownContentType (go1.26.1)
- Test: std/native/http_test.xo (go TestParseFormUnknownContentType); internal/llvm/testdata/golden/http_form

`req.form()` reads the media type with `mime.parse_media_type`, so a
malformed Content-Type (`text/plain; boundary=`) is now an error with
mime's text, where it was an empty form; a well formed one behaves as
before.

## 2026-10-20: port: Request.multipart_form

- Kind: port
- Commit: 4de48c2e
- Found by: survey
- Go reference: net/http/request.go ParseMultipartForm, multipartReader (go1.26.1)
- Test: internal/llvm/testdata/golden/multipart_basic

`req.multipart_form()` reads a `multipart/form-data` body as a
`multipart.Form` with Go's Content-Type checks and error texts (decision
0282).

## 2026-10-20: fix: the client sends a URL's query as given

- Kind: fix
- Commit: 361a427c
- Found by: survey
- Go reference: net/http/client.go, net/url URL.RawQuery (go1.26.1)
- Test: internal/llvm/testdata/golden/http_form (repeated keys and their order); internal/llvm/testdata/golden/http_tls (HTTP/2)

The client rebuilt a request's query from `url.query`, a map holding one
value per key, so `client.get("http://h/s?q=a&q=b")` sent only `q=a`. It
now sends the query as given unless `url.query` was changed.

## 2026-10-20: feature: Request.form and Request.query_all

- Kind: feature
- Commit: e2be349f
- Found by: survey
- Go reference: net/http/request.go ParseForm, PostForm; net/url URL.Query (go1.26.1)
- Test: std/native/http_test.xo (Go's TestParseFormQuery, TestParseFormQueryMethods, TestParseFormUnknownContentType, TestParseFormSemicolonSeparator); internal/llvm/testdata/golden/http_form

`req.form()` parses an `application/x-www-form-urlencoded` body into
`url.Values`, and `req.query_all(name)` returns every value of a repeated
query key; the server keeps each request's raw query for it, over HTTP/1.1
and HTTP/2.

## 2026-11-06: feature: Client.with_server_name, with_verify_conn, tls_options and Request.with_host

- Kind: feature
- Commit: this commit
- Found by: Xo Azure 1 (azidentity's Service Fabric thumbprint pin and the workload identity token proxy), decision 0541
- Go reference: tls.Config.ServerName and VerifyConnection, http.Request.Host
- Test: golden tls_verify_conn (go, arm64, llvm)
- Shipped in: not yet released

A client can set the TLS server name (SNI and the verified name), check the server's certificates after the handshake and before
any request byte, and send a Host that differs from the URL's. A client with a server name or hook has its own pooled connections.

## 2026-11-07: feature: Client.with_verify, and with_roots keeps the server name and hook

- Kind: feature
- Commit: this commit
- Found by: Xo Azure 1 (azidentity's Service Fabric endpoint: self signed, known only by its SHA-1 thumbprint), decision 0541
- Go reference: tls.Config.InsecureSkipVerify with VerifyConnection
- Test: golden tls_verify_conn (go, arm64, llvm)
- Shipped in: not yet released

`client.with_verify(tls.Verify.None)` skips the chain and name checks, and `ChainOnly` skips the name; a `None` client without a
`with_verify_conn` pin refuses every connection. `tls_options()` reports the mode. `with_roots` called after `with_server_name`,
`with_verify_conn` or `with_verify` no longer drops them.

## 2026-11-07: fix: an HTTP/2 request's host() is its :authority

- Kind: fix
- Commit: this commit
- Found by: golden tls_verify_conn (decision 0541): the native HTTP/2 server answered "" for Request.host()
- Go reference: net/http's Request.Host is the :authority of an HTTP/2 request
- Test: golden tls_verify_conn
- Shipped in: not yet released

The native server took host() from the target's URL host, empty for an ordinary request, instead of the :authority (or Host) it had parsed.

## 2026-11-07: security: with_verify, with_verify_conn, with_server_name and with_cert did nothing on wasm for a default client

- Kind: security
- Commit: this commit
- Found by: lead tier 57, TestWasmCommandGoldens tls_verify_conn (decision 0541): on wasm the Verify.None and pin cases answered "certificate refused"
- Go reference: net/http Transport with a tls.Config (InsecureSkipVerify, VerifyConnection, ServerName)
- Test: golden tls_verify_conn on wasm ("none wrong pin" fails with a pin mismatch and delivers nothing, as on native)
- Shipped in: not yet released (main only, from 4f1c83115 to this commit; no release holds it)

A client with the default roots has no roots record on wasm, and the four Client methods returned it unchanged. A `with_verify_conn` pin or hook set on such a client was therefore never enforced, which fails open (the connection kept the default full verification, so it was not weaker than the default, but the extra check the caller asked for did not run), and a server name or Verify.None was ignored. They now start from the system's roots with no certificates, which is what a native default client reports.

## 2026-12-08: security: an HTTP/2 client bounds the response header list

- Kind: security
- Commit: this commit
- Found by: ds-1's x/net/http2 transport_test.go port (task #1798): TestTransportChecksResponseHeaderListSize's 10 MiB list was accepted (task #1800)
- Go reference: x/net/http2 v0.63.0 Transport.maxHeaderListSize, Framer.readMetaFrame (MetaHeadersFrame.Truncated), handleResponse's errResponseHeaderListSize
- Test: native/http "an HTTP/2 response header list past 10 MiB fails" and "with_max_response_header_bytes bounds an HTTP/2 response header list"; native/llrt/hpack "maxlist bounds the decoded header list and keeps the table in step"
- Shipped in: every release with the HTTP/2 client; the first was not traced

The HTTP/2 client capped each decoded name and value but not the header list, and `with_max_response_header_bytes` bounded only an HTTP/1 head. A server could send a 7 KB block of one-byte indexes into a large dynamic table entry that decoded to far more than the 10 MiB the client advertised (each index into a 4 KiB entry adds 4 KiB), and the client buffered it all. The HPACK decoder now counts the list as RFC 9113 does (name, value and 32 a field) and, past the cap, keeps decoding for the table but keeps no more fields; the response then fails with Go's stream error, `stream error: stream ID N; PROTOCOL_ERROR; http2: response header list larger than advertised limit`. The cap is `with_max_response_header_bytes` plus 320 (Go's adjustHTTP1MaxHeaderSize), or Go's 10 MiB when unset, and the client's SETTINGS_MAX_HEADER_LIST_SIZE now says it. A trailer past the cap keeps the fields within it, as Go's processTrailers. A DATA frame past the client's max frame size was already a connection error ("http2: frame too large"); its test is a guard.

## 2026-12-08: fix: an HTTP/2 client fails the stream on an invalid response trailer

- Kind: fix
- Commit: this commit
- Found by: ds-1's x/net/http2 transport_test.go port (task #1798): TestTransportInvalidTrailer_* in one HEADERS frame read the body as Ok (task #1799)
- Go reference: x/net/http2 v0.63.0 Framer.readMetaFrame and checkPseudos (HeaderFieldNameError, HeaderFieldValueError, PseudoHeaderError)
- Test: native/http "an invalid response trailer fails the body's read" (the six TestTransportInvalidTrailer cases, one frame and split)
- Shipped in: earlier releases with HTTP/2 response trailers (decision 0433); the first release that holds them was not traced

A response trailer with a pseudo-header (`:colon`), an empty or upper case name, or a value with a control byte (a newline) sent in a single HEADERS frame was dropped without a word: `ClientStream.trailers()` left it out and the body read ended Ok. The read now fails with Go's stream error, `stream error: stream ID N; PROTOCOL_ERROR; invalid pseudo-header ":colon"` (or `invalid header field name "Capital"`, `invalid header field value for "x"`), as x/net/http2's Transport fails the stream. The same block split across a CONTINUATION frame now gives the same error.

## 2026-12-16: feature: a Request and a Response say their HTTP version, and a Request its matched pattern

- Kind: feature
- Commit: this commit
- Go reference: net/http go1.26.11 Request.Proto, ProtoMajor, ProtoMinor, Pattern; Response.Proto, ProtoMajor, ProtoMinor
- Test: native/http TestPathValueAndPattern (pattern), TestTransportServerProtocols (now reads req.proto() and checks resp.proto(), as Go's reads r.Proto), the wire rows for HTTP/1.0 and HTTP/1.1, and "a client's response says the status line's version"
- Shipped in: unreleased (task #2349)

`Request.proto()`, `proto_major()` and `proto_minor()` give the version a server's request came over ("HTTP/1.0", "HTTP/1.1", "HTTP/2.0"), and `Response.proto()` and the same pair give a client's response's (2.0 over HTTP/2, else the status line's). A request or response the program builds is HTTP/1.1, as Go's NewRequest. `Request.pattern()` is the Router pattern that matched, as Go 1.23's r.Pattern, "" outside a Router's handler.

## 2026-12-16: feature: Client.with_compression and Response.uncompressed

- Kind: feature
- Commit: this commit
- Go reference: net/http go1.26.11 Transport.DisableCompression, Response.Uncompressed (x/net/http2 Transport.DisableCompression)
- Test: native/http TestH12_AutoGzip, TestH12_AutoGzip_Disabled and TestH12_AutoGzipWithDumpResponse, over HTTP/1 and HTTP/2
- Shipped in: unreleased (task #2349)

`Client.with_compression(false)` sends no Accept-Encoding: gzip of its own and hands back a gzip body as sent, over HTTP/1, HTTP/2 and wasi:http. `Response.uncompressed()` is true when the client asked for gzip and decoded the body.

## 2026-12-16: feature: a proxy CONNECT carries the client's fields, and Go's User-Agent

- Kind: feature
- Commit: this commit
- Go reference: net/http go1.26.11 Transport.ProxyConnectHeader, GetProxyConnectHeader, and dialConn's CONNECT (Request.write: Host, User-Agent, the rest sorted)
- Test: native/http TestTransportProxyConnectHeader and TestTransportProxyGetConnectHeader (the whole CONNECT head, five rows, and the func's error)
- Shipped in: unreleased (task #2349)

`Client.with_proxy_connect_header(h)` and `with_proxy_connect_header_func(f)` set the fields of an https request's CONNECT to its proxy. Every CONNECT now also sends `User-Agent: Go-http-client/1.1` after Host, as Go's does (before, std sent none); a User-Agent in the fields replaces it, and an empty one sends none.

## 2026-12-16: feature: Client.with_keep_alives

- Kind: feature
- Commit: this commit
- Go reference: net/http go1.26.11 Transport.DisableKeepAlives
- Test: native/http TestTransportRespectRequestWantsClose, all four rows (with TestTransportConnectionCloseOnRequestDisableKeepAlive's)
- Shipped in: unreleased (task #2349)

`Client.with_keep_alives(false)` sends `Connection: close` on each request that names no Connection of its own, once, so no connection is reused.

## 2026-12-16: feature: ReverseProxy.with_error_handler

- Kind: feature
- Commit: this commit
- Go reference: net/http/httputil go1.26.11 ReverseProxy.ErrorHandler
- Test: corpus httputilgotests TestReverseProxyErrorHandler (default 502, the handler's 418 with the outgoing path and a Connect error, an invalid Upgrade as Protocol)
- Shipped in: unreleased (task #2349)

`ReverseProxy.with_error_handler(f)` answers a failure to reach the target with f's response, given the outgoing request and the client's error; a client's invalid Upgrade reaches it as a Protocol error. Without it the proxy logs `http: proxy error` and answers 502 (504 on a timeout), as before.

## 2026-12-16: feature: TraceEvent Got1xxResponse, Wait100Continue, WroteHeaderField

- Kind: feature
- Commit: this commit
- Go reference: net/http/httptrace go1.26.11 ClientTrace.Got1xxResponse, Wait100Continue, WroteHeaderField
- Test: corpus http1transport TestTransportDoesNotLimitDelivered1xxResponses (with the fields and an expect-continue POST); golden http_client_trace
- Shipped in: unreleased (task #2349)

Three new `TraceEvent` variants on HTTP/1.1: `Got1xxResponse(code, headers)` for each interim response but 101 (a 100 Continue too), `Wait100Continue` when an expect-continue head is written, and `WroteHeaderField(key, values)` for each field of the head in write order, before `WroteHeaders`. An exhaustive `match` on `TraceEvent` needs their arms.

## 2026-12-16: feature: Client.with_response_header_timeout and with_tls_handshake_timeout

- Kind: feature
- Commit: this commit
- Go reference: net/http go1.26.11 Transport.ResponseHeaderTimeout, Transport.TLSHandshakeTimeout
- Test: corpus http1transport TestTransportResponseHeaderTimeout (with a body slower than the limit), TestTransportTLSHandshakeTimeout
- Shipped in: unreleased (task #2349)

`Client.with_response_header_timeout(d)` bounds the wait for the response's head once the request is written (HTTP/1.1); `Client.with_tls_handshake_timeout(d)` bounds a new connection's TLS handshake. Past either the request fails as `ClientErr.Timeout`; the request's own timeout still bounds the whole call.

## 2026-12-16: feature: Client.with_idle_conn_timeout

- Kind: feature
- Commit: this commit
- Go reference: net/http go1.26.11 Transport.IdleConnTimeout; x/net/http2 Transport.IdleConnTimeout
- Test: corpus http1transport TestTransportIdleConnTimeout (HTTP/1.1 and h2c)
- Shipped in: unreleased (task #2349)

`Client.with_idle_conn_timeout(d)`: a pooled connection idle longer than d is closed instead of serving this client's next request. The pool's own 90 s limit still ends every idle connection, so a longer d acts as 90 s.

## 2026-12-16: feature: Server.with_write_timeout

- Kind: feature
- Commit: this commit
- Go reference: net/http go1.26.11 Server.WriteTimeout
- Test: corpus httptail4 TestServerWriteTimeout, TestWriteDeadlineExtendedOnNewRequest
- Shipped in: unreleased (task #2349)

`Server.with_write_timeout(d)` bounds the writes of each response from its request's head on (HTTP/1.1): a write past it fails and the connection closes. Each request on a kept-alive connection starts its own limit; a connection handed off (a WebSocket upgrade) leaves it.
