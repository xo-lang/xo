# std/websocket changes

## 2026-12-16: feature: dial through an HTTP or SOCKS5 proxy (task #2352)

- Kind: feature
- Commit: this push
- Found by: the field-level std audit (owner decision 931, task #2343): websocket.Dialer.Proxy was a gap
- Go reference: github.com/gorilla/websocket v1.5.3 proxy.go (httpProxyDialer), x_net_proxy.go (FromURL, SOCKS5 from golang.org/x/net/proxy), client.go hostPortNoPort
- Change: `dial(..., proxy: http.Url? = None)`: an http proxy gets Go's CONNECT request (Host, Go's User-Agent, Proxy-Authorization: Basic with a password) and a non-200 fails with its reason phrase; a socks5 proxy gets x/net/proxy's greeting, RFC 1929 authentication and CONNECT with its error texts; another scheme is `proxy: unknown scheme: S`
- Test: websocket_test.xo "dial goes through an HTTP proxy's CONNECT, ..." (gorilla's TestProxyDial and TestProxyAuthorizationDial, the CONNECT head byte for byte), "a proxy that refuses the CONNECT fails the dial with its reason, ...", "dial goes through a SOCKS5 proxy, ..." (gorilla's TestSocksProxyDial)
- Timing: none (no proxy: the direct dial as before)
- Shipped in: not yet released

## 2026-12-11: test: the hostile-server reference applies the UTF-8 rule (task #2012)

- Kind: test
- Commit: this commit
- Why: the client property of task #1603 failed on seed 1 case 1240
  (ds-3, batch 10): a header bit made the first fragment of a text
  message, cut mid-rune, a whole message. gorilla read it as text;
  std/websocket closed with 1007, its documented rule (a text message's
  data is UTF-8; decision 0313). The reference's decode mode already
  applied that rule; its client mode did not.
- What: internal/goref/websocket's client mode ends its answer at a text
  message that is not UTF-8, as decode does. No library change. The
  failing case is kept as a corpus file with the corrected answer, and
  the interop run.sh names the #1603 property and fails with a plain
  line when a property name matches no test.
- Test: std/testdata/fuzz/std_websocket_s_client_reads_the_messages_gorilla_s_does_from_one_hostile_server_task_1603_/52caa697cfbfebb1

## 2026-12-08: test: the 23 cite-only tests are named in the test header (task #1780)

- Kind: test
- Commit: this commit
- Why: gotestparity counts a test named anywhere in std's _test.xo
  files; the 23 reasons lived in std/changes/websocket.md and
  notes/ds-1/1731-missing-split.md, which it does not read.
- What: std/websocket_test.xo now carries a "Cite only, with reasons"
  block, one line per gorilla test naming the missing API (Dialer
  options, WriteBufferPool, the deprecated accessors, CloseError and
  panic behavior, and the subprotocol selection rule). The API surface
  was confirmed with xo symbols --dir=std (quoted in
  notes/ds-1/1780-split.md).
- Result: gotestparity -module websocket reports 38 of 38 named, 0
  missing (was 15 of 38). The module's tests still pass (28 passed, 7
  skipped without --real).

## 2026-12-08: test: the dial, prepared-message and address tests carry gorilla's names (task #1731)

- Kind: test
- Commit: this commit
- Found by: task #1731 (15 of 38 tests named, 23 missing)
- Go reference: gorilla/websocket v1.5.3's TestDial, TestPreparedMessage and TestAddrs over std/net
  loopback
- Test: std/websocket_test.xo (35 tests, arm64 and llvm); gotestparity now reports 15 of 38 tests
  named (23 missing, 33 cases)
- Skipped, with reasons (the split is in ~/xo-lead/notes/ds-1/1731-missing-split.md): the Dialer's
  proxy, cookie jar, TLS, context, timeout and custom-dial options; TestSubprotocols (gorilla selects
  by the server's order, std by the client's, its documented rule); the write buffer pool and
  deprecated connection accessors; CloseError's fields and the panic tests (std returns WsErr, never
  panics)

