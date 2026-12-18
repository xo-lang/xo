kind: review
module: tls
part: the native TLS client and server (std/tls.xo, std/native/tls.xo, std/native/llrt/tls12.xo, tls12srv.xo, tls13.xo, tls13srv.xo, tlsrec.xo, tlsneg.xo, tlsticket.xo, tlscache.xo, tlsech.xo, tlsio.xo); certificate parsing and chain checks are std/evidence/x509/review.md's
result: pass
commit: e40845618b
source: 455bfbdd869575326a43e7538e2b38081d325f703c59987ec52482deed34b3db
date: 2026-12-18
host: darwin/arm64 (module tests on arm64 and LLVM), linux/arm64 host 1 (dudect, exclusive), linux/arm64 host 2 (gates)
command: read the changes 24fe3f730e..e40845618b (8594452dd9, task #2427: Go unmarshal checks for TLS 1.2 and 1.3 messages and alert levels) against Go go1.26.11 crypto/tls (/usr/local/go/src/crypto/tls); the prior review of the 15 Go advisories stands, since none of the code they cover changed
measure: 253 executed lines changed since 24fe3f730e (tls12srv.xo 208, tls13srv.xo 45); every peer-controlled length and index read is bounds-checked before use, the message-type and alert dispatch matches Go conn.go unmarshalHandshakeMessage and readRecordOrCCS, and the advisory table and earlier findings stand; no finding

Security review of std/tls for decision 0616, by Xo Lang 3. Every
advisory was compared with Go's crypto/tls (go1.26, the source under
`go env GOROOT`) and checked with a module test in
std/native/llrt/*_test.xo run on arm64 and LLVM. Every fix has a test
that fails without it.

The Go backend uses its Go toolchain's crypto/tls, whose advisories are
the toolchain's; this review covers the native backends (arm64, x86-64,
LLVM, wasm's TLS through the same llrt code).

## 1. Go's CVE history

| Advisory | Defect | Xo before | Fix and test |
|---|---|---|---|
| GO-2025-4008 (CVE-2025-58189) | ALPN error text holds the client's raw protocol names | raw bytes in the error | 8c4d09e8c (quoted as Go's %q); tls12srv_test.xo and tls13srv_test.xo "an ALPN mismatch quotes the client's protocols" |
| GO-2026-4340 (CVE-2025-61730) | handshake messages after the ClientHello in its record read under the next keys | read on | eeacd32c9 (refused before the read keys change); tls13srv_test.xo "a handshake message in the ClientHello's record past the ClientHello is refused" |
| GO-2026-4337 (CVE-2025-68121) | a session ticket resumes where a client certificate is required | resumed | this review's stack (Go's checkForResumption needClientCerts: AUTH_REQUIRE_ANY and AUTH_REQUIRE_AND_VERIFY never resume); tls12srv_test.xo and tls13srv_test.xo "a ticket resumes only where no client certificate is required" |
| GO-2026-5856 (CVE-2026-42505) | ECH outer hello leaks the PSK identity | not affected (the outer hello offers none) | tls13srv_test.xo "with ECH the outer hello offers no PSK identity" |
| GO-2026-6607 (CVE-2026-97031) | repeated ECH outer extension references amplify memory | not affected | tlsech_test.xo "outer_extensions: one reference list, in the outer's order, never rewinding or naming ECH" |
| GO-2026-4870 (CVE-2026-32283) | unauthenticated KeyUpdate records keep a connection | not affected (MAX_USELESS 16, tls13.xo:622) | tls13srv_test.xo "16 KeyUpdates are read, the 17th is one too many", "a client's KeyUpdates past 16" |
| GO-2026-6090 (CVE-2026-56862) | post-handshake messages unlimited | not affected (the same count, and MAX_HANDSHAKE) | the same tests, and "17 empty application data records are one too many" |
| GO-2023-1570 (CVE-2022-41724) | large handshake records panic | not affected (MAX_HANDSHAKE 65536) | tls13srv_test.xo "a client Certificate may be 262144 bytes, other messages 65536" |
| GO-2023-2044 (CVE-2023-39321) | QUIC post-handshake message panic | not affected | the same test, QUIC part |
| GO-2023-2045 (CVE-2023-39322) | QUIC post-handshake messages unbounded | not affected (65536) | the same test |
| GO-2023-1987 (CVE-2023-29409) | peer RSA keys of any size cost CPU | not affected (MAX_TLS_RSA_BITS 8192, x509cert.xo:2266) | tls12_test.xo "a peer RSA key over 8192 bits is too large for TLS, 8192 is not" |
| GO-2022-0531 (CVE-2022-30629) | ticket_age_add not random | not affected (rand.next_bytes(4) per ticket) | read |
| GO-2021-0154 | disabled session tickets kept a zero key a client could seal with | not affected (no ticket_keys: no ticket opens) | tls12srv_test.xo and tls13srv_test.xo "with session tickets off (no ticket_keys) no ticket resumes" |
| GO-2021-0243 (CVE-2021-34558) | a certificate key of the wrong type panics the client | not affected (the key type is checked against the suite's signature before use) | read |
| GO-2023-2375 (CVE-2023-45287) | RSA key exchange timing | not applicable: Xo implements no RSA key exchange | |

## 2. Limits on hostile input

| Limit | Where | At the limit | Past it |
|---|---|---|---|
| record before the version is known, 18432 (Go's maxCiphertext) | tls13.xo MAX_CIPHER_ANY, tls13srv.xo MAX_CIPHER_ANY | waits for the body | record_overflow, "tls: oversized record received with length 18433" (fixed by this review: it was 16640, so a large ClientHello Go takes was refused) |
| TLS 1.3 record after it, 16640 (maxCiphertextTLS13) | tlsrec.xo:30, checks tls13srv.xo:457, tls13.xo:502 | waits | record_overflow |
| TLS 1.2 record, 18432 | tls12.xo:59, checks tls12.xo:1065, tls12srv.xo:255 | waits | record_overflow |
| plaintext, 16384 | tls12.xo:58, tlsrec.xo:27 | opens | record_overflow |
| handshake message, 65536 | tls12.xo:107, tls13.xo:112, tls13srv.xo:105 | read | refused |
| client and server Certificate message, 262144 (maxHandshakeCertificateMsg) | tls12.xo:108, tls13.xo:115, tls13srv.xo:109 | read | refused (the TLS 1.2 one added by this review) |
| non-advancing records (KeyUpdate, empty records), 16 | tls13.xo:622, checks :627 and :636 | read | "tls: too many non-advancing records", "tls: too many ignored records" |
| peer RSA key, 8192 bits | x509cert.xo:2266 | used | refused |
| QUIC post-handshake message, 65536 | tls13srv.xo | read | refused |

Tests: tls13srv_test.xo "a record may be 18432 bytes before the version
is known and 16640 after it" (both sides, both limits, fails before the
fix), "a client Certificate may be 262144 bytes, other messages 65536",
the KeyUpdate and empty record tests, tls12_test.xo's RSA size test.

## 3. Constant time

Secret compares all go through ct.bytes_equal: Finished verify data
(tls12srv.xo:1516, tls12.xo:1925, tls13.xo:1854, tls13srv.xo:1766), the
PSK binder (tls13srv.xo:1212), the ECH accept confirmations (tls13.xo:929
and 1258), the CBC MAC (tls12.xo:665), the ticket's MAC (tlsticket.xo:185). The AEAD
tags are checked by the AEAD code (std/evidence/crypto/review.md).

TLS 1.2 CBC records (the ECDHE CBC-SHA suites, enabled by default as in
Go): the review found a Lucky13 leak. open_cbc removed the padding, then
hashed the record with a plain HMAC, so the number of SHA-1 blocks
hashed told the padding length, and the MAC read and compare ran on a
length that depended on it. Measured before the fix: arm64, 10^5
measurements, ok256 vs badpad |t| 4.80; LLVM -O0, 2 x 10^4, 11.06. Go's
own CBC code has the same partial protection (it hashes extra blocks
but not a constant number). Fixed as BoringSSL's
EVP_tls_cbc_digest_record: tls12.xo mac_cbc_ct hashes every block a
valid padding allows, the length block chosen by masks
(sha1.compress_block over a masked block, ct.pick of the state), and
mac_at reads the MAC from the decrypted record by a mask over every
offset the padding allows. Tests: tls12_test.xo "the constant time CBC
MAC and its read match mac_cbc and a slice for every length the
padding allows" (10 record sizes, every padding), "the CBC timing
classes are what they say", and the dudect test.

dudect (tls12_test.xo "dudect: a CBC record's check takes the same time
whatever its padding and MAC"): classes ok1 (1 byte of padding), ok256
(256), badmac, badpad, in one pool, 7 pairs including 2 A/A pairs, and
an early exit control that must exceed 4.5.

The pairs compare only records with the same outcome: ok1 with ok256
(the padding length of a record that opens), badmac with badpad (why a
record fails), and two A/A pairs. Whether a record opens is public, as
in every TLS stack: a record that fails ends the connection with an
alert the peer sees, so success against failure is not a secret and is
not measured.

The mask based code alone was not enough on host 1, an Apple M4 Pro core
running a Linux VM: its first 10^6 run still read ok1 vs ok256 13.3 on
arm64 though no branch or address depended on the padding. Arm's DIT bit
(Data Independent Timing, decision 0619) makes the core's data
processing instructions take the same time whatever their operands; the
Apple cores time some without it. open_cbc now runs under ct.dit_on and
ct.dit_off (tls12.xo open_cbc_at), as the AEADs and the other constant
time code do; tls12_test.xo "a CBC record is opened with DIT set where
the CPU has it, and DIT is as before after" fails without it
(gotchas/dudect-needs-dit-on-apple.md).

Results at 10^6 measurements on host 1 (exclusive), after the fix:

| Backend | Run | ok1 vs ok256 | badmac vs badpad | ok1 vs ok1 | badpad vs badpad | control |
|---|---|---|---|---|---|---|
| LLVM | 1 | 3.72 | 3.07 | 0.59 | 0.78 | 30892 |
| arm64 | 1 | 1.88 | 1.69 | 1.06 | 1.95 | 85056 |
| arm64 | 2 | 2.13 | 2.37 | 0.97 | 2.79 | 85739 |

Before DIT, the same pairs on arm64 read 13.3 and 13.6 (ok1 vs ok256)
in one run; an A/A pair read 4.8 once in that series, the host's noise
at this size, which is why the result is two runs on arm64. The "|t| up
to 278 between paddings" in open_cbc_at's doc comment is a different
measurement: the decryption and MAC read stage timed alone (the stage
isolating experiment that found the cause), without DIT; with DIT that
stage read 0.7 to 1.6.

x86-64 has no DIT, so the CBC path there rests on the mask based code
alone. It was measured on the linux/amd64 host on 2026-11-19 (ce4d4fdcd,
task #402; tls12.xo and the ct code are unchanged since), 10^6
measurements, one run per backend:

| Backend | ok1 vs ok256 | badmac vs badpad | ok1 vs ok1 | badpad vs badpad | control |
|---|---|---|---|---|---|
| x86-64 (native) | 1.39 | 1.34 | 1.64 | 1.08 | 302713 |
| LLVM | 1.45 | 1.19 | 0.64 | 0.67 | 121420 |

Every pair is under the 4.5 threshold, at the level of the A/A pairs,
and the control fires on both, so no padding or MAC failure timing
difference shows on x86-64.

## 4. Fault behaviour

Three fault sites in the TLS code, none reachable from input:

- tls12srv.xo:1495 and tls13srv.xo:1560, `s.peer_leaf ?? fault(...)` in
  client_verify: the state is WAIT_CVERIFY only after the client's
  Certificate set peer_leaf (tls12srv.xo:1366 goes to WAIT_CCS when the
  client sent none; tls13srv.xo:1515 sets peer_leaf before 1520 sets the
  state).
- tlsech.xo:540, `seal ... or_fault`: hpke's Sender.seal fails only for
  an export-only AEAD, and tlsech.xo:530 takes only AEADs 1 to 3 from the
  server's ECH config before the sender is made.

Everything else a peer sends ends in an alert and an error text. The
fuzz evidence (fuzz.md: TestTlsFuzz and TestPemFuzz, 10^6 cases each on
arm64 and LLVM) found no fault; stress.md and race.md hold the
concurrent runs.

## 5. Defaults

- Versions: TLS 1.2 and 1.3 (min_version 0); nothing older is
  implemented.
- Cipher suites (tls12.xo:112, tls12srv.xo:935): Go's defaults with
  ECDHE, the AEADs first, then the ECDHE CBC-SHA suites, which Go also
  enables (now constant time, section 3). No RSA key exchange, 3DES or
  RC4 is implemented, so insecure_cipher_suites() is empty.
- Verification: Verify.Full by default. Verify.ChainOnly and
  Verify.None are marked INSECURE in their doc comments (added by this
  review, std/tls.xo); Verify.None is refused without a verify_conn
  that pins the certificate ("tls: Verify.None needs a verify_conn",
  tlsio.xo:395).
- Renegotiation is refused (Go's RenegotiateNever, tls12.xo:1211).
- Session tickets need ticket_keys; a server without them resumes
  nothing (GO-2021-0154 row).

## Sign-off

xo-lang-1, 2026-11-19: read against d7520dcad std/native/llrt/tls*.xo,
x509cert.xo and tlsio.xo: every limit constant and check line, the
bytes_equal sites, the 3 fault sites, the renegotiation refusal
(no_renegotiation alert), the Verify.None refusal, and open_cbc's DIT wrap
and masked mac_cbc_ct/mac_at (loop bounds from dec.len() only) match the
text. dudect was not rerun. Its notes (the compare sites named, the 278
figure placed, x86-64 not measured) are folded in above; x86-64 was
measured afterwards (task #402, section 3).

## Refresh 2026-12-01

Changes since d7520dcad read against the checklist (task #1072, Xo Lang 2):
232ca1474f (a server that verifies client certificates resumes, as Go's
checkForResumption: b100), 13e41e2bf3 (ClientHello records read as Go's
readRecordOrCCS: b102), 6e2c1fe36f (the first certificate the client
supports: b99), 061e50a32d (ECH below TLS 1.3 refused with Go's text),
1735df29bd (an HTTP/2 duplex wake word), 4f82040942 and ac4c7f70a5
(record and replay, --ring), aab05b2c67 and 35e69c3dcb (file owners).

- Session resumption with client certificates (section 5, GO-2026-4337):
  tickets now carry the client's certificates and verified chains (Go's
  SessionState encoding; a chain is written without its leaf and parse
  puts certs[0] back first, tlsticket.xo, as Go's ticket.go:261; chains
  without certificates do not decode). tlsticket.client_ok follows Go
  1.26.11's checks line for line: a certificate when the mode requires
  one, none under NoClientCert, the leaf not expired, and when the mode
  verifies a chain whose every certificate is valid now and whose last
  one verifies against the current client CAs with the client EKU (Go's
  anyValidVerifiedChain off Windows and macOS; on every Xo target, which
  verifies with its own x509). A ticket from a configuration whose CAs
  changed is not resumed. The ticket itself stays sealed and MACed under
  the server's key (unchanged), so its certificate bytes are the
  server's own; parse bounds every length against its enclosing one.
- Records (section 4): feed indexes rin[0] to rin[4] only under
  rin.len() >= 5; an SSLv2 hello and a record version other than 0x0303
  after the version is chosen fail with Go's alerts and texts.
- Certificate selection reads the server's own configured chains (never
  empty) and the client's lists already bounded by the hello parser.

No new finding (a suspected missing leaf on resumed chains was checked
and is not there: parse prepends it). Result: pass.

## Refresh 2026-12-08 at 8d8b058ef (task #1558, xo-lang-2)

Read the TLS changes since be43f0da1 (the other own-code changes are x509's,
crypto's and the runtime's, reviewed in their own files):

- 44ffb67b26 and e502bd7011: the ClientHello is Go's makeClientHello
  extension by extension; `sni_of` is Go's hostnameInSNI (brackets and an
  IPv6 zone stripped before the IP test, trailing dots trimmed). Builds
  only from the local config: no peer input.
- f6093a9dea: a warning alert while waiting for ServerHello and a
  user_canceled alert go through `ignored`, which counts toward
  MAX_USELESS as Go's retryReadRecord does; a fatal one still fails. A
  peer cannot loop the client with alerts.
- ad49ce46d3 (#1519): the server echoes a legacy session id of any length
  its one byte length allows (at most 255 bytes), as Go does; the read is
  bounds-checked against the message.
- f0a96ba958: a PEM header that took the END line returns end of input,
  as Go's pem.Decode returns nil; no rescan.

No new finding. Result: pass.

## Refresh 2026-12-11 at 576da87ed (task #2003, ds-3)

Read the TLS changes since 8d8b058ef, the commit the previous refresh covers:

    git log --oneline 8d8b058ef..HEAD -- std/tls.xo std/native/tls.xo
      std/native/llrt/tls12.xo std/native/llrt/tls12srv.xo std/native/llrt/tls13.xo
      std/native/llrt/tls13srv.xo std/native/llrt/tlsrec.xo std/native/llrt/tlsticket.xo
      std/native/llrt/tlsech.xo

One commit: 520bc4cd4a, "a server handshake or read whose task is canceled
returns NetErr.Canceled" (tasks #1854, #1858; tlsio.xo 98 lines, tlssrv.xo
14, native/tls.xo 5). The surface section 1 (Go's CVE history), section 3
(constant time, including the Lucky13 CBC fix and its dudect classes) and
section 5 (defaults) are untouched by it, so those rows still describe this
tree and were not re-run.

What the commit adds, and the security questions it raises:

- **A read inside the write loop.** send_all_real (tlsio.xo:746) now, when a
  send would block, reads up to 16352 bytes from the raw fd and feeds the
  engine (drain_in:838 -> take_in:128). This is x/net's Transport reading in
  its own goroutine while it writes. Checked: the record limits of section 2
  are still enforced on this path, because feed (tls13.xo:490) rejects a
  record over MAX_CIPHER_ANY (18432) before the version is known and over
  MAX_CIPHER (16640) after (:504), and the handshake-message limits live in
  the same state machine whichever caller supplied the bytes. The buffering
  is bounded: 16352 a call, and a non-positive read ends the loop. No
  unbounded growth, so a peer cannot use the drain to grow memory.
- **The secret compares are untouched.** ct.bytes_equal still guards the
  Finished verify data, the PSK binder, the ECH confirmations and the CBC
  and ticket MACs; nothing in 520bc4cd4a changes a compared length.
- **A held write sleeps until there is room or input (corrected 2026-12-12,
  task #2086).** This bullet first described a 2 ms `DRAIN_SLICE` wake of
  about 500 a second, which was the code at the base this refresh was first
  written against. On origin/main that is gone: `7cecd20f96` (2026-12-11,
  task #2005) replaced the sliced wait with `poll.pd_wait_wr(c.pd, dl)`
  (std/native/llrt/tlsio.xo, the comment at :797 records the old rate), so a
  blocked write sleeps until the socket has room or input arrives, with the
  connection's own deadline as its bound. The spin is therefore not a cost of
  this code: no perf task is owed for it, and none is filed. `7cecd20f96`
  also added the guard `cmd/xo/tlsspin_test.go` and the
  `drainspin` scaling test in std/tls_test.xo, so a regression is caught
  without this row.
- **One Conn, two tasks: locked, by task #2007 (corrected).** An earlier
  draft of this row said tlsio.read (:1084) and tlsio.write (:1129) share one
  Conn with no lock. That was true of the tree it was first written against
  and is false now: #2007's commit 71626f09ef ("a read on one task and a
  blocked write on another no longer lose data") is on origin/main and in
  this tree. Every load, change and save of a handle's Conn holds the
  per-handle lock H_MU (hlock/hunlock, tlsio.xo:188,194); the writer's drain
  goes through drain_h (:810) and the reader through fill_locked (:992), and
  fill_locked drops the lock across its wait so one task's blocked write
  never holds up another's read (the comment at :175-181 states the rule and
  the design follows Go's in.Lock/out.Lock). verified by the race row,
  4 runs under --race on llvm, 0 data races.

No new advisory finding, and no security defect in the reviewed surface. The
one behavioral hazard this refresh looked for (a read on one task and a blocked
write on another sharing one Conn) is closed by task #2007's per-handle lock,
which is in this tree and holds under --race (4 runs, 0 races). The one new
path this refresh reviewed, the writer's drain (#1854/#1858), is bounded: it
reads at most 16352 bytes a call, ends on any non-positive read, and reaches
the same record limits (18432/16640 in tls13.feed :490) as the reader, so a
hostile peer gains nothing. Result: pass.

## Guard verification, 2026-12-12 (task #2003, ds-3)

The `--race` guard that `7ee428c4f9`'s message describes was **run here**, not trusted:

    xo test --race --real --backend=llvm --timeout=10m --count=1 --run=readwritedrain --std-module=std/tls

`ok: 1 passed, 0 failed, 0 skipped` (63 s). So the serialization the Refresh 2026-12-11
section asserts (one Conn, the reader's `fill_locked` and a blocked writer's `drain_h`
under `H_MU`) is observed on this tree.

Two invocation notes, each of which cost a false "pass" here: a std module is named
`--std-module=std/tls` (a bare `tls` is ambiguous with `native/tls`, and a directory under
`std/` is refused), and a test using clock, net or rand **skips itself without `--real`
and still exits 0** ("1 skipped ... run with --real"). Read the report's first line, never
the exit code, and never a `tail` slice of `xo test`'s usage text.

## Refresh 2026-12-12 at af4020e93 (task #2089): bigmod.from_bytes

The one change since bcb217713 on this surface is std/native/llrt/bigmod.xo's
from_bytes (ea994eb2c3, 24 insertions, 7 deletions); the TLS files themselves
are unchanged. It is reached on the RSA path through rsa.xo's six callers:
limbs_of for the key's n, p and q, qinv and dp/dq in the private key check
and private_op, and the ciphertext reads in public_op (rsa.xo:173) and
ciphertext_in (:517).

What it does now: it first checks the bytes above n limbs for zero and
returns None when any is not (the value needs more limbs, as before), then
reads eight bytes a limb from the end with rt.bytes_word(b, end - 8) and
swap_bytes, and assembles the front remainder in a loop over at most seven
bytes.

Security questions:

- **The over-limb refusal is unchanged and still before the read.** A
  non-zero byte above 8n returns None; the zero-padded case (a shorter
  value in n limbs) is accepted, and the 9-byte two-limb case puts the
  leftover byte in the high limb, as the byte a step form did.
  std/native/llrt/bigmod_test.xo compares from_bytes against that form for
  every length 0 to 40 and covers both boundaries.
- **Timing follows the input's length, not its bytes.** The high-byte zero
  check runs only when b.len() > 8n, which never happens for the fixed size
  key components (nl.len() comes from the key), and every loop is bounded
  by b.len() or n. No value-dependent branch is added. ds-2's crypto
  refresh (2b6f270a84) re-ran dudect on host 1 over 12 pairs at 10^6
  measurements, max |t| 2.147, pass; the TLS CBC pairs are unaffected
  because tls12.xo and the constant time code are unchanged.
- **No fault site is added.** rt.bytes_word(b, end - 8) is called only
  while end - start >= 8, so end - 8 >= 0 and end <= b.len(); the front
  loop indexes start..end inside the bytes.
- **The RSA operation is unchanged.** The masked exponentiation and
  ct_bytes_mask are untouched; the callers' None refusal (public_op,
  ciphertext_in, the key check) is the one from the 0616 review's F5.

No new finding. Result: pass.

## Refresh 2026-12-12 at e9131131a (task #2109, ds-3): the server conn's per-block lock

Read the one change since af4020e93 on this surface: 39ea5d52cb (tasks #2104,
#2087), std/native/llrt/tlssrv.xo +186 and tlsio.xo +95, with 447 lines of
tests and std/changes/tls.md's entry.

What it does: tlssrv's read, write and handshake used to move the Conn out of
its block with take_conn for the whole call, so a second task's write found
nothing and returned CC_ERR at once, and a parked read blocked every write on
the same connection. The Conn now stays in the block under a per-block lock and
the lock is dropped around a fill's wait, as the client has since #2007. The
lock's key is at word 32, past the block's done (8), NEG (16) and HTTP400 (24)
words; a sending flag sits at 40 and the block is 48 bytes.

Security questions:

- **Is the lock's key inside the block?** Yes, at 32 in a 48-byte block, and
  the comment records why it matters: a key past the end locks a neighbour's
  word, which is how the negotiation matrix once read 0x0000 from the NEG
  word. A test ("a server that writes before it reads has its negotiated
  state", 20 connections) fails if the key moves onto NEG again.
- **Are the record and handshake limits still enforced under the lock?** The
  lock changes who holds the Conn, not what the state machine accepts: every
  record still passes tls13.feed's 18432/16640 checks and every handshake
  message its limit, because both run inside the same fill path. Nothing in
  the diff touches the limit code.
- **Does the dropped lock widen a constant-time surface?** No. The secret
  compares (Finished, the PSK binder, ECH confirmations, the CBC and ticket
  MACs) are untouched by this commit, and the lock is dropped only around a
  socket wait, where no secret is compared.
- **Known limitation, recorded by the author and confirmed here:** a writer
  that finds another task already sending returns success before its bytes go
  out (tlsio's send_locked has the same shape); if that send then fails, those
  bytes are lost, which the connection's error covers. This is a write-complete
  reporting nuance, not a confidentiality or integrity break: no secret is
  exposed and the connection fails closed. It is not a 0616 finding.

Verdict: no new advisory row, no limit change and no constant-time change. The
reviewed surface stays at the standard it had at af4020e93, and this row's
commit is the one the other five rows were retaken at.

Not checked here: the hang ds-2 found inside a server handshake (#2112,
tlssrv.fill_real) and the write-deadline question on my #2108 test. Both are
live bugs outside this review's question set; they are named so this row is not
read as clearing them.

## Refresh 2026-12-14

One commit touches the module since the 2026-12-13 pass: be14889582 (task
#2148), and it changes only std/native/tls_test.xo: the write deadline test
and its plain TCP control now write until a write fails, at most 32 of 8
MiB, as Go's write timeout tests do, because a nonblocking send on Windows
takes a whole 8 MiB buffer while the socket has any room. No product code,
no limit, no constant-time compare and no default changes, so the advisory
table above and the checklist answers stand unchanged. The row is retaken
at fa06e580c, the commit the other tls rows carry, and the source hash is
the module's at that commit.

Not checked here: the same live items the 2026-12-13 pass named (#2112's
server handshake wait and the write-deadline question), which belong to
their own tasks.

## Retake 2026-12-15 at b75257c614 (task #2263)

The module's tls code did not change since the 2026-12-14 pass (fa06e580c);
what went stale is the *executed-code* window: `std/native/llrt/fsops.xo`
gained 67 lines (10c1ada48d, task #2225: `write_ranges`,
`start_write_ranges`, `clone_file`), and tls's evidence calls fsops. So the
advisory table and the checklist answers stand unchanged; the rows move
because the code under them moved. I read the changed lines, as a security
review should, and report what they could expose:

**401 `write_ranges` (new request kind).** A ranges request is five words:
fd, address, length, offset, flags. `R_WRITE` (2) now marks a write
(`ranges_set_write` in fsops.xo); the worker takes the branch at
`ranges_work`: it `pwrite`s from the window in at most 1 GiB pieces and
continues a short write, with no bounce buffer. What it could expose:
1. *Window/bounds.* The length `n` and address `a` are what the caller put in
   the window; `write_ranges` (std/prelude.xo:1814-1832) takes only
   `src.len()`, so an Xo caller cannot write a length past its own
   `MutBytes`. A raw `ranges_set_write` caller (llrt-level) is unchecked by
   design, as for read_ranges.
2. *Offsets.* The public doc says the checks (open for writing, no negative
   offset) are made before any byte is written, so a negative offset is
   refused rather than passed as a huge unsigned to `pwrite`.
3. *Flags.* `ranges_direct_read` (fsops.xo:147) is `w & R_DIRECT != 0 &&
   w & R_WRITE == 0`, so a write request is never bounced through the
   alignment buffer, and an unaligned write to a direct file is the
   system's to take or refuse (the comment says so). No path where R_WRITE
   inherits a read's bounce-buffer rule.
4. *Failure.* On `pwrite <= 0` the worker sets the error word (EIO when
   errno is 0) and the request's `done`, then returns; the other ranges are
   untouched. That is the same contract as a failed read.

**`clone_file` (new).** `clone(a, b, xa, xb)` on macOS uses
`clonefile(2)`, on Linux `ioctl(fout, FICLONE, fin)`.
1. *`b` must not exist*, and the code enforces it: `open(l, b, 5, ...)` is
   `O_WRONLY | O_CREAT | O_EXCL` on darwin, freebsd and linux (fsops.xo:509,
   521, 532), so a pre-existing path fails rather than being truncated.
2. *A directory `a` is refused*: `fstat_mode` + `mode_dir` before the clone
   (the comment notes `clonefile(2)` would clone a tree), so the call cannot
   be used to duplicate a directory.
3. *Mode*: Linux opens `b` with `a`'s low 9 bits (`m & 511`), so the new
   file gets `a`'s permission bits and nothing wider.
4. *Cleanup*: a failed Linux ioctl unlinks the empty `b` that was created,
   so a refusal does not leave a zero-length file claiming the name.
5. *No byte copy*, so no partial-content window; a refusal returns the
   "could not clone" flag (1) for the documented errno set.

Neither is a finding: the two new paths are bounds-checked at the public
interface, the pre-existing-name check is enforced, and a directory is
refused. The only intentionally unvalidated inputs are the raw
`ranges_set_write` words, as with read_ranges.

## Retake 2026-12-17 at 24fe3f730e (task #2413)

831 executed lines changed since b75257c614 (netconn.xo 412, tlsio.xo 110,
tlssrv.xo 93 and others), in ten commits. Each was read against
knowledgebase/infrastructure/std-security-checklist.md; one defect was
found and fixed.

**Records cut across reads (eb2696179c client, 3622fb6764 server, tasks
#2275 and #2305).** A TLS 1.3 connection no longer recopies its buffered
input with each read: a read while a record is incomplete appends to
`rmore`, joined to `rin` once. Checked: the record header (type, version,
length) is read from `rin` only, and `rin` is joined whenever it holds
fewer than 5 bytes, so no header byte is read from a short buffer (and
indexing is bounds checked); the length is checked against
`MAX_CIPHER_ANY` (18432) before the version is chosen and `MAX_CIPHER`
after, before any wait for the body, as Go's readRecordOrCCS; whatever is
buffered after a feed is at most one incomplete record, so a peer cannot
grow it past 5 + 18432 bytes. Pending output (`outs`) is appended the same
way and holds only records this side sealed. Tests: tls13srv_test.xo's
piece-allocation guards (5b3cc15d3a) and the corpus.

**The TLS 1.3 server in a list of one (b794532965, task #2271).** A Conn
copy now shares the server state through a one-element list, as the TLS
1.2 state already did. Each of tlssrv.xo's 16 `load` calls of a Conn runs
under the handle's lock: 14 follow `hlock`, and `read_locked` and
`write_locked` are called only from `read` and `write`, which take it. So
sharing adds no unsynchronized access.

**A ready read (0317276616, task #2270).** `tlsio.read_ready` reads what a
TLS connection has without blocking, so an idle HTTP/2 connection over TLS
is drained (a close_notify seen) before a request takes it. It copies at
most the caller's `n` bytes, releases the handle lock on every path, and
reports buffered application data before a close or error, as `read`
does.

**TlsCert.leaf and chain, hello_retry_request (1449a9d0a3).** `leaf()`
returns None for an empty chain before indexing it; both parse with
std/x509, whose review covers the parser. The new ConnState and
ClientHelloInfo fields are copies of values the handshake already holds.

**Dial and listen options, keep-alive, vsock (f99bc40917, df134cdf38,
61a49c010c).** `vsock_parse` takes at most 10 digits per number, each
capped at 2^32 - 1, with exactly one colon; `sockaddr_vm` writes Linux's
16-byte layout, and the formatter reads the same offsets. A vsock listen
is refused. Defect: the keep-alive seconds were `(ns + 999999999) /
1000000000`, which overflowed Int for a `KeepAliveConfig` idle or interval
within a second of Duration's most and faulted `Net.dial_opts` or
`Net.listen_opts`. The value is the program's own, not a peer's, so it is
not remotely reachable. Fixed in 24fe3f730e (`ns / 1e9` plus one for a
remainder); std/native/llrt/netconn_test.xo "keep-alive seconds round up
without overflow" faulted before. The trace hook's coalesced lookup
(61a49c010c) shares one resolver answer between dials to the same name,
as Go's singleflight does; nothing a peer sends selects which.

1e6c969d81 (header comments) and 5b3cc15d3a (test bounds) change no
executed code. The advisory table and the earlier findings stand.


## Retake 2026-12-18 at e40845618b (task #2442)

253 executed lines changed since 24fe3f730e in one commit, 8594452dd9
(task #2427): std/native/llrt/tls12srv.xo (208 lines: go_unmarshal_ok and
the TLS 1.3 ticket, certificate and certificate request decoders) and
std/native/llrt/tls13srv.xo (45 lines: alert levels and the versioned
message type/decode dispatch). Read against Go go1.26.11 crypto/tls
(conn.go unmarshalHandshakeMessage and readRecordOrCCS, and
handshake_messages.go newSessionTicketMsgTLS13, certificateMsgTLS13,
unmarshalCertificate and certificateRequestMsgTLS13).

**Versioned message dispatch (go_unmarshal_ok, go_decodes, go_type).**
Types 4, 11 and 13 choose Go's TLS 1.3 layout when Go's c.vers is
VersionTLS13 (tls13srv s.vers) and the TLS 1.2 layout otherwise; type 15's
signature algorithm is present when c.vers >= VersionTLS12. This matches
conn.go unmarshalHandshakeMessage: type 4 takes newSessionTicketMsgTLS13
only at VersionTLS13, types 11 and 13 likewise, and the TLS 1.2
CertificateRequest and CertificateVerify set hasSignatureAlgorithm only
from VersionTLS12. Before the first ClientHello s.vers is false, as Go's
c.vers is 0 before negotiation (TLS 1.2 server code keeps its own vers
flag). An unknown or T not in Go's switch is refused before any decode
(unexpected_message), and a known type whose unmarshal fails is
decode_error, as Go's unmarshalHandshakeMessage.

**newSessionTicketMsgTLS13 (ticket13_decodes).** The lifetime and ageAdd
(8 bytes), uint8-length nonce, uint16-length label and uint16-length
extensions must fit, with the extensions running exactly to the message
end; each extension has a 4-byte header and its data inside the
extensions block, and early_data (42) has exactly 4 bytes, any other
extension is ignored whatever its length. Every read is preceded by a
length check against n: no index can fault on a short or hostile message.

**certificateMsgTLS13 and certificateRequestMsgTLS13 (cert13_decodes,
cert_request13_decodes).** A zero-length context is required; the
certificate list or extension block must cover the rest exactly. Each
certificate's uint24 length and each extension's uint16 header and data
are bounds-checked before slicing. For the leaf's status_request and SCT
extensions the exact cryptobyte rules of unmarshalCertificate are
checked (status type OCSP, nonempty OCSP response with an exact length;
nonempty SCT list of nonzero uint16-length entries); other certificates'
extensions and unknown extensions are bounds-checked and ignored, as Go.
CertificateRequest requires empty status_request/SCT data, a nonempty even
signature_algorithms vector matching its length, and a nonempty
certificate_authorities vector of nonzero uint16-length names inside its
length. No input can reach an unchecked read or slice in these decoders.

**Alert records (tls13srv record).** close_notify closes as before. Once
TLS 1.3 is chosen only user_canceled is dropped and counted (Go's
retryReadRecord, which enforces maxUselessRecords); any other alert is a
remote error whatever its level. Before the version is chosen a warning
(level 1) is dropped and counted, an error (level 2) is the remote error,
and any other level sends unexpected_message. This matches conn.go
readRecordOrCCS and retryReadRecord.

The tests are the hostile-record fuzz property and corpus added in
8594452dd9 ("std/tls's server reads hostile records and handshake bytes
as Go's crypto/tls does", std/tls fuzz evidence: 1,000,000 cases per
backend on arm64 and llvm, 0 mismatches) plus tls13srv_test.xo's
"a first message of a type Go parses but cannot decode is decode_error,
an unknown type unexpected_message" and "a warning alert before the
version is dropped and the ClientHello read (Go's retryReadRecord; task
#2427)".

The advisory table and the earlier findings stand.
