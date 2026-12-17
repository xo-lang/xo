# std/tls changes

## 2026-12-17: fix: first-message decode errors and alert levels as Go's conn.go (task #2427)

- Kind: fix
- Commit: this push
- Found by: the new fuzz property "std/tls's server reads hostile records and handshake bytes as Go's crypto/tls does" (task #2427): input 160301000402000000 and 15030300020167 followed by a ClientHello, compared with Go 1.26.11 crypto/tls server
- Go reference: go1.26.11 crypto/tls conn.go unmarshalHandshakeMessage and readRecordOrCCS/retryReadRecord, handshake_messages.go unmarshal of serverHelloMsg, newSessionTicketMsg/TLS13, certificateMsg/TLS13, certificateRequestMsg/TLS13, certificateVerifyMsg, encryptedExtensionsMsg, certificateStatusMsg, finishedMsg, clientKeyExchangeMsg, keyUpdateMsg
- Change: tls13srv.go_decodes uses the same Go unmarshal checks as tls12srv for every message type Go parses (TLS 1.2 layouts before the version is chosen, TLS 1.3 layouts after, the signature algorithm field of CertificateRequest and CertificateVerify when the version is at least TLS 1.2), so malformed known types get decode_error instead of unexpected_message; go_type names the TLS 1.2 or TLS 1.3 Go type by version. tls13srv's alert record handling follows Go: a warning alert before the version is chosen is dropped and counted, an invalid level is unexpected_message, and with TLS 1.3 chosen only user_canceled is dropped while any other alert is a remote error
- Test: std/native/llrt/tls13srv_test.xo "a first message of a type Go parses but cannot decode is decode_error, ..." extended, "a warning alert before the version is dropped and the ClientHello read (Go's retryReadRecord; task #2427)", the fuzz property's corpus seeds under std/testdata/fuzz
## 2026-12-16: feature: TlsCert.leaf and chain; hello_retry_request on ConnState and ClientHelloInfo (task #2350)

- Kind: feature
- Commit: this push
- Found by: the field-level std audit (owner decision 931, task #2343): tls.Certificate.Leaf, tls.ConnectionState.HelloRetryRequest and tls.ClientHelloInfo.HelloRetryRequest were gaps
- Go reference: go1.26.11 crypto/tls tls.go X509KeyPair (Leaf since Go 1.23), conn.go connectionStateLocked (didHRR), handshake_server.go clientHelloInfo, handshake_server_tls13.go and handshake_client_tls13.go (didHRR = true)
- Change: `TlsCert.leaf()` and `chain()` parse the handle's chain; `ConnState.hello_retry_request` is the engine's existing HRR flag (client and server); `ClientHelloInfo.hello_retry_request` is true for get_certificate after a retry (Go calls GetCertificate after the retry), false for get_config_for_client and the ECH key hook, which see the first hello as Go's
- Test: tls_test.xo "TlsCert.leaf and chain: ..." (Go's TestX509KeyPairPopulateCertificate) and "ConnState and ClientHelloInfo say whether a HelloRetryRequest ran, ..." (Go's TestHandshakeServerHelloRetryRequest, TestHandshakeServerKeySharePreference, TestCurvePreferences' expectHRR)
- Timing: none (a field copied; leaf and chain parse on request)
- Shipped in: not yet released

## 2026-12-15: perf: a TLS 1.3 client's output and a record cut across reads are no longer recopied with each piece (task #2305)

- Kind: perf
- Commit: this push
- Found by: task #2275's follow-up (the same cat2 pattern xo-1 fixed in
  the TLS 1.3 server)
- Change: the client joined the bytes it had to send and the bytes of a
  record not yet whole with cat2, which allocates and copies both sides:
  n sends before a take copied the pending output n times, and a record
  fed in n pieces was copied n times (quadratic in n). The client's
  output's first record stays as it is and the ones after it are appended
  in place (outs); the pieces of a cut record are appended in place
  (rmore) and joined to its head once, when it is whole. No change in
  behavior: the same bytes go out and the same records are read. A send
  taken before the next (the usual write) and a read of whole records
  copy nothing, as before
- Measured: 200 sends of 64 bytes before a take made 199 allocations
  more than 200 sends each taken, and a 4000 byte record fed in 252
  pieces made 252; both are now under the guards' ceilings of 50 and 71
  (std/native/llrt/tls13srv_test.xo, both fail before the change)

## 2026-12-15: perf: a TLS 1.3 server's output and a record cut across reads are no longer recopied with each piece (task #2275)

- Kind: perf
- Commit: this push
- Found by: task #2271's reading of the TLS 1.3 server
- Change: the server joined the bytes it had to send and the bytes of a
  record not yet whole with cat2, which allocates and copies both sides:
  n sends before a take copied the pending output n times, and a record
  fed in n pieces was copied n times (quadratic in n). The output's
  first record stays as it is and the ones after it are appended in
  place; the pieces of a cut record are appended in place and joined to
  its head once, when it is whole. No change in behavior: the same
  bytes go out and the same records are read. A send taken before the
  next (the usual write) and a read of whole records copy nothing, as
  before
- Measured: 200 sends of 64 bytes before a take made 199 allocations
  more than 200 sends each taken, and a 4000 byte record fed in 252
  pieces made 252; both are now under the guards' ceilings of 50 and 71
  (std/native/llrt/tls13srv_test.xo, both fail before the change)

## 2026-12-13: evidence: the rows refreshed after the day's fixes (task #2142)

- Kind: evidence
- Commit: this push
- Files: std/evidence/tls/perf.md, scaling.md, interop.md, race.md, review.md
- Change: rows regenerated at f37e2ac16, after 39ea5d52cb changed the server
  connection's locking and the client Finished, and after 2dd0753cde made the
  done word atomic; the review text now covers 2dd0753cde. The hostile
  ClientHello case the fuzz run saved stays in std/testdata/fuzz as the seed
  for task #2144

## 2026-12-13: fix: a TLS server connection's handshake state is read and written atomically (task #2136)

- Kind: fix
- Commit: this push
- Found by: ThreadSanitizer in the llvm TestGoldenTasks/http_client_https_proxy
  golden (XO_THREADS=2), task #2094's gate 10: the handshake's check
  before its lock read the connection's done word while another pool
  thread's save wrote it
- Change: the done word is read with an acquire load and written with
  release stores, so a task that sees the handshake finished also sees
  the state stored before it

## 2026-12-13: fix: a recorded TLS server replays again (task #2123)

- Kind: fix
- Commit: this push
- Found by: public full.yml run 49064990728 (TestRecordReplayNativeTlsServer
  http1 and http2, TestRecordReplayTlsResumeClock, and the replayed
  goldens tls_client, tls_ekm, tls_resume, tls_server, tls_mtls,
  tls_deadline, http_stream_body_h2, http_client_trace, http_tls_state):
  `xo replay` diverged at a tls.in ("task 4 calls tls.in(0), but the
  trace's next effect is task 4's tls.in(0), which never comes")
- Cause: #2104 gave a server connection a per-block lock that a read lets
  go around its wait; a replay's read waited for its recorded effect with
  the lock held, so a writer whose effect the recording had first could
  not take the lock, and the read's turn never came
- Change: the replayed read lets the lock go around its wait, as the real
  read does and as the client's has since 670e5b1409
- Tests: the tests above, which failed on main, pass

## 2026-12-13: fix: a server connection used from two tasks no longer races on its TLS state (task #2116)

- Kind: fix
- Commit: this push
- Found by: ds-3's tls --race row (#2109, run race-tls2 on linux/arm64):
  ThreadSanitizer reported data races, use after free and a SEGV in
  tlssrv.load under #2104's two tests. A copy of the server's Conn shares
  the TLS state's buffers, whose counts are not atomic; #2104's lock was
  held while the copy was made but not while it was dropped: a write made
  and dropped a copy to send without the lock, and the state readers
  (err, state's failure detail, alpn, idle) dropped theirs after the unlock
- Change: a write sends with the socket and its deadline only (send_out),
  no Conn copy outside the lock; the state readers drop their copy under
  the lock and clone a Str, Bytes or failure detail they return
- Tests: under `xo test --race`, "a server conn writes while another task
  is parked reading it" and "the state readers run while a writer writes
  the same server conn" (both failed before), and the client's mirror, "a
  client conn writes while another task is parked reading it" (new; the
  client passed: its send keeps its copy for the drain, task #2007)

## 2026-12-13: fix: a client's handshake sends its Finished before it returns (task #2112)

- Kind: fix
- Commit: this push
- Found by: ds-2 with `xo debug` in #2111: a server in handshake() stayed
  blocked in tlssrv.fill_real while the client's handshake had already
  returned. The TLS 1.3 client's driver (tlsio client_hs) stopped on done
  with its final flight, the client Finished, still queued, which went out
  only with the client's first read or write; a server whose explicit
  handshake waited for it (Go's included) hung until its deadline while the
  client waited for data. The handshake now flushes the final flight before
  it returns, as Go's Handshake does
- Tests: "a server's handshake completes while the client stays idle after
  its own" (TLS 1.3 and 1.2), and internal/llvm TestTLSClientSendsFinished
  (a Go server's Handshake with an idle Xo client; TLS 1.3 failed with an
  i/o timeout before the fix, 1.2 is the control)

## 2026-12-12: fix: a server connection reads and writes from two tasks at once (task #2104)

- Kind: fix
- Commit: this push
- Found by: ds-2's #2087 relay test (an https proxy's CONNECT tunnel over
  TLS): tlssrv's read, write and handshake moved the Conn out of its block
  with take_conn for the whole call, so a write from another task found
  nothing and returned CC_ERR at once, and a parked read blocked every
  write on the same connection. They now keep the Conn in the block under a
  per-block lock and drop the lock around a fill's wait, as the client has
  since #2007; the lock's key sits at word 32, past the block's done (8),
  NEG (16) and 400 (24) words
- Known: a writer that finds another task already sending returns success
  before its bytes go out (tlsio's send_locked has the same shape); if that
  send then fails those bytes are lost, which the connection's error covers
- Tests: "a server that writes before it reads has its negotiated state"
  (20 connections; the lock key once landed on the NEG word and state()
  read 0x0000), "a server conn writes while another task is parked reading
  it" (1000 messages), "TLS inside TLS over a relay stands in for an https
  proxy's CONNECT" (the relay that found it), and the negotiation matrix

## 2026-12-11: perf: a held write sleeps until room or input (task #2005)

- Kind: perf
- Commit: this push
- Found by: ds-3's review of std/tls (2026-12-11, from #1854/#1858): a
  write that a peer held, with no deadline, waited for room in 2 ms
  slices and read what the peer sent between them, about 500 wakes a
  second. It now waits for room or input in one wait
  (poll.pd_wait_wr); the HTTP/2 client's plain writes (hclient
  send_plain) wait the same way
- Test: cmd/xo TestTLSBlockedWriteSleeps (XO_RTSTATS fiber_park over a
  2 s held write: 929 before, 34 after, darwin/arm64; fails above 300)
- Shipped in: not yet released

## 2026-12-11: fix: xo replay of a TLS client diverged after the per-connection lock (task #2007's follow-up)

- Kind: fix (record and replay)
- Commit: this push
- Found by: public CI full.yml run 48895225480, cmd job: TestRecordReplayNativeHttpsClient, TestRecordReplayNativeH2Client and TestRecordReplayNativeGoldens/tls_client ("replay: exit 3 (recorded 0)"); reproduced on the Mac
- Change: a recording's reader lets the connection's lock go while it waits (task #2007) and parks on it when it wakes, so the recording's scheduler picks include that park; a replay's reader kept the lock through its recorded read, never parked there, and waited for a pick that never came ("task 1 calls tls.in() ... which never comes"). The replay now lets the lock go around the recorded read the same way, then applies the read to the connection as it is under the lock again.
- Test: the three cmd/xo tests above (failed on main 5bc100489d, pass 3 of 3); std/tls 22/22, native/tls 3/3 and std/http 5/5 with --real

## 2026-12-11: fix: a read and a blocked write on one connection do not lose data (task #2007)

- Kind: fix
- Commit: this push
- Found by: ds-3's review of std/tls (task #2003, 2026-12-11): the
  client's read and write each loaded the whole connection record,
  changed their copy and saved it with no lock, so the later save undid
  the other's change. Since #1854/#1858 (v0.60.1) a blocked write also
  reads and decrypts what the peer sends, so a response that arrived
  during the write was lost with the writer's save. Every load, change
  and save now holds a lock per connection that no wait holds; one task
  sends at a time and another's output waits in the record for it (Go's
  tls.Conn has in.Lock and out.Lock)
- Test: std/tls_test.xo "a read on one task and a blocked write on
  another do not lose the response (task #2007)", --real
- Shipped in: not yet released (affects v0.60.1, v0.60.2)

## 2026-12-10: fix: a recorded TLS resumption replays its clock (task #1908)

- Kind: fix
- Commit: this push
- Found by: TestRecordReplayNativeGoldens/tls_resume diverged in about 1
  run in 2 with the goldens in parallel: the client's ticket age and the
  server's ticket keys read the wall clock unrecorded, so a replay in
  another second sent a ClientHello the recorded server bytes did not
  answer. Both now read it through a recorded `tls.now` effect
  (fxrec.tls_now)
- Test: cmd/xo TestRecordReplayTlsResumeClock (a 2 s sleep between the
  connections; diverges at the base, identical with the fix)
- Shipped in: not yet released

## 2026-12-08: fix: the client sends Go's SNI for IPv6 zone names and trailing dots (task #1710)

- Kind: fix
- Commit: this push
- Found by: TestHostnameInSNI (task #1710): Go's hostnameInSNI drops the
  brackets and the %zone of an IPv6 literal before net.ParseIP, so
  ServerName "::1%lo0" and "[::1%lo0]" send no SNI; std/tls sent
  "::1%lo0". sni_of now follows Go's hostnameInSNI (brackets, the last
  %zone, an IP test, and every trailing dot), and the TLS 1.2 and 1.3
  ClientHello builders use sni_of instead of is_ip plus trim_dot
- Test: std/tls_test.xo "the client's SNI is Go's hostnameInSNI
  (TestHostnameInSNI)" runs Go's 10 cases, and
  "export_keying_material answers Go's
  (TestHandshakeClientExportKeyingMaterial)" checks 42 bytes at TLS 1.2
  and 1.3 and that a reserved label errors at 1.2 only, as Go
- Shipped in: not yet released

gotestparity -module tls reads 23 of 114 Go tests named (was 21).


## 2026-12-08: fix: a canceled server handshake says Canceled (task #1728)

- Kind: fix
- Commit: this push
- Found by: task #1728: a TLS 1.3 server handshake whose task was canceled
  (a spawn_background canceled at its scope's end) returned `tls:
  handshake failed` with no reason (the read's CC_CANCELED was dropped),
  which #1710 read as a server bug
- Test: std/tls_test.xo "a server handshake whose task is canceled ends
  NetErr.Canceled, not 'tls: handshake failed' (task #1728)" fails before
  ("other: tls: handshake failed") and passes after
- Shipped in: not yet released

TlsServerConn's handshake and read return `NetErr.Canceled` when their
task is canceled, as TlsConn's reads and the server's write already did.

## 2026-12-08: test: the connection contract tests of crypto/tls's tls_test.go (task #1710)

- Kind: test
- Commit: this push
- Added by: task #1710 (std/tls Go test parity: 16 of 113 named), the
  conn tests std/tls can drive over a loopback socket between its own
  client and server
- Go reference: Go 1.26.11 crypto/tls's conn contract tests (close_write,
  the write that must fail after it, the read after EOF, the server that
  closed, and the silent server); their assertions are rewritten
  over std/tls's TlsConn: close_write sends close_notify and the peer's
  read answers None twice, a write after close_write fails, a read
  answers the bytes then None again, a handshake to a server that closed fails
  without a timeout, and a handshake a silent server never answers
  times out
- Test: std/tls_test.xo "close_write ends the stream, as Go's CloseWrite",
  "a write after close_write fails, as Go's", "read answers the bytes,
  then None again, as Go's", "a handshake to a server that closed
  fails, as Go's" and "a handshake that stalls times out, as Go's
  DialWithDialer"; the module's 15 tests pass with --real
- Shipped in: not yet released

gotestparity -module tls reads 21 of 113 Go tests named (was 16).

## 2026-12-06: test: live ALPN, SNI selection and certificate verification cases against Go's answers (task #1636)

- Kind: test
- Commit: this push
- Added by: task #1636, the handshake cases of the exported API that
  Go's own handshake tests cover with its internal harness
- Go reference: Go 1.26.11 crypto/tls's TestHandshakeServerALPN,
  TestHandshakeServerALPNNoMatch, TestHandshakeServerSNI,
  TestHandshakeServerSNIGetCertificate and TestVerifyHostname; the
  answers are recorded by scripts/tlsinterop, which runs the same
  handshakes with Go's server and client over a loopback socket
- Test: std/tls_test.xo "the server negotiates ALPN as Go's crypto/tls",
  "the server picks the certificate by SNI as Go's GetCertificate" and
  "a client verifies the server certificate as Go's crypto/tls" and "the
  ClientAuth modes answer as Go's crypto/tls": 9 ALPN pairs (including
  no overlap, where Go 1.26 negotiates none and does not fail), 2
  GetCertificate-by-SNI cases, 4 verification cases with Go's exact error
  texts (an empty server name takes the address's host, as tls.Dial
  does), and the 30 ClientAuth mode/version/certificate combinations
  (a client certificate the server's acceptable CAs do not name is not
  sent, as Go's client decides); the corpus tables regenerate with
  go run ./scripts/tlsinterop -write
- Skipped, with reasons: TestCertificateSelection exercises Go's
  deprecated BuildNameToCertificate/NameToCertificate map, which std/tls
  does not have (std selects a certificate by its signature schemes and
  the client's name); the TestHandshake* families replay recorded
  transcript bytes
- Timing: none
- Shipped in: not yet released

## 2026-12-06: test: crypto/tls's naming tables and ClientHelloInfo.SupportsCertificate as a corpus (task #1636)

- Kind: test
- Commit: this push
- Added by: task #1636 (std/tls Go test parity), the exported-API tables
  crypto/tls holds that std/tls's own API can state
- Go reference: Go 1.26.11 crypto/tls tls_test.go's TestCipherSuites and
  TestClientHelloInfo_SupportsCertificate
- Corpus: internal/stdtest/testdata/corpus/tlsgotests, generated by
  scripts/tlsgotests from Go's answers through its exported API: every
  cipher suite tls.CipherSuites and tls.InsecureCipherSuites name (id,
  name, supported versions), tls.CipherSuiteName for those ids and for
  three Go does not name (0x0000, 0x0ABC, 0xFFFF), tls.VersionName and
  tls.CurveID.String likewise, and 13 of the 20
  ClientHelloInfo.SupportsCertificate cases over Go's RSA, P-256 and
  Ed25519 test certificates, each row ok or Go's exact error text
- Skipped, with reasons: the 3 table rows that set a Config on the
  ClientHelloInfo (std/tls's ClientHelloInfo carries no config: Go's
  defaults), the row whose certificate sets SupportedSignatureAlgorithms
  (std/tls's TlsCert holds no per-certificate override of them), and the
  TestHandshakeClient* and TestHandshakeServer* families, which replay
  Go's recorded handshake transcripts; the live-handshake cases are in
  the entry below
- Test: go test ./internal/stdtest -run TestStdCorpora/tlsgotests on
  arm64 and LLVM; gotestparity -module tls reads 10 Go tests named (was 5)
- Timing: none
- Shipped in: not yet released

## 2026-12-05: fix: a warning alert before the ServerHello is dropped, and user_canceled after it (task #1602)

- Kind: fix
- Commit: this push
- Found by: the new hostile server flight property (seed 1, cases 19 and
  2): a level 1 alert before the ServerHello ended std/tls's client with
  "remote error: tls: protocol version not supported", where Go's client
  drops it and reads on; and a fatal user_canceled alert ended it where
  Go's client drops that one alert
- Go reference: Go 1.26.11 crypto/tls conn.go, recordTypeAlert: before a
  version is negotiated the pre-1.3 rule holds (a warning is dropped and
  the read retried, a fatal alert ends it); in 1.3 every alert is fatal
  except user_canceled, which is dropped and retried (RFC 8446 6.1)
- Test: std/testing_test.xo "std/tls's client reads a hostile server
  flight as Go's crypto/tls client reads it": the two corpus cases
  d8fc1f14b62f0400 and b535b03339152357 fail at the base; 1000 cases on
  each of seeds 1 to 3 pass
- Timing: none
- Shipped in: not yet released

The TLS 1.3 client's alert branch took every alert but close_notify as
fatal, whatever its level and whether a version was chosen yet. It now
follows Go: before the ServerHello a level 1 alert is dropped and counted
(ignored, as a non advancing record), and after it a user_canceled alert
is dropped the same way.

## 2026-12-05: test: a hostile server flight property against Go's crypto/tls client (task #1602)

- Kind: test (decision 0764 item 9)
- Commit: this push
- Found by: task #1602: the server direction had a property, the client
  direction none
- Go reference: Go 1.26.11 crypto/tls's client (internal/goref/tls kind
  cclass, new)
- Test: std/testing_test.xo "std/tls's client reads a hostile server
  flight as Go's crypto/tls client reads it"
- Timing: none
- Shipped in: not yet released

The property draws a server flight (a ServerHello with a drawn version,
session id, cipher suite and extensions, in one record or split, with an
alert, a CCS or garbage ahead of it, cut or byte changed) and serves it
raw on a loopback connection; std/tls's client reads it, and the outcome
class (ok, alert, record or other) is compared with Go's over the same
bytes. Error texts are not compared: the classes are.

## 2026-12-05: fix: a legacy session id of any length is echoed (task #1519)

- Kind: fix
- Commit: this push
- Found by: the new hostile ClientHello property (the corpus case
  dbf01c21043c5aeb of seed 1): a hello with a 33-byte legacy_session_id
  answered decode_error, where Go's server echoes it and goes on to
  answer no_application_protocol for its ALPN
- Go reference: Go 1.26.11 crypto/tls: the server echoes the legacy
  session id whatever its length (RFC 8446 4.1.2 asks clients for at most
  32 bytes, but Go does not refuse a longer one)
- Test: std/testing_test.xo "std/tls's server echoes a 33 byte legacy
  session id, as Go's does"
- Shipped in: not yet released

parse_hello refused a legacy_session_id over 32 bytes; Go accepts it (the
ALPN check, not the session id, is what ends the connection above 32 bytes).

## 2026-12-05: test: a Go-reference property against Go's crypto/tls server; TestTlsFuzz retires

- Kind: test (decision 0764 item 9, task #1519)
- Commit: this push
- Found by: the ported harness work of decision 0764 (stage F): a property
  compares the server's records with Go's for the same ClientHello
- Go reference: Go 1.26.11 crypto/tls server, an in-memory connection
  (internal/goref/tls)
- Test: std/testing_test.xo "std/tls's server answers a hostile ClientHello
  as Go's crypto/tls server answers it", 300 cases on each of seeds 1 and 2
  pass with --fuzz --real --ref; "std/tls's 33 byte session id is refused
  with decode_error" is the divergence's module test
- Shipped in: not yet released

The property makes a ClientHello with std/tls's client (the hello task
#1399 pins to Go's), changes it as a hostile client could (drop, repeat,
shuffle or add an extension, change or cut an extension's body, another
legacy version, no suites, no null compression, odd suites, no
extensions, a byte flipped, the record cut), sends the bytes raw to
std/tls's server and summarizes the plaintext records it writes back:
the ServerHello or HelloRetryRequest (version, suite, compression,
session id length, key share group, ALPN, extension ids), a 1.2
ServerKeyExchange's curve, and each record (alert, change cipher spec,
encrypted). The reference answers the same summary for Go's server, so
no network or randomness reaches the comparison. std/tls cannot import
std/testing (std/testing imports it back), so the property lives in
std/testing_test.xo and compiler/xo/stdprops maps --std-module=tls to it.
TestTlsFuzz, its two helper tests (tlsfuzz_change_test.go,
tlsfuzz_dial_test.go), scripts/tlsdiff and stdproven's TestTlsFuzz entry
are removed. A session id over 32 bytes is left out of the draws: Go
echoes it and Xo answers decode_error as RFC 8446 4.1.2 says, the one
divergence TestTlsFuzz accepted, and the module test keeps it.

## 2026-12-04: fix: the client's ClientHello is Go's, extension by extension (task #1399)

- Kind: fix
- Commit: this commit
- Found by: goref-gaps.md rank 39 (task #1399), a byte comparison with Go's ClientHello for 16 client configurations
- Go reference: Go 1.26.11 crypto/tls handshake_client.go (makeClientHello), handshake_messages.go (clientHelloMsg.marshal), common.go (supportedVersions, curvePreferences, supportedSignatureAlgorithms)
- Test: std/tls_test.xo "the client's ClientHello is Go's makeClientHello and marshal, extension by extension (task #1399)" against std/testdata/tlshello/want.txt (gen/main.go), failing before in 7 of 16 cases
- Shipped in: not yet released

A client offering only TLS 1.3 now sends the extensions Go sends in
every hello (ec_point_formats, renegotiation_info,
extended_master_secret, signed_certificate_timestamp, status_request,
signature_algorithms_cert) and Go's TLS 1.3 signature list in Go's order
(no PKCS #1 v1.5). A client offering only TLS 1.2 no longer offers the
ML-KEM groups or a key_share. session_ticket comes right after
ec_point_formats, as in Go.

## 2026-11-24: fix: an ECH client with max_version TLS 1.2 gives Go's text (b103)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b103 (task #871)
- Go reference: Go 1.26.11 crypto/tls handshake_client.go (makeClientHello: supportedVersions before the ECH checks), common.go (supportedVersions drops versions below TLS 1.3 for an ECH client)
- Test: std/tls_test.xo "an ECH client's version limits give Go's makeClientHello texts (b103)", failing before
- Shipped in: not yet released

A client with an ECH config list and a max_version below TLS 1.3 now
fails with Go's "tls: no supported versions satisfy MinVersion and
MaxVersion" instead of "MaxVersion must be >= VersionTLS13 ...", a text
Go's client cannot reach. A min_version below TLS 1.3 keeps Go's
"MinVersion must be ..." text.

## 2026-11-24: fix: the server reads ClientHello records as Go (b102)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b102 (task #871)
- Go reference: Go 1.26.11 crypto/tls conn.go (readRecordOrCCS: the SSLv2 check, the version check once haveVers, the first record check until then)
- Test: std/tls_test.xo "the server reads ClientHello records as Go's readRecordOrCCS (b102)", failing before
- Shipped in: not yet released

Three ClientHello inputs Go's server reads differently: a TLS 1.2
ClientHello with another handshake message in its record now gives Go's
"unexpected handshake message" (alert 10) instead of reading the message
as a record header; every record before the version is chosen gets the
first record's check, so a second hello record with version 0x9101 is
"first record does not look like a TLS handshake" instead of answered;
and an SSLv2 hello gets Go's "unsupported SSLv2 handshake received" and
a protocol_version alert instead of closing silently. Once the version
is chosen, a TLS 1.3 server refuses a record version other than 0x0303,
as Go.

## 2026-11-24: fix: a server that verifies client certificates resumes sessions (b100)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b100 (task #871)
- Go reference: Go 1.26.11 crypto/tls SessionState.Bytes and ParseSessionState (peer certificates, verified chains), checkForResumption in handshake_server.go and handshake_server_tls13.go, anyValidVerifiedChain (GO-2026-4337)
- Test: std/tls module test "a server that verifies client certificates resumes their sessions, as Go's checkForResumption (b100)" (xo test --real), failing before
- Shipped in: not yet released

A server with `client_auth` RequireAny or RequireAndVerify never resumed
a session, and a TLS 1.3 server asking for a certificate sent no ticket,
so every mutual TLS reconnect paid a full handshake. Tickets now carry the
client's certificates and verified chains, a TLS 1.3 server sends its
ticket after the client's certificate, and a server resumes a session
when Go's would: a certificate in it when one is required, none when
none is asked for, the leaf not expired and, when the server verifies, a
chain still valid that ends in one of its client CAs. A resumed
connection reports the session's client certificates.

## 2026-11-24: fix: the server serves the first certificate the client supports (b99)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b99 (task #871)
- Go reference: Go 1.26.11 crypto/tls Config.getCertificate and ClientHelloInfo.SupportsCertificate
- Test: std/tls module test "the server serves the first certificate the client supports, as Go's getCertificate (b99)" (xo test --real), failing before
- Shipped in: not yet released

A server with several certificates chose among them by the client's
server name only, so with [ECDSA, RSA] a TLS 1.2 client offering only
ECDHE-RSA suites failed ("no cipher suite supported by both client and
server"), as did [RSA, ECDSA] with only ECDHE-ECDSA suites, and a TLS 1.3
client lacking the first certificate's signature schemes. The server now
serves the first certificate the client supports, as Go does, also when
the client sends no server name.

## 2026-11-19: security: a TLS 1.2 CBC record is checked under Arm's DIT bit

- Kind: security
- Commit: this commit
- Found by: the std/tls review's dudect run at 10^6 measurements (task #384, decision 0616 section 3)
- Go reference: crypto/subtle WithDataIndependentTiming (decision 0619's sections)
- Test: std/native/llrt/tls12_test.xo "a CBC record is opened with DIT set where the CPU has it, and DIT is as before after (decision 0619)" and the CBC dudect test
- Shipped in: not yet released

The constant time CBC check ran without Arm's DIT bit, which decision
0619 sets around std's other secret dependent operations. On an Apple
core (an M4 Pro, linux/arm64) the time of the record's decryption and
MAC read then depended on the plaintext: dudect told one padding from
another and a bad MAC from bad padding (|t| up to 278). Under DIT, set
where the CPU has it, every pair passes (max |t| under 4.5).

## 2026-11-18: fix: a TLS 1.3 server and client take a first handshake record up to 18432 bytes, as Go

- Kind: fix
- Commit: this commit
- Found by: the std/tls review's limits check (task #384, decision 0616 section 2)
- Go reference: crypto/tls conn.go readRecordOrCCS (maxCiphertext until c.vers is set, then maxCiphertextTLS13)
- Test: std/native/llrt/tls13srv_test.xo "a record may be 18432 bytes before the version is known and 16640 after it"
- Shipped in: not yet released

The TLS 1.3 server refused a ClientHello record over 16640 bytes, and
the client a ServerHello record over 16640, with record_overflow. Go
allows 18432 until the version is known (a large ClientHello with post
quantum key shares and ECH can pass 16640) and 16640 after it, so a
client Go accepts was refused. Both now follow Go: 18432 for the records
before the first hello is read, 16640 after.

## 2026-11-18: security: TLS 1.2 CBC records are checked in constant time (Lucky13)

- Kind: security
- Commit: this commit
- Found by: the std/tls review's constant time check (task #384, decision 0616 section 3)
- Go reference: crypto/tls conn.go halfConn.decrypt and tls10MAC (Go's own protection is partial); BoringSSL EVP_tls_cbc_digest_record
- Test: std/native/llrt/tls12_test.xo "the constant time CBC MAC and its read match mac_cbc" and the CBC dudect test
- Shipped in: not yet released

A TLS 1.2 connection with a CBC suite (ECDHE_*_AES_*_CBC_SHA) hashed
the record's MAC with one SHA-1 block more or fewer depending on the
padding's length, and read the received MAC at an offset set by the
padding, as Go does. dudect saw the padding length (|t| 4.8 at 100000
measurements on arm64, 11.1 on LLVM). The MAC is now hashed over every
block a valid padding allows, the state kept by masks at the block the
message ends in, and the received MAC read by masks over the last 276
bytes: every pair of padding and MAC classes now stays below |t| 4.5.
Records with a CBC suite cost more to open (about the bytes of 5 extra
blocks per record).

## 2026-11-18: security: session tickets no longer skip a required client certificate

- Kind: security
- Commit: this commit
- Found by: the std/tls CVE sweep (task #384, decision 0616)
- Go reference: GO-2026-4337 (crypto/tls checkForResumption, needClientCerts && !sessionHasClientCerts)
- Test: std/native/llrt/tls13srv_test.xo and tls12srv_test.xo "resumes only where no client certificate is required"
- Shipped in: not yet released

A server whose client_auth is RequireAnyClientCert or
RequireAndVerifyClientCert resumed a session from a ticket sealed with
the same keys by a configuration without client authentication (one from
get_config_for_client, or one before client_auth was set), so the client
connected without a certificate. Tickets carry no client certificates, so
such a server now runs the full handshake, as Go does.

## 2026-11-18: fix: a TLS 1.3 server takes a client Certificate message up to 262144 bytes, as Go

- Kind: fix
- Commit: this commit
- Found by: xo-lang-3 (task #384, checking GO-2023-2045's limits for decision 0616's review)
- Go reference: crypto/tls conn.go readHandshake (maxHandshakeCertificateMsg), quic.go QUICConn.HandleData (maxHandshake after the handshake)
- Test: std/native/llrt tls13srv_test.xo (a client Certificate may be 262144 bytes, other messages 65536)
- Shipped in: not yet released

The TLS 1.3 server held every handshake message to 65536 bytes, so a client certificate chain between 64 and 256 KiB
failed with "exceeds maximum of 65536 bytes" where Go accepts it (the TLS 1.2 server and both clients already had
Go's Certificate limit). QUIC messages after the handshake keep the 65536 limit of every type, as Go.

## 2026-11-18: security: a TLS 1.3 server refuses handshake bytes after the ClientHello in its record before it changes read keys

- Kind: security
- Commit: this commit
- Found by: xo-lang-3 (task #384, the Go vulnerability sweep of decision 0616's checklist)
- Go reference: GO-2026-4340 (CVE-2025-61730), crypto/tls conn.go setReadTrafficSecret
- Test: std/native/llrt tls13srv_test.xo (a handshake message in the ClientHello's record past the ClientHello is refused); tlsech_test.xo (outer_extensions, GO-2026-6607, which already held)
- Shipped in: not yet released

A record holding the ClientHello and another handshake message after it had that message read once the server
moved to the client's handshake keys, though it came in plaintext. The server now answers unexpected_message with
Go's "tls: handshake buffer not empty before setting read traffic secret", as it already did before its other key
changes (and as the client does).

## 2026-11-18: security: a server's unsupported-ALPN error quotes the client's protocols as Go's %q

- Kind: security
- Commit: this commit
- Found by: xo-lang-3 (task #384, the Go vulnerability sweep of decision 0616's checklist)
- Go reference: GO-2025-4008 (CVE-2025-58189), crypto/tls handshake_server.go negotiateALPN (`%q` of the client's protocols)
- Test: std/native/llrt tls12srv_test.xo and tls13srv_test.xo (an ALPN mismatch quotes the client's protocols as Go's %q)
- Shipped in: not yet released

When no protocol matched, the TLS 1.2 server put the client's protocol names into its error text unescaped, and
the TLS 1.3 server escaped only `"` and `\`; a name that was not valid UTF-8 became "" or U+FFFD. A client could
put newlines and other control bytes into the server's error, and so into logs that print it. Both servers now
quote each name's bytes as Go's strconv.Quote (`["a\r\nb" "a\xffb"]`), the text Go 1.25.2 and later give.

## 2026-11-17: fix: a TLS 1.3 server answers a handshake message Go cannot decode with decode_error, as Go does

- Kind: fix
- Commit: this commit
- Found by: azure-1 (TestTlsFuzz seed 4, case 2742 of 5000: the ClientHello's type byte flipped to end_of_early_data)
- Go reference: crypto/tls conn.go unmarshalHandshakeMessage, handshake_messages.go (helloRequestMsg, endOfEarlyDataMsg, serverHelloDoneMsg, keyUpdateMsg, certificateStatusMsg)
- Test: std/native/llrt tls13srv_test.xo (a first message of a type Go parses but cannot decode is decode_error)
- Shipped in: not yet released

Go parses every handshake type it knows before it checks the state, so a hello_request, end_of_early_data or
server_hello_done with a body, a key_update other than 0 or 1, or a malformed certificate_status is a
decode_error alert. The server answered unexpected_message for these (and did not know hello_request,
end_of_early_data, server_key_exchange, server_hello_done, client_key_exchange or certificate_status as types
at all). Peers see the alert Go sends.

## 2026-11-17: fix: a TLS 1.3 server refuses a ClientHello whose early_data is not empty, as Go does

- Kind: fix
- Commit: this commit
- Found by: azure-1 (TestTlsFuzz seed 2, case 4518 of 5000: a supported_groups type byte flipped to early_data)
- Go reference: crypto/tls handshake_messages.go clientHelloMsg.unmarshal (every extension body read to its end)
- Test: std/native/llrt tls13srv_test.xo (a ClientHello's early_data is empty)
- Shipped in: not yet released

A TLS 1.3 server took a ClientHello whose early_data extension held bytes and went on to a protocol_version alert
where Go answers decode_error. RFC 8446 4.2.10's early_data is empty in a ClientHello.

## 2026-11-17: fix: the Go backend's TLS 1.3 server reads status_request, SCT, EMS and point formats as Go does

- Kind: fix
- Commit: this commit
- Found by: the full tier at 56a7ca9df (TestTLSServerReplayDiff seed 11 case 1142, task #209)
- Go reference: crypto/tls handshake_messages.go clientHelloMsg.unmarshal
- Test: std/rt internal_tls13srv_test.go TestHelloExtensionsAsGo
- Shipped in: not yet released

The 2026-11-16 fix below reached the native server only: the Go backend's copy (std/rt/internal_tls13srv.go) still
took a ClientHello whose point formats were not a non-empty vector, whose status_request did not hold a type and two
vectors, or whose SCT or extended master secret request was not empty. On a second ClientHello after a
HelloRetryRequest it then answered illegal_parameter ("client illegally modified second ClientHello") where Go 1.26's
server, and the native one, answer decode_error.

## 2026-11-16: fix: a server picks its suite by Go's AES-GCM preference and reads status_request, SCT, EMS and point formats as Go does

- Kind: fix
- Commit: this commit
- Found by: azure-1 (TestTlsFuzz, a differential of the native server against Go's crypto/tls server on seeded and mangled ClientHellos, task #90)
- Go reference: crypto/tls cipher_suites.go isAESGCMPreferred and aesgcmCiphers; handshake_messages.go clientHelloMsg.unmarshal
- Test: std/native/llrt tls13srv_test.xo (aes_preferred; a ClientHello's status_request, SCT, EMS and point formats), tls12srv_test.xo (RSA-key-exchange GCM)
- Shipped in: not yet released

A TLS 1.3 server picked AES-128-GCM where Go picks ChaCha20-Poly1305 when the client's first suite Go knows was a TLS
1.2 one that is not AES-GCM (ECDHE-RSA AES-128-CBC-SHA256, say): it looked only at TLS 1.3 suites. A TLS 1.2 server
counted the RSA-key-exchange AES-GCM suites (0x009c, 0x009d) as AES-GCM preferred; Go's aesgcmCiphers has only the
ECDHE ones. Both servers now share Go's rule. A TLS 1.3 server also took a ClientHello whose status_request did not
hold a type and two vectors, whose SCT or extended master secret request was not empty, or whose point formats were
not a non-empty vector, and went on to a protocol_version alert where Go answers decode_error.

One difference stays: a legacy_session_id over 32 bytes is decode_error (RFC 8446 4.1.2), where Go reads any length
and echoes it. TestTlsFuzz accepts that answer and counts it.

## 2026-11-16: feature: tls.Dialer

- Kind: feature
- Commit: this push
- Found by: the std-coverage crypto/tls row's last missing piece (decision 0644 B5; #109)
- Go reference: crypto/tls Dialer (Dial, DialContext; NetDialer.Timeout), tls_test.go TestDialTimeout
- Test: internal/llvm/testdata/golden/tls_dialer (arm64, llvm, Go parity): a trusted dial, the default config's system roots refusing a private CA, and a silent server timing out the handshake
- Shipped in: not yet released

`tls.Dialer{config, timeout}` keeps one client configuration and its
dial and handshake limit; `d.dial(net, addr)` is `dial_config(net,
addr, d.config, d.timeout)`. Go's DialContext cancellation is the
calling task's.

## 2026-11-15: fix: callback hooks may record what they see (decision 0662)

- Kind: fix
- Commit: this commit
- Found by: decision 0662 made a closure capturing a Mutex, Chan or Atomic perform `sync`; the tls and http goldens (tls_verify, tls_keylog, tls_certsel, tls_resume, tls_verify_conn, http_request_guards, test_fakenet_tls) failed XO0701 on main
- Go reference: none
- Test: internal/llvm goldens tls_verify, tls_keylog, tls_certsel, tls_resume, tls_verify_conn, http_request_guards; internal/gen test_fakenet_tls
- Shipped in: not yet released

`ClientConfig` and `ServerConfig`'s `verify_peer_certificate`, `verify_connection`, `get_client_certificate`, `get_certificate`, `get_config_for_client` and `key_log` hooks are `uses sync`: a hook that records what it saw (a key log, the certificates offered) writes to a captured Mutex or Chan, which decision 0662 made an effect. A pure hook still fits.

## 2026-11-15: feature: QUIC (decision 0644 T14)

- Kind: feature
- Commit: this push
- Found by: the lang3 crypto/tls audit of 2026-11-15 (item T14; owner approved through the lead)
- Go reference: crypto/tls QUICClient, QUICServer, QUICConn (Start, NextEvent, HandleData, SendSessionTicket, SetTransportParameters, ConnectionState, Close), QUICEvent, QUICEventKind, QUICEncryptionLevel, QUICSessionTicketOptions (go1.26.11)
- Test: golden tls_quic (Go's quic_test.go cases; native, llvm and split equal to the go backend)
- Timing: none (TLS over records is unchanged; QUIC is new)
- Shipped in: not yet released

`quic_client` and `quic_server` give a `QuicConn`: the TLS 1.3 handshake
for a QUIC transport, events in Go's order, transport parameters either
side, session tickets on demand with 0-RTT secrets.


## 2026-11-15: feature: Encrypted Client Hello (decision 0644 B4)

- Kind: feature
- Commit: this push
- Found by: the lang3 crypto/tls audit of 2026-11-15 (item T13; owner approved through the lead)
- Go reference: crypto/tls Config.EncryptedClientHelloConfigList, EncryptedClientHelloRejectionVerify, EncryptedClientHelloKeys, GetEncryptedClientHelloKeys, EncryptedClientHelloKey, ECHRejectionError, AlertError, ConnectionState.ECHAccepted; ech.go, handshake_client.go, handshake_server_tls13.go (go1.26.11); Go's TestDecodeECHConfigLists, TestSkipBadConfigs and validDNSName cases (ech_test.go) in std/native/llrt/tlsech_test.xo
- Test: golden tls_ech (arm64 equal to the go backend: accepted, after an HRR, the get hook, rejected with and without retry configs, rejection_verify refusing and passing, a malformed list, MinVersion); tlsech_test.xo (config lists, Go's padding, the outer extensions, the sender against std/hpke for five KEM and suite pairs); tls13srv_test.xo's ECH cases
- Timing: none (a hello without ECH takes the same path; the ECH work runs only with a config list or server keys)
- Shipped in: not yet released

`ClientConfig.encrypted_client_hello_config_list` encrypts the client's
hello to the server's ECH config (RFC 9849), and `ServerConfig.encrypted_client_hello_keys`
(or `get_encrypted_client_hello_keys`) decrypts it; `state().ech_accepted`
reports the outcome on both sides. A rejection is Go's: the client
checks the outer certificate against the public name (or
`encrypted_client_hello_rejection_verify`), then fails with
`TlsErrKind.EchRejection(retry_config_list)`. `TlsErrKind.Alert(code)`
is Go's AlertError, for QUIC (T14). A native TLS 1.3 server whose
handshake finished no longer reports a failure that a record in the same
read caused after the client's Finished (Go's server sees it on the next
read).

## 2026-11-15: feature: key log, session tickets and resumption, typed errors, OCSP stapling and SCTs (decision 0644 B3)

- Kind: feature
- Commit: this push
- Found by: the lang3 crypto/tls audit of 2026-11-15 (items T8, T12, T4, T3, T10; owner approved through the lead)
- Go reference: crypto/tls Config.KeyLogWriter, SessionTicketsDisabled, SetSessionTicketKeys, ClientSessionCache, NewLRUClientSessionCache; Conn.Handshake, Client; RecordHeaderError, CertificateVerificationError; Certificate.OCSPStaple and SignedCertificateTimestamps, ConnectionState.OCSPResponse and SignedCertificateTimestamps (go1.26.11)
- Test: goldens tls_keylog, tls_resume, tls_errors, tls_ocsp (arm64 equal to the go backend; tls_resume also wasip2)
- Timing: none (no handshake path is slower: the new work runs only when a hook, a cache or a staple is set)
- Shipped in: not yet released

`key_log` on both configs writes Go's NSS key log lines. A server issues
session tickets under `session_ticket_keys` (`ticket_key`) or a
`TlsListener`'s own rotating keys, unless `session_tickets_disabled`; a
client resumes TLS 1.3 (PSK with binders) and TLS 1.2 (tickets) sessions
through `session_cache` (`lru_session_cache`) with Go's checks before
offering one, and `state().did_resume` tells. `TlsErr.kind` is Go's
RecordHeaderError or CertificateVerificationError, read with `err()` on
either connection; `client_conn` and `TlsConn.handshake()` are Go's
tls.Client and Handshake. `TlsCert.with_ocsp_staple` and
`with_signed_certificate_timestamps` are sent to a client that asks,
which reads them in `ConnState`.

## 2026-11-15: fix: the native TLS 1.3 client's alert on a failed verification, and a server without certificates (decision 0644 B3)

- Kind: fix
- Commit: this push
- Found by: golden tls_errors against Go's output
- Go reference: crypto/tls handshake_client.go verifyServerCertificate (bad_certificate for every failure), handshake_server_tls13.go and handshake_server.go getCertificate (errNoCertificates with unrecognized_name) (go1.26.11)
- Affected: Xo 0.51.0 and earlier, native backends
- Test: golden tls_errors (arm64; want equal to the go backend)
- Timing: none
- Shipped in: not yet released

A native TLS 1.3 client that cannot verify the server's certificate
sends bad_certificate, as Go's client does; it sent unknown_ca or
certificate_expired, which only a server sends in Go. A `tls.server`
without certificates or hooks reads the client's hello and answers
unrecognized_name with "tls: no certificates configured", as Go's; it
closed without a word, so the client saw `EOF`.

## 2026-11-15: feature: version, suite and curve preferences, keying material export, the verification and certificate hooks, ClientConfig (decision 0644 B2)

- Kind: feature
- Commit: this push
- Found by: the lang3 crypto/tls audit of 2026-11-15 (~/xo-lead/notes/lang3/crypto-tls-gap.md, items T5, T6, T7, T9; owner approved through the lead)
- Go reference: crypto/tls common.go (Config.MinVersion, MaxVersion, CipherSuites, CurvePreferences, VerifyPeerCertificate, VerifyConnection, GetClientCertificate, GetCertificate, GetConfigForClient, ClientHelloInfo and CertificateRequestInfo with SupportsCertificate, ConnectionState.ExportKeyingMaterial and TLSUnique), cipher_suites.go (CipherSuites, InsecureCipherSuites), handshake_client.go and handshake_server.go (the hooks' call points) (go1.26.11)
- Test: goldens tls_prefs, tls_ekm, tls_verify and tls_certsel (go, arm64, llvm; each want matches Go's output); the keying material of both ends equal between the Go backend and native, TLS 1.2 and 1.3, both directions (~/xo-lead/notes/lang3/evidence/t9-interop.log)
- Timing: none (no hot path changed; the TLS evidence pass of decision 0644 measures --ab against Go)
- Shipped in: not yet released

`client`, `dial` and `ServerConfig` take `min_version`, `max_version`,
`cipher_suites` and `curve_preferences`, applied in Go's order whatever
the list's; `cipher_suites()`, `insecure_cipher_suites()` and Go's
version, suite and curve constants are new. `state().export_keying_material`
(RFC 5705 and 8446) and `tls_unique` are Go's. `ClientConfig`, with
`client_config` and `dial_config`, holds every client setting, with
`verify_peer_certificate`, `verify_connection` and
`get_client_certificate` (a `CertificateRequestInfo` with
`supports_certificate`). `ServerConfig` gains `verify_peer_certificate`,
`verify_connection`, `get_certificate` and `get_config_for_client` (a
`ClientHelloInfo` with `supports_certificate` and the addresses). Each
hook runs where Go's does, with Go's alert and error text.

## 2026-11-15: fix: Go's alert and text where the native TLS handshake differed (decision 0644 B2)

- Kind: fix
- Commit: this push
- Found by: the B2 goldens against Go's output
- Go reference: crypto/tls handshake_client.go (an empty ServerName without InsecureSkipVerify), handshake_server.go (the TLS 1.2 missing client certificate alert), conn.go (io.EOF from a peer closing mid-handshake) (go1.26.11)
- Affected: Xo 0.51.0 and earlier, native backends
- Test: goldens tls_verify and tls_certsel (arm64, llvm; want from Go)
- Timing: none
- Shipped in: not yet released

A native client with `Verify.Full` and an empty host is refused with Go's
text (`tls: either ServerName or InsecureSkipVerify must be specified in
the tls.Config`); before, it verified no name. A TLS 1.2 server that
requires a client certificate and gets none sends handshake_failure, as
Go does (it sent bad_certificate). A server whose client closes during
the handshake reports `EOF`. A server name that is an IP address is not
sent as SNI and the server sees `""`, as Go's hostnameInSNI.

## 2026-11-15: feature: the server side, dial, load_cert, ConnState, close_write and the connection's addresses (decision 0644 B1)

- Kind: feature
- Commit: this push
- Found by: the lang3 crypto/tls audit of 2026-11-15 (~/xo-lead/notes/lang3/crypto-tls-gap.md, items T1, T2, T11; owner approved through the lead)
- Go reference: crypto/tls tls.go (Server, Listen, NewListener, Dial, DialWithDialer, LoadX509KeyPair), conn.go (Handshake, CloseWrite, NetConn, VerifyHostname, LocalAddr, RemoteAddr), common.go (ConnectionState, CipherSuiteName, VersionName, CurveID.String) (go1.26.11)
- Test: goldens tls_server, tls_dial, tls_conn_state and tls_close_write (go, arm64, llvm; each want matches Go's output)
- Timing: none (no hot path changed; the TLS evidence pass of decision 0644 measures --ab against Go)
- Shipped in: not yet released

`tls.server` takes over an accepted ServerConn with a `ServerConfig`
(certificates, ALPN, client auth and its roots); the handshake runs on
the first read, write or `handshake`, within the connection's deadlines.
`tls.listen` and `tls.new_listener` give a TlsListener whose `accept`
returns a TlsServerConn. `tls.dial` dials and runs the client handshake,
with a timeout over both; `load_cert` reads a key pair from files.
`TlsConn.state()` and `TlsServerConn.state()` are Go's ConnectionState,
with `cipher_suite_name`, `version_name` and `curve_name`.
`close_write` sends close_notify and shuts the sending half;
`local_addr`, `remote_addr`, `net_conn` and `verify_hostname` are Go's.

## 2026-11-13: security: at most 16 records or post-handshake messages in a row that do not advance the connection (native)

- Kind: security
- Commit: this commit
- Found by: Go 1.26.11's crypto/tls changes (Lang 2's toolchain bump list), reviewed against the port
- Go reference: crypto/tls conn.go retryReadRecord and handlePostHandshakeMessage, maxUselessRecords (go1.26.11 also counts post-handshake KeyUpdates and resets only on application data or a handshake record before the handshake completes)
- Affected: Xo 0.50.1 and earlier, native backends: clients and servers, TLS 1.2 and 1.3
- Test: std/native/llrt/tls13srv_test.xo (in-memory client and server): Go's TestKeyUpdateSpamPostHandshakeTLS13 in both directions, empty application data records in both directions (all fail without the change)
- Timing: none
- Shipped in: not yet released

A peer could send without limit records that do not advance the connection: empty application data, TLS 1.2 warning alerts, TLS 1.3 compatibility ChangeCipherSpecs, and after the handshake TLS 1.3 KeyUpdates (each a key derivation, and a reply when requested) and session tickets. The 17th in a row now fails the connection with an unexpected_message alert and Go's text, `tls: too many ignored records` or `tls: too many non-advancing records`.

## 2026-11-12: security: a peer's RSA key over 8192 bits is refused (CVE-2023-29409)

- Kind: security
- Commit: this push
- Found by: the decision 0616 security review of RSA (Go vulnerability database GO-2023-1987, checked against Xo's code)
- Go reference: crypto/tls handshake_client.go verifyServerCertificate and handshake_server.go processCertsFromClient, checkKeySize, defaultMaxRSAKeySize (go1.26.1)
- Test: std/native/llrt/tls12_test.xo (certificates with 8192 and 8193 bit RSA keys, Go's limit); TestGoldenRun tls, https and x509 goldens (arm64)
- Shipped in: not yet released

The native TLS client and server (TLS 1.2 and 1.3) now refuse a peer
certificate chain holding an RSA key of more than 8192 bits, with Go's
bad_certificate alert and text (`tls: server sent certificate containing
RSA key larger than 8192 bits`, `tls: client sent ...`), before verifying
any signature. Before, a peer could send huge RSA keys and make Xo spend
CPU time verifying with them, as Go did before 1.19.12 and 1.20.7. The Go
backend runs Go's crypto/tls, which already refused them.

## 2026-11-05: perf: a TLS connection reads into a 16 KiB block, not a 32 KiB one

- Kind: perf
- Commit: this push
- Found by: decision 0506 (bench/results/size-class-waste-2026-11-04.md: a Bytes of n bytes takes n + 24 of a block, so a power of two buffer fell into the class twice its size)
- Go reference: none (Go's size classes are about four per doubling, so its 16 and 32 KiB buffers waste about 1%)
- Test: internal/llvm/testdata/golden tls13_server, tls13_go, tls12_server, tls_client, tls_mtls, tls_deadline, http_tls, http_duplex_h2tls, websocket_tls (arm64, llvm); tls13_server, tls_client, http_tls on wasm
- Timing: none (memory: half the block per read)
- Shipped in: not yet released

The client's and server's socket reads use a 16,352 byte buffer, which fills the 16 KiB size class; 16,384 took the 32 KiB one. The reads loop, so only the read size changes.

## 2026-11-04: perf: a TLS connection's output and data are taken in place

- Kind: perf (size)
- Commit: this push
- Found by: the wasm component size breakdown (decision 0447 queue, component size): tlsio.take_out and take_app
  were 18 KB each of an HTTPS client component
- Go reference: none
- Test: the tls corpora, TestWasm* goldens (the wasip2 TLS client), arm64 and LLVM https goldens
- Size: an HTTPS client (xo-fetch) 9,335 bytes smaller on wasm
- Shipped in: not yet released

tlsio's take_out and take_app read and empty the client's field
themselves instead of calling tls13.take and recv, which passed the whole
client (968 bytes) and stored each of its words back.

## 2026-11-04: change: on wasm a certificate's expiry error shows the current time in UTC

- Kind: behavior (wasm only), size
- Commit: this push
- Found by: the wasm component size breakdown (decision 0447 queue, component size): tzrules was 26 KB of an HTTPS
  client component, reached only by this message's zone; approved by the Lead, 2026-11-04
- Go reference: crypto/x509's CertificateInvalidError text (the current time in time.Local; on wasip1 Go reads the
  zone database through the WASI file system, usually absent, so UTC)
- Test: the tls and x509 corpora on wasm, TestWasm* goldens
- Size: an HTTPS client (xo-fetch) 2,132,945 to 2,081,099 bytes (-51,846; the zone rules, host database reader and TZif parser)
- Shipped in: not yet released

On wasm, `tls13.local_offset` answers 0 without reading TZ or a zone
database, so "certificate has expired or is not yet valid: current time
...Z is after ..." always shows UTC (RFC 3339's Z), and the zone rules are
no longer compiled into a component. Native targets are unchanged.

## 2026-11-03: feature: TLS in a wasip2/wasm command

- Kind: feature
- Commit: this commit
- Found by: decision 0447 R2d, R2e
- Go reference: none
- Test: goldens http_tls, http_tls_keys, http_tls_state, tls_client, tls_coalesced_finish, tls_deadline, tls_mtls, tls_peer_certs, websocket_tls, websocket_tls_deadline as wasip2/wasm commands (TestWasmCommandGoldens)
- Timing: none

tls.client works on a wasip2/wasm command's connection: the native TLS
code reads and writes it over wasi:sockets, the connection's deadlines
apply to the handshake and after it, and a read or write of the plain
connection after the upgrade fails as natively. There are no system roots
on wasm: a client without roots verifies against none (an unknown
authority error), so pass roots. HTTP/2 over TLS is not on wasm yet (ALPN
offers http/1.1 only).

## 2026-11-01: perf: fewer allocations in a TLS 1.3 server handshake

- Kind: perf
- Commit: this commit
- Found by: XO_PROF=heap alloc_objects of 60 handshakes (sha256.Hasher.sum 22%, hkdf.expand_label 35%, cert_flight 24% of the objects), decision 0449 idle connection memory
- Go reference: crypto/hmac keeps the marshaled inner and outer states after the padded key
- Test: TestTLS13ReplayDiff and TestTLSServerReplayDiff (byte compared with Go's crypto/tls)
- Timing: handshakes a second, linux/arm64, tlsrate hs p256 and x25519, 2 warm rounds each: base 14,207 and 14,361 (p256), 14,945 and 14,811 (x25519); new 14,242 and 14,309 (p256), 14,943 and 14,898 (x25519): no change (the handshake is the key exchange and the signature). Go's crypto/tls: not rerun here. Allocations for 2,000 held TLS connections: 1,730,380 to 1,604,409 (-7%)

hmac.Mac keeps the outer hash after its padded key, so a sum copies it
instead of building a hasher and compressing the pad block again;
hkdf.expand of one block builds no output builder; the TLS 1.3 server
reads the leaf's key algorithm once (it parsed the leaf twice).

## 2026-10-30: feature: client certificates on a TLS 1.2 server and client (decision 0433)

- Kind: feature
- Commit: this commit
- Found by: the mTLS work of 2026-10-30 (the TLS 1.3 server had the five ClientAuth modes; a TLS 1.2 client then got no certificate request)
- Go reference: crypto/tls's handshake_server.go doFullHandshake (CertificateRequest, processCertsFromClient, CertificateVerify over the handshake buffer)
- Test: crypto/tls client at MaxVersion TLS 1.2 against the Xo server in each of the five modes (no cert, another CA, no clientAuth usage, a good chain); same rows as golden tls_mtls
- Timing: none (a handshake step only when client auth is on)

tls12srv.xo sends a CertificateRequest (rsa_sign and ecdsa_sign, the
signature algorithms, the CAs' names) after the ServerKeyExchange, reads
the client's Certificate (verified as the TLS 1.3 server does), and after
the ClientKeyExchange its CertificateVerify over every handshake message
so far. A missing certificate where one is required is Go's TLS 1.2
"bad certificate" alert, not TLS 1.3's certificate_required. The peer
and verified chains reach `TlsState` as for TLS 1.3. The TLS 1.2 client
also presents its certificate (tls12.xo: the chain when one is issued by a
named CA and its key signs a scheme the server lists, then a
CertificateVerify over the handshake through the ClientKeyExchange); checked
against crypto/tls's server at MaxVersion TLS 1.2 with RequireAndVerifyClientCert.

## 2026-10-30: feature: TlsConn deadlines

- Kind: feature
- Commit: this commit
- Found by: the backend gap survey of 2026-10-30, gap 5; decision 0430
- Go reference: crypto/tls Conn.SetDeadline, SetReadDeadline, SetWriteDeadline, and Handshake under the conn's deadline
- Test: internal/llvm/testdata/golden/tls_deadline (arm64, LLVM, Go parity): a read past its deadline, then the request goes through; a passed write deadline, and the next write failing too; a handshake against a silent server limited by the Conn's deadline
- Timing: none of its own: the waits are the connection's (prelude.md's conn deadline row); tlsio reads two words per wait

`set_deadline`, `set_read_deadline` and `set_write_deadline` on a
TlsConn set its connection's deadlines. Natively tlsio's waits read the
connection's deadline words at each wait, so one set during a wait
applies, and the bytes of a partly read record stay in the TLS state
across a timeout. A failed write, a timeout included, fails every later
write, as Go's tls.Conn: part of a record may have gone out. The Go
backend sets net.Conn's deadlines under tls.Conn and keeps them across
its own cancellation.


## 2026-10-30: feature: TlsCert, cert, ClientAuth, and client's cert (mutual TLS)

- Kind: feature
- Commit: this commit
- Found by: decision 0433 (gRPC over TLS and service meshes need mTLS)
- Go reference: crypto/tls Certificate, X509KeyPair, ClientAuthType, Config.Certificates on a client (go1.26.1)
- Test: golden tls_mtls (tls.client presenting a certificate to a server that requires and verifies one)

`TlsCert` moved here from std/http, which keeps `http.TlsCert` as an
alias and `http.tls_cert`; `tls.cert(cert_pem, key_pem)` makes one with
std/tls's error. `client` takes a trailing `cert: TlsCert? = None`,
presented when the server asks for a certificate. `ClientAuth` is Go's
five server modes, for `http.Server.with_client_auth`. The native TLS 1.3
client presents its certificate when the server's CertificateRequest
names a CA that issued it (Go's SupportsCertificate), else sends none;
TLS 1.2 still sends none.

## 2026-10-29: feature: peer_certificates and roots_of

- Kind: feature
- Commit: this commit
- Found by: milestone 0.35.0 S5 (std/x509)
- Go reference: crypto/tls ConnectionState.PeerCertificates, x509.CertPool.AddCert (go1.26.1)
- Test: golden tls_peer_certs (a local std/http server's chain as the client sees it, roots_of trusting its CA, and std/x509's verify of the chain)

`TlsConn.peer_certificates()` is the server's chain as it sent it, leaf
first, as std/x509 Certificates; `roots_of(certs)` makes Roots of parsed
certificates, as `roots(pem)` does of a PEM text.

## 2026-10-23: fix: a server read that ends the handshake and cuts a record no longer loses the record's head

- Kind: fix
- Commit: this commit
- Found by: the `http_stream_body_h2` golden hanging in about 1 run in 300 under load (Xo Lang 3's stress loop, ciphertext and record logging)
- Go reference: crypto/tls Conn.readRecord (bytes after the Finished stay in the record buffer)
- Test: golden http_stream_body_h2 (20000 runs, 4 at a time: 66 hangs before, 0 after)
- Regression test: golden tls_coalesced_finish (a proxy joins the client's Finished and its first data in one write, 40 connections: the server before the fix timed out on 3 of 40, after it answers all)

When the client's Finished and its first application data arrived in one
socket read, the server finished the handshake inside that read.
tls13srv.feed and tls12srv.feed keep the head of a record the read cut
in their `rin`, and the server's `pend` was cleared, so after the handshake
the next read's bytes were joined to a record's tail: the next record
header was garbage, no record was complete, and the connection waited
for data that was already read (h2 streamed bodies stalled after the first
64 KiB). The leftover now moves into `pend` once the handshake is done
(tlssrv.take_rin; also tls13srv.take_rin and tls12srv.take_rin).

## 2026-10-23: behavior: TlsErr prints its message (decision 0358)

- Kind: behavior
- Commit: this commit
- Found by: the Intel field report on 0.26.0 (error texts nested Debug output)
- Go reference: net/http, net/smtp and text/template error texts
- Test: golden error_text_http (arm64, LLVM, Go parity)

`Display` of `TlsErr` printed `TlsErr(msg: "...")`; it prints the message.
`Debug` and value comparison are unchanged.

## 2026-10-22: speedup: ChaCha20's NEON kernel loops over the record

- Kind: speedup
- Commit: (this commit)
- Found by: Xo Lang 3's bench/perf/chacha against golang.org/x/crypto (bench/results/chacha-poly1305-2026-10-22.md: xor 1.23x Go)
- Go reference: golang.org/x/crypto/chacha20 chacha_arm64.s xorKeyStreamVX (one loop over every 256 bytes, the counters advanced in a register)
- Test: chacha_blocks4, crypto_prims, tls12_client, tls12_server, tls13 goldens (arm64, LLVM with Go parity), TestConstantTimeLLVM, test/codegen

ChaCha20 called the four block kernel once per 256 bytes, storing the
four counters into its state first. cpu.chacha_stream4 runs the same
kernel as one loop over the whole run of 256 byte groups, the counters
advanced with a vector add (decision 0329 addendum). Docker linux/arm64,
`xo bench --ab`, 20,000 records of 16 KiB: ChaCha20 alone 0.888 of
main's time (1.13x Go's before, 1.005x after), seal 0.919. amd64 and wasm
run the portable body as before.

## 2026-10-22: speedup: AES-GCM records eight blocks a round on arm64

- Kind: speedup
- Commit: 386339233 (the kernel 560fdacae before it)
- Found by: Xo Lang 3's bench/perf/aesgcm against Go's crypto/cipher (Go 1.73x seal, 1.83x open after the four block kernel)
- Go reference: crypto/internal/fips140/aes/gcm/gcm_arm64.s gcmAesEnc and gcmAesDec (round keys in registers, eight blocks, Karatsuba, one reduction per 128 bytes)
- Test: cpu_prims golden (672 aes_gcm8 lines against the portable body and Go's reference), tls*, crypto* goldens (arm64, LLVM with Go parity), TestCryptoXoDiff, TestTLSDiff, TestConstantTimeLLVM

The AES-GCM key now holds H^8 to H (`Gcm.hk`, H^8 first; the four block
kernels and GHASH read from H^4, `HK4`), and on arm64 a record's 128 byte
multiple runs through `cpu.aes_gcm8` (compiler/ssa a64aesgcm8.xo), a last
64 bytes through the four block kernel. `xo bench --ab` on the Mac (16 KiB
records, B / A): seal cpu 0.851 (0.792 to 0.913), instructions 0.918; open
cpu 0.851 (0.833 to 0.955), instructions 0.921; wall within noise (load).
Against Go's twin Xo still runs 1.58x (seal) and 1.66x (open) the
instructions, about a fifth of them the bench's new key per record
(`new_gcm`, which Go's loop does once; TLS keeps its key).

## 2026-10-22: speedup: TLS 1.2 AES-GCM records sealed in place from the caller's buffer

- Kind: speedup
- Commit: 01f86921c
- Found by: XO_PROF=cpu of the tlsrate bulk server in Docker, TLS 1.2 against TLS 1.3 (Xo Lang 3): libcstr.copy_words and asn1.cat only in the 1.2 profile, server CPU 372 against 298 us/MB
- Go reference: crypto/tls conn.go (halfConn.encrypt seals in the record buffer)
- Test: native/llrt/tls12 module test (seal_at equals seal, byte for byte, for both key sizes, 27 lengths up to 64 KiB and three sequence numbers, and the records open), tls12_client, http_tls and http_tls_keys goldens (arm64, LLVM with Go parity), TestTLSDiff

TLS 1.3's server write sealed the response from its address, but the TLS 1.2
server copied the whole write into a string, sliced it into records, and
joined the records. `tls12.seal_at` and `Gcm.seal_into_aad_at` seal each
16 KiB record straight from the caller's address (only a tail under 64 bytes
is copied), build the additional data and nonce words without the small
lists `u64` and `asn1.cat` allocated, and join the records once, as
`tlsrec.seal_at` does. `xo bench --ab` in Docker linux/arm64 (B / A, 4 GiB
TLS 1.2 download from the tlsrate server, 11 rounds, load 6 to 7): wall 0.921
(95% 0.873 to 0.932), cpu_ms 0.910 (0.794 to 0.979); a second run 0.888 and
0.822 (both within noise at that load). The Mac cannot show it: loopback
`sendto` is 84% of the server there. The rest of the gap to Go is the AES
kernel (the same in TLS 1.3) and Go's TLS 1.2 write being faster than its own
TLS 1.3 one.
bench/results/aesgcm-2026-10-22.md.

## 2026-10-22: speedup: AES-GCM seal and open on the interleaved AES and GHASH kernel

- Kind: speedup
- Commit: df2b7ce39
- Found by: bench/perf/aesgcm profile after the fused CTR kernel: GHASH 53% of seal (Xo Lang 3; kernel by Xo Lang 1, 0f5353597)
- Go reference: crypto/cipher's GCM (gcmAesEnc and gcmAesDec interleave the rounds with the products)
- Test: tls_test (seal_at over chunk boundaries), tls12_client, http_tls, http_tls_keys and crypto_prims goldens (arm64, LLVM with Go parity); TestTLSDiff, TestCryptoXoDiff, TestConstantTimeLLVM

`seal_w`, `seal_into`, `seal_into_aad`, `seal_into_at`, `open_w` and
`open_from` hand the whole 64 byte chunks of a record to
`cpu.aes_gcm_enc10/12/14` or `aes_gcm_dec10/12/14`, which run the AES
rounds of one chunk with the GHASH products of the previous one in the same
loop (open hashes the ciphertext before it stores the plaintext); the
tail (under 64 bytes, and the TLS inner plaintext's last byte) and the tag
are as before. `xo bench --ab` on the Mac (B / A), bench/perf/aesgcm 16 KiB
records, 10 rounds: seal wall 0.827 (95% 0.809 to 0.841), open wall 0.790
(0.777 to 0.797); instructions 1.063 and 1.059 (the kernel reloads the round
keys each round), cpu_ms 0.75. Go's crypto/cipher on the same loop is still
1.73x (seal) and 1.83x (open) faster in wall.
bench/results/aesgcm-2026-10-22.md.

## 2026-10-22: speedup: AES-GCM counter, rounds and xor in one fused kernel

- Kind: speedup
- Commit: a804aed61
- Found by: bench/perf/aesgcm after the fused GHASH step: the scalar counter stores and word xor around the per call AES intrinsic (Xo Lang 3; kernel by Xo Lang 1, 47312b2f7)
- Go reference: crypto/cipher's GCM (gcmAesEnc fuses CTR, AES and GHASH)
- Test: tls_test (seal_at over chunk boundaries), tls12_client, http_tls, http_tls_keys and crypto_prims goldens (arm64, LLVM with Go parity); TestTLSDiff, TestCryptoXoDiff, TestConstantTimeLLVM

`ctr_at` and `ctr_at_a` hand the whole 64 byte chunks of a record to
`cpu.aes_ctr10`, `aes_ctr12` or `aes_ctr14` in one call (counters built in
vector registers, four AES chains, the xor with the data, the round keys
held in registers); the unrolled scalar loop is removed and the tail still
goes through `enc_at`. `xo bench --ab` on the Mac (B / A), bench/perf/aesgcm
16 KiB records: seal wall 0.935 (95% 0.919 to 0.940), instructions 0.755;
open wall 0.938, instructions 0.765. bench/results/aesgcm-2026-10-22.md.

## 2026-10-22: speedup: AES-GCM hashes with the fused GHASH loop and unrolls its whole chunks

- Kind: speedup
- Commit: ba0e97a7c
- Found by: bench/perf/aesgcm profile after the four-block rounds: ghash 37%, the counter and xor loop 36% (Xo Lang 3)
- Go reference: crypto/cipher's GCM (assembly)
- Test: tls_test (seal_at over chunk boundaries), tls12_client, http_tls and crypto_prims goldens (arm64, LLVM with Go parity); TestTLSDiff, TestCryptoXoDiff, TestConstantTimeLLVM

`ghash_hw` hashes the multiple of 64 bytes with `cpu.ghash_blocks` (Xo
Lang 1, 7fcaa337b: one NEON loop, state and H powers in vector registers)
instead of a `ghash64` call per chunk, which is removed; TLS 1.3's seal no
longer hashes each chunk inside the CTR loop (the data is hot in L1
either way) and ghashes the record once. `ctr_at` and `ctr_at_a` write the
counter blocks and xor the eight words of a whole chunk unrolled, with
no per-word range test. `xo bench --ab` on the Mac (B / A), bench/perf/aesgcm
16 KiB records: hash step wall 0.951 (seal) and 0.957 (open),
instructions 0.85; unrolled chunks wall 0.841 and 0.821, instructions
0.71 and 0.72 (together 0.80 and 0.78 wall of the four-block step); Go's
instruction count is now 0.47 of Xo's (was 0.25).
bench/results/aesgcm-2026-10-22.md.

## 2026-10-22: speedup: AES-GCM rounds four blocks at once, TLS 1.2 records sealed in one string

- Kind: speedup
- Commit: 75dd849d6
- Found by: tlsrate bulk on main 35d244cce (quiet Docker linux/arm64): TLS 1.3 AES-GCM 0.50 of Go, TLS 1.2 AES-GCM 0.35 (arm64) and 0.41 (LLVM) (Xo Lang 3; bench/perf/aesgcm splits it)
- Go reference: crypto/aes and crypto/cipher's GCM (assembly, CTR and GHASH fused)
- Test: tls_test (seal and open over record sizes), tls12_client, http_tls and crypto_prims goldens (arm64, LLVM with Go parity); TestTLSDiff, TestCryptoXoDiff, TestConstantTimeLLVM

`enc_at` calls `cpu.aes_encNNx4` (Xo Lang 1, 8e0a72d4c) for a full chunk of
four counter blocks: four independent AESE chains instead of one
dependent chain four times. TLS 1.2 `seal` writes the header, explicit
nonce, ciphertext and tag into one string (`Gcm.seal_into_aad`, before:
`Gcm.seal`, `cat2` of the nonce and `asn1.cat` of the record, two 16 KiB
copies) and returns a lone record as is; `tls12srv.send` skips the
`cat2` onto an empty out buffer. `xo bench --ab` on the Mac (B / A):
bench/perf/aesgcm seal wall 0.879, open 0.874 (instructions 0.90); TLS
1.2 AES-GCM 256 MiB bulk through the tlsrate server (wall, 10 rounds)
0.939. Still 3 to 4x Go's instruction count per record: GHASH (scalar
carry-less multiplies through general registers) and the counter and xor
loop are next (a fused NEON kernel).
bench/results/aesgcm-2026-10-22.md.

## 2026-10-22: speedup: Poly1305 absorbs two blocks per step

- Kind: speedup
- Commit: 83af5520d
- Found by: tlsrate bulk TLS 1.2 ChaCha20-Poly1305 at 0.73 of Go (Xo Lang 3; bench/perf/chacha splits it)
- Go reference: golang.org/x/crypto/poly1305 (64 bit limbs); the limbs stay poly1305-donna's 26 bit
- Test: crypto_prims (RFC 8439 vectors, every length to 200), chacha_blocks4, tls12_client goldens (arm64, LLVM with Go parity); TestCryptoXoDiff, TestConstantTimeLLVM, TestTLSDiff; test/codegen intrinsics

Poly1305 had Go's instruction count but ran 1.5x slower: each block
waited for the last one's multiply and carries. `absorb` now takes two
blocks per step, h = (h + m0) r^2 + m1 r (r^2 computed in `poly_new`),
and one block for an odd tail. Constant time as before (no branch on
data). bench/perf/chacha, 16 KiB records, `xo bench --ab` on the Mac
(B / A wall): seal 0.836, open 0.844, poly1305 alone 0.571; Linux
arm64: poly1305 0.126 s to 0.072 s (Go 0.079), seal 0.337 to 0.292 s
(Go 0.258). TLS 1.2 ChaCha bulk 0.73 before, 0.82 to 0.86 after (loaded).
bench/results/chacha-poly1305-2026-10-22.md.

## 2026-10-22: perf: AES-GCM goes back to its own GHASH body (cpu.ghash4 was slower in the loop)

- Kind: perf
- Commit: 344764528
- Found by: tlsrate bulk (Xo Lang 3, quiet Docker linux/arm64)
- Go reference: none
- Test: std/native/llrt/tlsrec_test.xo; tls, crypto goldens (arm64)

The change that called cpu.ghash4 from ghash_hw and ctr_at_a (b9092b2b6)
cut the instruction count 12.6% (callgrind, 16 MiB TLS 1.3 download) but
cut throughput 24% (bulk TLS 1.3, 256 MiB, two interleaved rounds:
1830 and 1858 MBps before, 1398 and 1405 after). It is reverted: the
inlined body is back in the fused loop. cpu.ghash4 stays in cpu.xo.

## 2026-10-22: speedup: a server read forgets stale readiness first

- Kind: speedup
- Commit: c30b3ddf5
- Found by: strace per request (Xo Lang 3, HTTP/2 one stream: 1.8 EAGAIN reads a request against Go's 1.1)
- Go reference: none (Go's netFD reads first and waits on EAGAIN)
- Test: tls, tls12, tls13, http_tls, websocket_tls, http2, crypto goldens (arm64, LLVM); wasm TLS and Map goldens

The edge that announced data stays set in the descriptor until a wait
consumes it, so a read that had already taken the data left a flag that
made the next wait return at once for a read that found nothing. fill
now clears the flag before its read (an edge after the clear keeps it).
strace, linux/arm64, HTTP/2 one stream, tlsrate: syscalls per request
10.5 to 8.4, reads 2.9 to 2.0 (EAGAIN 1.8 to 1.1), epoll_pwait 2.9 to
2.5, futex 3.6 to 3.0.

## 2026-10-22: speedup: GHASH of a 64 byte chunk written out in the fused CTR loop

- Kind: speedup
- Commit: d38115df3
- Found by: profile (Xo Lang 3, bulk TLS 1.3 download: aesgcm.ghash64 26% of server CPU, called once per chunk)
- Go reference: none (call overhead only)
- Test: std/native/llrt/tlsrec_test.xo; tls, tls12, tls13, http_tls, websocket_tls, crypto goldens (arm64, LLVM); wasm TLS and Map goldens

ghash64's body is now in ctr_at_a's loop (the inliner leaves the call: the
function is too big), so a chunk no longer pays a call and a returned
pair. valgrind callgrind, linux/arm64, 16 MiB TLS 1.3 download: 142.89 M
to 141.34 M instructions (-1.1%); ghash64 is 25.9% of them, so the
four-blocks-a-reduction body is where the rest is (a NEON multiply is the
next step).

## 2026-10-22: speedup: AES-GCM response records sealed from the caller's bytes, GHASH fused with the CTR pass

- Kind: speedup
- Commit: 93f258200
- Found by: profile (Xo Lang 3, bulk TLS 1.3 download: libcstr.copy_words 10%, CTR and GHASH as two passes)
- Go reference: crypto/internal/fips140/aes/gcm gcm_arm64.s (gcmAesEnc: one pass over each block)
- Test: std/native/llrt/tlsrec_test.xo (seal_at equals seal for sizes around the 64 byte chunks, the record opens); tls, tls12, tls13, http_tls, websocket_tls, crypto goldens (arm64, LLVM); wasm TLS and Map goldens

A TLS 1.3 AES-GCM response record was copied into an inner plaintext
string, encrypted into the record, then hashed in a second pass. It is now
encrypted straight from the caller's bytes (no copy) and each 64 byte
chunk of ciphertext is hashed right after it is written, while it is in
cache. Server CPU samples of a 3 x 256 MiB bulk download in Docker
(linux/arm64, loaded machine): 703 ms to 508 ms.

## 2026-10-22: speedup: ML-KEM's NTT loops in NEON on arm64

- Kind: speedup
- Commit: 177602f83
- Found by: decision 0336's alternatives (Xo Lang 4)
- Go reference: none (Go's crypto/mlkem is scalar Go)
- Test: crypto_mlkem, tls13_server, tls13_go, tls_client, tls_mlkem_off, tls13_rfc8448, tls12_server, cpu_prims goldens (arm64 and LLVM on the Mac); compiler/macho tests of the new encodings

The X25519MLKEM768 key share's NTT, inverse NTT and NTT domain products
run four coefficients a NEON register on arm64 (both backends; decision
0336's addendum). The crypto_mlkem golden on the Mac: native
793,576,441 to 634,053,655 instructions, LLVM 849,332,618 to
710,645,372, output identical.

## 2026-10-22: speedup: ML-KEM's NTT loops in SSE2 on x86-64

- Kind: speedup
- Commit: 56e4f2338
- Found by: profile (Xo Lang 4, tls-newconn amd64 Docker callgrind per function)
- Go reference: none (Go's crypto/mlkem is scalar Go)
- Test: crypto_mlkem, tls13_server, tls13_go, tls_client, tls_mlkem_off goldens (arm64 and LLVM on the Mac, native amd64 in Docker)

The X25519MLKEM768 key share's NTT, inverse NTT and NTT domain products
ran as scalar loops on x86-64. Decision 0336: two coefficients an SSE2
register on both x86-64 backends. A tls-newconn handshake per request on
linux/amd64: native 3,202,802 to 3,115,327 instructions, the three loops
43% fewer; arm64 and wasm run the same portable code as before.

## 2026-10-21: speedup: ChaCha20 four blocks at a time in vector registers

- Kind: speedup
- Commit: 7f6e6c203
- Found by: profile (Xo Lang 3, bench/results/tls-h2-vs-go-2026-10-21.md)
- Go reference: golang.org/x/crypto/chacha20 chacha_arm64.s (four blocks in NEON)
- Test: internal/llvm/testdata/golden/chacha_blocks4 (every length class around 256 bytes, against Go's ChaCha20); crypto_prims, tls12_server, tls12_client, tls13 goldens

TLS ChaCha20-Poly1305 records computed one 64 byte block at a time in
scalar code. Decision 0329: four blocks (256 bytes) at a time in vector
registers (NEON on arm64, LLVM vectors), written straight into the
record's buffer. ChaCha20 itself takes a quarter of the instructions on
arm64 (2,000 x 16 KB: 837 to 197 million native, 881 to 192 million
LLVM); amd64 and wasm run the same portable code as before.

## 2026-10-21: speedup: a TLS client handshake on macOS without a zone lookup or slow symbol lookups

- Kind: speedup
- Commit: 7b590102
- Found by: Xo lang 4's profile of the arm64 TLS client (open and readlink in every handshake)
- Go reference: none
- Test: internal/llvm/testdata/golden/tls_client, tls13_go, tls12_client, http_tls (the expired certificate texts in time.Local); a local Go server with a self-signed certificate, 500 dials verified by the system (Mac)

Every client handshake (std/tls and std/http's https) read the
/etc/localtime link and looked up the local zone, which only a failed
verification's message uses; it is found now when that message is made.
On macOS the Security framework's functions are looked up through its
handle, opened once, where each lookup searched every loaded image (40
to 51 us a symbol, a dozen a handshake). 500 dials whose verification
fails on the Mac: 506 to 154 ms of CPU, 1,570 to 394 ms of wall time.

## 2026-10-20: feature: a TLS client on a dialed connection

- Kind: feature
- Commit: dfc2ef4e
- Found by: survey
- Go reference: crypto/tls Client, Config.InsecureSkipVerify and VerifyPeerCertificate; crypto/x509 CertPool.AppendCertsFromPEM (go1.26.1)
- Test: internal/llvm/testdata/golden/tls_client (arm64, LLVM, and Go agree); std/native/tls_test.xo; cmd/xo TestVetVerifyNone; scripts/pgtls/run.sh (postgres:16 in Docker: verify-full, verify-ca, require; arm64 and Go agree)

`tls.client(conn, host)` upgrades a connection the program dialed to TLS
(Postgres's SSLRequest, SMTP STARTTLS, Redis), with `Verify.Full` (chain
and host name), `ChainOnly` (libpq's verify-ca), or `None` (encryption
only, reported by `xo vet` as XO0902), and private roots with
`tls.roots(pem)`.

## 2026-11-06: feature: tls.client verify_conn, tls.pin_sha1 and tls.pin_sha256

- Kind: feature
- Commit: this commit
- Found by: Xo Azure 1 (Service Fabric managed identity pins the SHA-1 thumbprint of the server's certificate), decision 0541
- Go reference: tls.Config.VerifyConnection; MSAL's servicefabric.go thumbprint check (sha1 of the leaf, constant time)
- Test: golden tls_verify_conn (go, arm64, llvm)
- Shipped in: not yet released

`tls.client(..., verify_conn: f)` calls `f` with the server's certificates after the handshake; an `Err` text fails the connection.
`tls.pin_sha1(pin)` and `tls.pin_sha256(pin)` make such a function from a hex pin (colons and spaces ignored) compared with the leaf's
digest in constant time.

## 2026-12-08: test: the server's keying material export is asserted at TLS 1.3 too (task #1728)

- Kind: test
- Commit: this push
- Found by: task #1728 (the TLS 1.3 server failure #1710 noted below)
- Test: std/tls_test.xo "the server exports the same keying material as
  the client (TestHandshakeServerExportKeyingMaterial)" now checks TLS 1.3
  and 1.2; 30 of 30 runs pass on darwin/arm64

The TLS 1.3 failure #1710 noted was the test's, not the server's. The
test ran the server in `spawn_background`, which is canceled when the
scope's body (the client) ends, and at TLS 1.3 the client finishes before
the server has read its Finished, so the server's read ended canceled and
handshake() returned `tls: handshake failed`. In 500 TLS 1.3 handshakes a
shape only the last connection failed, every time, and a client that
reads the server's reply never did. The server now runs in `spawn`, which
the scope waits for.

## 2026-12-08: test: the Go handshake tables are ported and the rest cited (task #1710)

- Kind: test
- Commit: this commit
- Found by: task #1710 (Go unit-test parity: gotestparity had 24 of 114 crypto/tls tests named, 90 missing, 308 cases)
- Test: std/tls_test.xo on std/tls (20 passed, arm64 and LLVM); gotestparity -module tls now reports 114 of 114 tests named, 0 cases missing

The live handshakes scripts/tlsinterop runs over a loopback socket gained two
tables. `TLS_SUITE` offers each TLS 1.2 suite std implements for an ECDSA
certificate (c009, c00a, c02b, c02c, cca9): Go negotiates it and std must
report the same suite. `TLS_CURVE` sets the server's and client's
key-exchange preferences for X25519 and P-256, including the crossed pairs
where Go fails with `remote error: tls: handshake failure` and the row where
the server's order wins; std matched all five. A new test has the server
export the same 42 bytes of keying material as the client at TLS 1.2
(TestHandshakeServerExportKeyingMaterial).

The 79 tests left are cited in std/tls_test.xo with one reason each: Go's
recorded transcripts and RSA or Ed25519 certificates std/x509 cannot issue,
the session-ticket store, context cancellation, Go's raw handshake harness,
Go-only Clone/JSON/Dialer/deadline APIs and QUIC. One finding while porting, not
fixed here: at TLS 1.3 the server's TlsServerConn.handshake() can return
`tls: handshake failed` before it reads the client's Finished (the state
then reports version 0), while the client's handshake succeeds and the
client's export_keying_material returns 42 bytes. It reproduced on the
linux/arm64 gate after passing locally, so the TLS 1.3 server-side export
is a timing-dependent gap in the native handshake path; the test asserts
the deterministic TLS 1.2 row. Follow-up: make the server handshake wait
for the client's Finished rather than failing, then add the 1.3 row.