## 2026-12-08: fix: the next message writer closes the previous one, as gorilla (task #1731)

- Kind: fix
- Commit: this commit
- Found by: task #1731 (gorilla's TestWriteAfterMessageWriterClose run against std)
- Go reference: gorilla/websocket v1.5.3's NextWriter: "The previous message writer is flushed and
  closed"
- Test: std/websocket_test.xo "a message writer is closed by close and by the next writer"; the
  messages TestEOFWithinFrame, TestEOFBeforeFinalFrame, TestReadLimit, TestCloseFrameBeforeFinalMessageFrame
  and TestWriteAfterMessageWriterClose now run through the peer helpers (35 tests, arm64 and llvm)
- Behavior: MsgWriter's state moved into the connection (MsgState.id), so writer() flushes and closes
  the open writer and a later write to it is "write closed"; gotestparity now reports 12 of 36 tests
  named (24 missing, 34 cases)

## 2026-12-08: test: the dial refusals, subprotocol-free handshake and origin checks as gorilla's (task #1731)

- Kind: test
- Commit: this commit
- Found by: task #1731 (Go unit-test parity: 1 of 33 tests named, 32 missing)
- Go reference: gorilla/websocket v1.5.3's TestDialBadScheme, TestDialBadOrigin, TestDialBadHeader,
  TestIsWebSocketUpgrade, TestCheckSameOrigin and TestJoinMessages
- Test: std/websocket_test.xo (30 tests, --std-module=websocket --real), passing on arm64 and LLVM;
  gotestparity now reports 7 of 34 tests named (27 missing, 37 cases)
- Skipped, with reasons: gorilla's unexported helpers (hostPortNoPort, equalASCIIFold,
  tokenListContainsValue, isValidChallengeKey, parseExtensions, the mask and bufio internals) and its
  Go-only API (JSON helpers, CloseError types, panics, the Dialer's proxy/TLS/context options,
  Subprotocols' header parser), none of which std/websocket exports

## 2026-12-06: test: the hostile-server property draws the wire harness's cases; TestWsFuzz retired (task #1603)

- Kind: test
- Commit: this push
- Found by: decision 0764 stage F's harness retirement (task #1519, then #1603)
- Go reference: gorilla/websocket v1.5.3's client (internal/goref/websocket's `client` kind, now reading every message until its error and with the harness's 1 MiB read limit), internal/goref/websocket
- Test: std/websocket_test.xo "std/websocket's client reads the messages gorilla's does from one hostile server (task #1603)": 1,000 cases on each of seeds 1 to 6 pass on the Mac; 5,000 on each of seeds 1 to 4 pass on host 2 (linux/arm64, XO_TEST_CACHE=off)
- Timing: none
- Shipped in: not yet released

The generator is TestWsFuzz's: 0 to 4 messages (text or binary, at the
0, 125, 126, 64 KiB and 1 MiB edges, split into 1 to 4 frames with pings
and pongs between), a close frame with a valid or invalid code and a
reason, and a third of the cases changed (a reserved bit, an opcode, a
masked frame, a continuation first, a new message inside a fragmented
one, a long or fragmented control frame, a length's form, a hostile
length, a cut, a header byte's bit). The answer is every message read
until the first error (no error text is compared, decision 0764). Two
narrowings keep the comparison exact: text payloads are always valid
UTF-8 and a cut skips text frames, because std/websocket fails fast on
text that is not UTF-8 where gorilla reads on (the harness's
wsfUTF8Rule and wsfMayFailEarly); that class stays in this module's
tests. TestWsFuzz, scripts/wsdiff and its stdproven line go.

## 2026-12-05: test: the peer's close order leaves the client's port free (task #1588)

- Kind: test
- Commit: this push
- Found by: task #1588: a 5,000-case run of a peer property took the Mac's outgoing connects down, thousands of client ephemeral ports in TIME_WAIT
- Go reference: none (the order of the two closes)
- Test: std/websocket_test.xo "std/websocket's client reads the message gorilla's does from one hostile server (task #1519)": 200 cases leave no loopback TIME_WAIT entry (201 before), and with --ref only the reference's own pair is left
- Timing: none
- Shipped in: not yet released

The script wrote the answer and then read until the client closed, so the
client was always the first to close and its ephemeral port sat in
TIME_WAIT (15 s on the Mac). The script now half-closes its side and
returns, so the helper's close comes first: the client's own close is
passive, and the client reads to the end before it closes.
internal/goref/websocket's replay half-closes the same way. The symptom
and the rule are knowledgebase/gotchas/loopback-test-server-close-first.md
(ds-1's std/dns fix, task #1582).

## 2026-12-05: test: the client's handshake and first message as a peer property (task #1519)

- Kind: test
- Commit: this commit
- Found by: task #1519 (decision 0764 item 9's peer references; the first user of std/testing's peer_listen/peer_serve)
- Go reference: github.com/gorilla/websocket v1.5.3 Dialer.Dial and ReadMessage (internal/goref/websocket's "client", replaying the served frames on its own loopback listener)
- Test: std/websocket_test.xo "std/websocket's client reads the message gorilla's does from one hostile server (task #1519)"
- Shipped in: not yet released
- Timing: none

The property draws the post-handshake bytes a hostile server sends, runs
std/websocket's dial and read against a peer_serve script that answers the
handshake for the client's own key, and asks gorilla's Dialer and
ReadMessage for its answer over the same bytes.

## 2026-12-04: test: the frames and errors of gorilla/websocket v1.5.3 as a property (task #1407)

- Kind: test
- Commit: this commit
- Found by: task #1407 (the std test gaps; gorilla's WriteMessage and ReadMessage over a fake connection)
- Go reference: github.com/gorilla/websocket v1.5.3 conn.go (WriteMessage, ReadMessage, the frame validation in advanceFrame) and its CloseError texts
- Test: std/websocket_test.xo "std/websocket reads frames as gorilla's ReadMessage" and "std/websocket writes frames as gorilla's WriteMessage" (internal/goref/websocket over a fake net.Conn, 5000 cases x seeds 1-4)
- Shipped in: not yet released
- Timing: none

The property generates client frame streams (text and binary messages, fragmented ones, a ping between fragments, close frames with codes and reasons, bad MASK, unknown opcodes, a control frame over 125 bytes and text that is not UTF-8) and compares what read() gives against gorilla's ReadMessage, and generates messages at the frame length boundaries (125, 126, 65535, 65536 and 70000 bytes) and compares the bytes written against gorilla's WriteMessage. The reference applies std/websocket's documented rule that a text message is UTF-8: gorilla leaves that check to the application, so the reference makes it too. The connection is a fake net.Conn, not a pipe, so neither side can block on a peer.

## 2026-12-04: test: RFC 6455's frame rules from a raw peer

- Kind: test
- Commit: this commit
- Found by: task #1362 (std test gaps)
- Go reference: gorilla/websocket v1.5.3 (conn.go's frame checks and their error texts) and RFC 6455 sections 5.1 to 5.7 and 7.4; the Autobahn case list
- Test: std/websocket_test.xo "the 7-bit, 16-bit and 64-bit lengths at their edges", "a control frame over 125 bytes or not final is refused", "an unknown opcode, RSV2 or RSV3 with no extension, and a stray continuation are refused", "a ping between a message's fragments is answered", "invalid UTF-8 in a text message closes with 1007", "the close codes that may not be sent are refused", "a client's frame must be masked and a server's must not"
- Shipped in: not yet released

A raw socket writes frames to this module's own upgrade handler, so each
rule's refusal is pinned by gorilla's error text and the close code answered
(1002, or 1007 for text that is not UTF-8): control frames over 125 bytes or
not final, opcodes outside 0 to 2 and 8 to 10, RSV2 and RSV3 with no
extension, a continuation with no message, a new data frame before the last
one's FIN, and an unmasked client frame. A masked frame from a server is
refused by the client. A ping between two fragments is answered with its
pong and the message completes, and the 7-bit, 16-bit and 64-bit lengths
carry 125, 126, 65535 and 65536 bytes. Close codes 0 to 999, 1004 to 1006,
1015 and 1016 to 2999 are refused and 1000 to 1013, 3000 to 4999 answered,
and a close reason that is not UTF-8 is refused. A one-byte close payload is
not refused here (reported with xw ask, task #1362), so its row is left out.

## 2026-12-04: fix: a close frame with a 1-byte payload is a protocol error

- Kind: fix
- Commit: this push
- Found by: ds-2's RFC comparison (task #1362, ask #680; task #1364)
- Go reference: gorilla/websocket v1.5.3 conn.go advanceFrame reads a 1-byte close body as CloseNoStatusReceived (1005); RFC 6455 5.5.1 requires a present body to start with a 2-byte code, and the lead chose the RFC (ask #680)
- Behavior difference: such a frame is answered with close 1002 and read() returns `Protocol("close frame payload of 1 byte")`, where it returned `Closed(1005)`; differs from gorilla v1.5.3
- Test: std/websocket_test.xo "a close frame with a 1-byte payload is a protocol error answered with 1002 (RFC 6455 5.5.1, task #1364)" (Closed 1005 before, the 1002 reply after)
- Timing: none
- Shipped in: not yet released

## 2026-11-24: security: upgrade refuses an Origin on another port of the request's host

- Kind: security
- Commit: this push
- Found by: the owner's darwin/amd64 v0.55.1 evaluation, bug b112 (task #866)
- Go reference: gorilla/websocket v1.5.3 checkSameOrigin (`equalASCIIFold(u.Host, r.Host)`)
- Behavior difference: the Origin's host and port are compared with the request's Host as sent (`req.host()`, case folded), where host names alone were: a page served from another port of the same host (cookies are not scoped by port) gets 403, as from gorilla. std/ui's live socket and rooms rely on it. `origins` is unchanged
- Test: std/websocket_test.xo "an Origin on another port of the same host is refused, as gorilla's checkSameOrigin" (port 1 upgraded before, refused after)
- Timing: none
- Shipped in: not yet released

## 2026-11-23: fix: a server's passed deadline is recorded, so such a run replays

- Kind: fix
- Commit: this push
- Found by: 300 recordings of golden websocket_deadline on linux/arm64, 13 of which could not be replayed (task #774; found in task #768)
- Go reference: none (record and replay is Xo's; decision 0350)
- Behavior difference: none outside a recording or a replay. The server side of a WsConn answers a read or a write Timeout with no call when its deadline has already passed; a recording keeps that answer (`hc.past`) and a replay uses it, where it asked its own clock before
- Test: cmd/xo TestRecordReplayNativeWebsocketDeadlinePassed (fails before: the replay diverged at effect 17), darwin; golden websocket_deadline in TestRecordReplayNativeGoldens
- Timing: none (one more clock comparison's result written when recording)
- Shipped in: not yet released

## 2026-11-17: behavior: dial takes a permessage-deflate answer without client_no_context_takeover

- Kind: behavior
- Commit: this push
- Found by: the Autobahn TestSuite's client cases 12.1 to 12.5 and 13.1 (task #235, bench/results/websocket-autobahn-2026-11-17.md)
- Go reference: gorilla/websocket v1.5.3 client.go (errInvalidCompression unless both no_context_takeover parameters); RFC 7692 7.1.1.1
- Behavior difference: gorilla refuses the answer; std/websocket takes it, since this side never keeps context. An answer without server_no_context_takeover is still refused
- Test: std/websocket_test.xo "dial refuses a server that keeps context, and takes an answer that lets the client keep it" (fails before: the server_no_context_takeover only answer was refused), arm64 and LLVM; golden internal/gen websocket_deflate on the Go backend
- Timing: none (the handshake's header check only)
- Shipped in: not yet released

## 2026-11-17: feature: join (gorilla's JoinMessages)

- Kind: feature
- Commit: this push
- Found by: task #222 (std Proven; scripts/stdaudit/map.txt websocket gap row JoinMessages)
- Go reference: gorilla/websocket v1.5.3 join.go (joinReader), join_test.go (TestJoinMessages)
- Test: std/websocket_test.xo (gorilla's TestJoinMessages: nine messages read in chunks of 1 to 7 bytes, with and without a term; an empty message's term; the close as read's error), arm64 and LLVM; golden internal/gen websocket_join on the Go backend
- Timing: none (a new call; read and write unchanged)
- Shipped in: not yet released

`websocket.join(c, term)` reads c's messages as one stream of bytes, each
message's data followed by term; `Joined.read(max)` gives the next 1 to
max bytes and reads the next message when one is used up.

## 2026-11-17: feature: permessage-deflate (RFC 7692)

- Kind: feature
- Commit: this push
- Found by: task #235 (std Proven; scripts/stdaudit/map.txt websocket gap rows EnableWriteCompression, SetCompressionLevel, behavior.permessage_deflate)
- Go reference: gorilla/websocket v1.5.3 compression.go (compressNoContextTakeover, truncWriter, decompressNoContextTakeover), conn.go EnableWriteCompression and SetCompressionLevel, server.go and client.go EnableCompression and parseExtensions (errInvalidCompression)
- Test: std/websocket_test.xo (round trips of sizes, kinds, writer, prepared, levels and off; RSV1 on the wire and RFC 7692 7.2.3.1's "Hello" frame; RSV1 without agreement; TooBig after inflating; dial refusing context takeover), arm64 and LLVM; golden internal/gen websocket_deflate on the Go backend (a hand written server's compressed frame, the offer and the refused answer); interop with gorilla v1.5.3 EnableCompression both ways (arm64 and Go backends)
- Behavior difference: max_message caps a compressed message's inflated size; gorilla's read limit counts wire bytes
- Timing: none (opt in: compress is false by default and an uncompressed write or read is unchanged)
- Shipped in: not yet released

## 2026-11-16: feature: writer, prepared messages, on_close, addresses and is_upgrade

- Kind: feature
- Commit: this push
- Found by: task #89 (std Proven; scripts/stdaudit/map.txt websocket gap rows)
- Go reference: gorilla/websocket v1.5.3 conn.go NextWriter and messageWriter (4096 byte frames, defaultWriteBufferSize), prepared.go, SetCloseHandler, LocalAddr and RemoteAddr; util.go IsWebSocketUpgrade
- Test: std/websocket_test.xo (frames as bytes from a raw client, a writer's message read whole, prepared, addresses both sides, on_close replacing the reply, is_upgrade), arm64 and LLVM; golden internal/gen test_websocket_features on the Go backend
- Timing: none (new calls; write and read unchanged)
- Shipped in: not yet released

## 2026-11-16: fix: a 64-bit frame length with its top bit set is read limit exceeded, not a fault

- Kind: fix
- Commit: this push
- Found by: internal/stdtest TestWsFuzz seed 2 case 105 (task #90)
- Go reference: gorilla/websocket v1.5.3 conn.go setReadRemaining (a negative length is ErrReadLimit)
- Test: internal/stdtest TestWsLengthTopBit (faults on the old driver, passes now); TestWsFuzz seeds 2 to 4, 300 cases each, arm64 and llvm
- Timing: none (one byte compared before the length's shifts)
- Shipped in: not yet released

## 2026-11-04: fix: a message too big gets its close 1009, not a reset

- Kind: fix
- Commit: this push
- Found by: the owner's v0.36.0 evaluation (tests/10-tls-ws failed once in two runs; a hammer of 60 oversized messages saw 1006 on 8 and 34)
- Go reference: net/http server.go closeWriteAndWait (what hconn.linger_close does for 413 and 431); gorilla/websocket does not linger (44 and 38 of 60 in the evaluation)
- Test: bench/results/websocket-1009-linger-2026-11-04.md: Node's WebSocket client, 300 connections each at 2 and 8 MiB, 1006 on 18 and 29 before and 0 after (a golden would pass without the fix: Xo's client never sees the reset)
- Timing: none (only the close of a connection that broke the limit waits, until the peer closes or 500 ms)
- Shipped in: not yet released

After a server sends close 1009 it now stops sending and reads and drops
the rest of the oversized message (up to its declared length plus 64 KiB,
64 MiB at most) until the client closes or 500 ms pass, then closes. Before,
it closed with the rest unread, which sends a reset that can reach the
client before it reads the 1009.

## 2026-11-02: fix: a client frame's mask key was read from freed memory

- Kind: fix
- Commit: this commit
- Found by: Lang 1's race stress (websocket, websocket_stop, websocket_deadline, websocket_tls and http_reverse_proxy_ws built with --race on linux/arm64: a heap-use-after-free in WsConn.write_frame)
- Go reference: none
- Test: internal/llvm TestRaceStdNoUseAfterFree/websocket (a --race build reports the use after free before the fix)
- Timing: none
- Shipped in: v0.34.0 (88348f593, websocket.xo) through v0.35.0

A client's `write_frame` drew its four mask bytes into a fresh Bytes and
read them through its raw address in one expression, so the Bytes was
released before the read (gotchas/raw-address-outlives-bytes.md). The read
saw the drawn bytes as long as nothing reused the block, and any four bytes
are a valid mask, so no output showed it; a --race build reported it on
every client frame. The Bytes now stays alive past the read.

## 2026-10-30: feature: deadlines, on_ping, on_pong, pong

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-30 std survey (bench/survey-2026-10-30, gap 5,
  deadlines), decision 0430
- Go reference: gorilla/websocket v1.5 Conn.SetReadDeadline,
  SetWriteDeadline, SetPingHandler, SetPongHandler, and its writeFatal
- Test: internal/llvm/testdata/golden/websocket_deadline (native and Go
  backends)

`WsConn` has `set_deadline`, `set_read_deadline` and
`set_write_deadline(clock, t)`: a read or write past the deadline fails
with `Net(Timeout)`, and the error sticks for that direction. `on_ping`
and `on_pong` run a function for each ping or pong that `read` reads
(`on_ping` in place of the automatic pong, sent with the new `pong`), so a
keepalive can move the read deadline. A write error now sticks too, as in
gorilla: a frame may have gone out in part.

## 2026-10-30: fix: a stop waits for an upgraded connection on the Go backend

- Kind: fix
- Commit: this commit
- Found by: the backend gap survey of 2026-10-30 (bench/survey-2026-10-30/chathub: std 4.4 did not say whether an upgraded connection is in flight), then reading both backends
- Go reference: net/http Server.Shutdown (does not track hijacked connections); gorilla/websocket's examples close with 1001 on shutdown
- Test: internal/llvm/testdata/golden/websocket_stop (arm64, LLVM, Go parity): it printed `handler done: false` on the Go backend before the fix

A connection handed over by a 101 (`upgrade`, a proxied upgrade) is a
request in flight until its function returns (decision 0429). The native
backends already waited for it on a stop (hserve's srv_wait waits for
every connection that is not idle). The Go backend's `serve` stopped with
net/http's Shutdown, which forgets a hijacked connection, so `serve`
returned while the handler still ran. std/rt now counts the hand-over
functions and waits for them after Shutdown, within the same grace
period, then cancels them as the native backends do. Natively a
handed-over connection's reads (the WebSocket's and a proxied
upgrade's) no longer mark it idle, so a stop no longer closes one
blocked in `read()`: the handler decides, as on the Go backend (the
spec shows a background task that closes with 1001 at a stop). Timing: no hot path
changed (one WaitGroup Add and Done per upgrade); none measured.

## 2026-10-27: perf: masking runs a word at a time

- Kind: perf
- Commit: this commit
- Found by: bench/perf/websocket big at 1.55x gorilla, 2.8x its instructions (about 12 more a payload byte: the byte at a time mask and unmask loops)
- Go reference: github.com/gorilla/websocket mask.go maskBytes (a word at a time once aligned) (v1.5.3)
- Test: internal/llvm/testdata/golden/websocket and websocket_tls (arm64, LLVM); twincheck bench/perf/websocket; a differential against gorilla in both directions (an Xo client of gorilla's echo server, a gorilla client of an Xo echo server; binary and text messages of 0 to 200,003 bytes, 2, 4 and 10 byte length headers, text read in pieces at any key offset), 44 messages each, equal on arm64 and LLVM

On the native backends a client masked its payload, and either side
unmasked one, a byte at a time through a BytesBuilder; both now XOR
eight bytes at a time with the key repeated (rotated to where a piece
starts) and write the frame, header, key and payload, into one buffer.
Quiet --ab, 15 rounds, the parent's std as A: bench/perf/websocket big
wall 0.507 (0.503 to 0.509), instructions 0.223.

## 2026-10-21: fix: invalid UTF-8 in a text message fails at its fragment

- Kind: fix
- Commit: 1a6117d1b (per fragment), 5edde9467 (within one frame)
- Found by: the Autobahn run (cases 6.4.1 to 6.4.4 were NON-STRICT)
- Go reference: github.com/gorilla/websocket Conn.NextReader (the utf8 check of each fragment, gorilla's utf8 reader)
- Test: internal/llvm/testdata/golden/websocket (utf8 fail fast, utf8 split ok, utf8 split bad, utf8 unfinished); Autobahn 6.4.x

On the native backends, a text message was checked for UTF-8 only when
it was complete, so a bad byte in an early fragment was answered with
close 1007 at the end of the message. Each fragment is now checked as
it arrives (a character split across fragments is carried to the next
one), so the connection fails at the bad fragment. A text frame is also
checked in the pieces of it that arrive, so a bad sequence in the middle
of one frame fails before the rest of the frame is read.

## 2026-10-21: fix: a read after a close keeps the close error

- Kind: fix
- Commit: b5d9c4c66
- Found by: a flaky golden under load (TestGoldenRun/websocket, Xo lang 4's gate)
- Go reference: github.com/gorilla/websocket Conn.NextReader (readErr sticks)
- Test: internal/llvm/testdata/golden/websocket (bye_late: the close frame in a later segment than the message; failed 3 of 3 before, and 12 of 450 runs of the old golden under CPU load)

On the native backends, a read after the connection's close frame read
the connection again (an `unexpected EOF` close 1006, or a reset)
instead of giving the same close error, when the close frame had
arrived after the message before it; a failed send also forgot that a
close frame was sent.

## 2026-10-21: feature: wss:// in websocket.dial

- Kind: feature
- Commit: 9515923f
- Found by: decision 0313 stage 2
- Go reference: github.com/gorilla/websocket v1.5 Dialer (TLSClientConfig, the wss scheme's port 443)
- Test: internal/llvm/testdata/golden/websocket_tls (echo over TLS with the test CA as roots, the system roots refused, roots that are not PEM; native identical to the Go backend)

`websocket.dial(net, "wss://host/path", roots: pem)` connects over TLS
through std/tls's client and verifies the host against `roots`, or the
system's roots when none are given.

## 2026-10-21: feature: std/websocket

- Kind: feature
- Commit: 933b1b96
- Found by: owner's request (2026-10-21), decision 0313
- Go reference: github.com/gorilla/websocket v1.5 (conn.go, server.go, client.go)
- Test: internal/llvm/testdata/golden/websocket (a server and a client: echo, ping, close codes, subprotocol, a message over max_message, refused handshakes, 13 raw frames that break the protocol; native identical to the Go backend)

`websocket.upgrade(req, fn(c) { ... })` in a handler accepts a WebSocket
and `websocket.dial(net, "ws://...")` opens one; `read`, `write`,
`ping`, and `close` follow gorilla/websocket, its handshake checks, frame
rules, close codes, and error texts.
