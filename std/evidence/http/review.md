kind: review
module: http
part: the HTTP/1.1 server and client (std/native/llrt/http1.xo, http1w.xo, hclient.xo), the HTTP/2 server and client (h2srv.xo, h2w.xo, hpack.xo, http1.xo h2_*), std/native/http.xo (router, file server, serve_content, ReverseProxy, CrossOriginProtection), std/url.xo and neturl.xo, std/multipart.xo, std/textproto.xo, std/cookiejar.xo, std/httpproxy.xo, std/idna.xo, the prelude Fs, and the Go backend's std/rt/http_net.go and caps.go
result: pass
commit: f749059eed
source: f92913371ec94236d701f0e6b0a550425f2e538c91f0b6304f94dccb7aa1e77d
date: 2026-12-17
host: darwin/arm64 and linux/arm64 hosts 1 and 2 (probes and tests against go1.26.1, then go1.26.11 after the toolchain bump)
command: read the changes 391c8c3f40..354242864 (the three commits of the 2026-12-13 pass, the behavioural one 2375e4b0b0 task #2104, an https request through an https proxy, new TLS inside TLS; since then 047ae1de41 task #2144, test only) against Go go1.26.11 net/http Transport (/usr/local/go/src/net/http/transport.go); the prior sweep of 56 Go advisories stands, since the files carrying them (http1.xo, http1w.xo, the HTTP/2 server) are untouched by the diff
measure: #2104 checked on its verification surface: the proxy is verified against the proxy URL host with the client roots (client_with(.., proxy_tls, roots, .., VERIFY_FULL)), the target inside the tunnel against the target name (client_nested(.., tls_host, roots, ..) -> client_conf with VERIFY_FULL, tlsio.xo:641), roots are the caller's in both layers, the tunnel offers only http/1.1 to the proxy while the target negotiates h2, and a failed proxy handshake reports as Go's "proxyconnect tcp"; no secret crosses the proxy in the clear; no finding

Security review of std/http for decision 0616, by aws-43. First reader:
aws-43, reading every entry against the code at f557f6e3d and naming
the hostile input and the answer Xo should give. Second reader: Xo Lang
2, who read the fixes as a stack and whose findings are section 6.
Every Shared or Unclear verdict became a fix with a test that fails
without it (a golden, a module test or a diff test against net/http);
each fix has an entry in std/changes (http.md, url.md, multipart.md,
textproto.md, prelude.md) and a Security line in CHANGELOG.md's
Unreleased section. Affected releases: every release up to 0.50.1, on
the backends each entry names.

The Go backend uses its toolchain's net/http. On go1.26.1 it lacked the
GO-2026-66xx fixes; the toolchain moved to go1.26.11 on 2026-11-13
(owner item 9, Lang 2's eb10d0186), and where Go 1.26.1 differed from
what Xo promises on every backend, std/rt closes the gap itself (the
CONNECT client in 33b732005, HTTP/2 response fields in b340e6ebd,
Windows paths in 1759348e9).

## 1. Go's CVE history

Shared and Unclear entries, each now fixed:

| Advisory | Defect | Xo before | Fix and test |
|---|---|---|---|
| GO-2023-1878 (CVE-2023-29406) | client sends a Host or User-Agent holding CR or LF | with_host and User-Agent written unchecked (hclient.xo) | b783c5b12: an invalid Host fails before connecting, newlines in other fields become spaces; golden http_request_guards |
| GO-2023-1571 (CVE-2022-41723) | HPACK re-decodes a field cut across CONTINUATION frames | the Huffman name decoded again per fragment | 27438f116: a field is decoded once, when both strings are whole; golden and h2 diff cases |
| GO-2026-6611 | SETTINGS INITIAL_WINDOW_SIZE walks every stream per frame | a walk per frame | ac687c16d: one store, the streams read the delta; SETTINGS and WINDOW_UPDATE work bounded |
| GO-2026-6603 | declared Trailer names unbounded | no cap | 66548f114: kept once each, at most 64 |
| GO-2026-6610 | HTTP/2 client accepts malformed framing fields | connection specific fields kept, Content-Length loosely parsed | c304f6c53 (native), 7005ae3d0 (Content-Length up to 2^63 - 1), b340e6ebd (Go backend on go1.26.1); TestH2Diff |
| GO-2026-6613 | no close after a 2xx answer to CONNECT | the connection read on | eb7a393c2, bb237a6d7 (closes after any CONNECT answer; a 2xx one has no framing fields); TestHTTP1ParseDiff, golden http_request_guards |
| GO-2026-6605 (Unclear) | CONNECT requests sent framed and pooled | client pooled the connection, ReverseProxy forwarded CONNECT | bb237a6d7, 33b732005 (never pooled, streamed open too; ReverseProxy answers 405); golden http_client_connect_pool |
| GO-2022-1038, GO-2026-4976 | ReverseProxy forwards a raw query the hook did not see | raw query forwarded | 3c079900e: only the query parse and the rewrite hook saw, native and Go backends; golden http_request_guards |
| GO-2026-4341 | parse_query splits before counting | split first | 00db248c0 (url.parse_query), 26bf45db0 (Request.query_all, all backends): counted first, 10000 at most; golden http_form |
| GO-2026-6608 | a negative multipart header limit means none | unbounded | 40277cb5d: never below zero |
| GO-2024-2599 (CVE-2023-45290) | streamed multipart line unbounded, copied per refill | no cap, quadratic | 6c719ddc5: stops at the header limit while read, gathered once |
| GO-2026-5039 | protocol errors carry raw input | raw bytes in error texts | ea70c82ee (Lang 2): quoted as Go 1.26.2 and later |
| GO-2022-1143 | Windows device names reached through Fs | no check | bada05b41 (native), 1759348e9 (Go backend: filepath.IsLocal); golden http_file_server_devices, run on the windows/arm64 VM (403) |
| GO-2021-0224 (Unclear) | 100 Continue after the response head | could follow a written head | 4c6c55a27, 968197a15 (the state changes atomically; a head waits out a 100 being sent); golden http_continue_after_head |
| GO-2022-0969 (Unclear) | linger not enforced while the peer sends | 1 s linger only while silent | 4b1eec4fe: closed at the deadline also while input arrives |
| GO-2026-6609 (Unclear) | Range count unbounded | no cap | 3b04ae086: more than 200 ranges ignored, as Go 1.26.11 |

Not shared (the feature exists and the code avoids the defect; read at
f557f6e3d, and covered by TestHTTP1ParseDiff's 2583 inputs,
TestHTTPParseDiff's 3081, TestHTTP1ClientDiff, TestH2Diff and the
TestHTTPFuzz harnesses against net/http where the entry is about
parsing): GO-2021-0159 (CL with TE, repeated CL, "Content Length"),
GO-2022-0212 (space before the colon), GO-2022-0525 (invalid
Transfer-Encoding as chunked), GO-2023-2382 (chunk extension bytes),
GO-2025-3563 (bare LF in a chunk line), GO-2022-0236 (7 MB header
panic), GO-2023-1704 (preallocation by newline count), GO-2025-4015
(continuation lines quadratic), GO-2025-4012 (cookie count),
GO-2021-0172, GO-2023-1569 and GO-2023-1705 (ReadForm files and memory),
GO-2022-0536 (PING and RST_STREAM floods), GO-2023-2102 (rapid reset),
GO-2024-2687 (CONTINUATION flood), GO-2022-0288 and its follow-up
(canonical key cache), GO-2026-6089 (h2c preface sniff timeout),
GO-2026-4918 (MAX_FRAME_SIZE 0 loop), GO-2026-6612 (double refund),
GO-2026-6617 (HPACK table race), GO-2024-2600, GO-2025-3420 and
GO-2025-3751 (credentials across redirects), GO-2024-2963 (100-continue
client state), GO-2025-3503 (zone against NO_PROXY), GO-2022-0761
(Proxy header under CGI), GO-2026-5026 (Punycode to ASCII), GO-2022-0211,
GO-2025-4010 and GO-2026-4601 (URL host forms), GO-2021-0241, GO-2021-0245
and GO-2022-0520 (ReverseProxy hop-by-hop, panic, X-Forwarded-For),
GO-2026-6859 (MaxBytesReader race), GO-2025-3955 (CrossOriginProtection
bypass).

Not applicable: GO-2021-0226 (CGI and FastCGI content type; Xo has no
CGI host, and its own server sniffs the type), GO-2022-0988 and
GO-2026-6218 (URL features Xo does not have).

## 2. Limits on hostile input

Every limit below is Go's unless the row says otherwise.

- Request head: 1 MiB + 4096 (with_max_header_bytes + 4096), 431;
  10000 fields at most (Go counts bytes only). Read once in linear
  time while it arrives (308296618: a 1 MiB head sent a byte at a time
  was quadratic).
- Chunked bodies: size line 4096 bytes, 16 hex digits, extension bytes
  bounded by the data, trailer section 4096 bytes, 64 trailers kept.
- Request body: 64 MiB (XO_HTTP_MAX_BODY, with_max_body); over it the
  connection closes (the writer's rule since 1f077021f; eb10d0186 made
  its Connection header follow Go 1.26.11: written after the handler's
  fields, none on HTTP/1.0).
- HTTP/2: 250 concurrent streams, 250 running and 1000 queued handlers,
  header list 1 MiB + 32 per field, a CONTINUATION fragment at most twice
  what the list may still hold, empty CONTINUATION frames not decoded
  (f2c99600d), HPACK table 4096; unfinished buffered request bodies at
  most four times the body limit per connection, the stream past it
  refused with REFUSED_STREAM (d4cc39fe0; Go bounds this with
  MaxReceiveBufferPerConnection; a withheld WINDOW_UPDATE is the
  follow-up that would make it flow control instead).
- Query parameters, forms: 10000, counted before splitting.
- Cookies 3000; redirects 10; Range 200 ranges.
- Multipart: 1000 parts, 10000 headers, 10 MiB of header bytes checked
  while read, 32 MiB + 10 MiB of memory; a part's header read in linear
  time (4d5b1431a).
- textproto read_header: linear in the number of fields (390951579;
  40000 fields took 5.8 s, now 3 ms); std/mail and std/smtp use it on
  network input.

## 3. Constant time

std/http compares no secrets. Cookie values and Authorization are
passed through, not checked; authentication is the handler's.

## 4. Fault behaviour

The diff tests and fuzz harnesses above give Go's answer or Go's error
for every input, with no fault, on arm64, llvm and go. Follow-up runs,
recorded as their own evidence files: race.md, stress.md (the program
std/evidence/http/stress: 64 client tasks, slow readers, half sent
heads, resets, oversized heads, CL with TE, garbage), fuzz.md, perf.md.

## 5. Defaults and intended differences

- A request with both Transfer-Encoding: chunked and Content-Length is
  framed by chunked and the connection closes after the answer (RFC
  9112 6.3, a MUST); Go keeps the connection open (be245b2cf).
- A Host with CR or LF fails before connecting; Go's HTTP/1 sends an
  empty Host. Newlines in User-Agent become spaces, as in every other
  field; Go's Transport rejects the value.
- An HTTP/2 HEADERS or CONTINUATION fragment more than twice what the
  header list may still hold ends the connection with GOAWAY
  PROTOCOL_ERROR. Go up to 1.26.1 did the same; Go 1.26.11 keeps the
  connection open and reads on. Xo keeps the close: such a block can at
  best end in 431, and reading it only spends the server's CPU (the
  CVE-2024-27316 class). TestH2Diff records it (h2Intended).
- Request fields: 10000 at most, beside Go's byte limit.

## 6. Second reader's findings

Lang 2 read the stack before it landed; each finding was fixed in it.

1. An empty CONTINUATION that does not end the block was decoded as a
   fragment (an effect of the GO-2023-1571 fix). Lang 2 measured 20000
   of them after 800000 waiting bytes at 825 ms (about 41 us a frame);
   aws-43's golden, 50000 after 800 KB of a value, took 2.2 s before
   the fix and 3 ms after. Fixed in f2c99600d. The fix's first version
   also skipped an empty HEADERS, which must still open its block; Lang
   2's follow-up read found that regression, fixed in the same commit
   before it landed; golden http_h2_empty_continuation has both.
2. The HTTP/2 client kept a Content-Length past 2^63 - 1. Fixed in
   7005ae3d0, as Go's ParseUint.
3. The 100 Continue state (X_S100) was changed by the reader and the
   writer with no lock, flagged as unverified (a race by reading, not an
   interleaving seen on the wire). Fixed in
   968197a15 (compare and swap, a head waits out a 100 being sent; on
   wasm, where a server's tasks run one at a time, no wait).
4. multipart's part header was quadratic in its fields (1364 ms for the
   case, 13 ms after). Fixed in 4d5b1431a.
5. Request.query_all split before counting on every backend. Fixed in
   26bf45db0.
6. The Go backend's Fs on Windows reached device names (NUL, CON). Fixed
   in 1759348e9 (filepath.IsLocal), checked on the windows/arm64 VM.
7. A streamed CONNECT (open) was pooled. Fixed in 33b732005.
8. ReverseProxy forwarded a repeated key's values as sent
   (`a=1&a=evil` raw), not the clean query; fixed in 3c079900e, its doc
   and security entry in add000f9a.
9. std/changes/url.md's GO-2026-4341 entry said the Go backend used
   net/url's ParseQuery and was not affected; the Go backend runs the
   generated port of parse_query, so every backend was. Corrected with
   the query_all fix (26bf45db0).
10. The fixes had no CHANGELOG Security lines (which the 0.51 notes
    build from). Added in e5a057040.

The gate found two more defects in the fixes themselves: the 100
Continue wait did not build for wasm (fixed before landing), and the Go
backend's HTTP/2 field check took an HTTP/1 status line reading
HTTP/2.0 for HTTP/2 (it now asks the TLS handshake, b340e6ebd).

Also checked and not vulnerable: an HTTP/2 peer that never reads is
bounded by the write timeout (write_byte_timeout), whose default is
Go's.

## Sign-off

First reader: aws-43, 2026-11-13, every advisory read against the code
at f557f6e3d; the fixes as listed, all on main by 849937377 (this
file's commit and source, the 1M-case fuzz run's).

Second reader: Xo Lang 2, 2026-11-13, sections 1-6 read; findings fixed
as listed.

## Refresh 2026-12-01

Changes since 849937377 read against the checklist (task #1072, Xo Lang
2): 60 commits touch std/http's own files (std/http.xo,
std/multipart.xo, std/native/http.xo, rthttp.xo and the llrt h2srv,
h2w, hclient, hpack, http1, http1w, srvh2c and tlsserve files; 2,917
lines added). The rest of what `stdproven hash http` covers changed
under its own module's review (tls, x509, crypto, url, mime, netip).

- Go advisories (section 1): the Go vulnerability database's stdlib and
  golang.org/x/net entries modified since 2026-11-10 are GO-2026-5026,
  GO-2026-4602 and GO-2026-6859, each already in section 1. GO-2026-4918
  (HTTP/2 SETTINGS values) was fixed in 0017d94aa9 with its test. No
  new advisory.
- file_server and the Router as Go's FileServer and ServeMux (88d7b4e827,
  c5ebb37a66, 77bf588fe4; section 2): the request path is cleaned before
  it reaches the Fs, and a NUL in a path is refused by the Fs (56383bcf4b,
  b29). A probe served 40,000 random paths built from `/`, `.`, `..`,
  `\`, `%2e`, `%2f`, `%5c`, `%00` and `%25` pieces, plus 12 written
  traversals, from a sub Fs with a secret file beside its root: none
  served the secret, and none faulted (a NUL path is 500, as Go's open
  error; ~/xo-lead/notes/xo-lang-2/prov/review/httpprobe). basic_auth
  was given each of those strings as its header with no fault. No
  finding.
- HTTP/1 client (67b6f3285b, section 2): a chunk's size line is read
  through input_upto (at most 4,098 bytes copied), and the last chunk's
  trailer stops at Go's 4,096 bytes ("suspiciously long trailer"), so
  neither is unbounded. XO_HTTP_MAX_BODY saturates as atoll (d5c2bab10d).
  No finding.
- HTTP/2 server (section 2): PING rate enforcement (4441e8fc45,
  min_ping_interval, ping_without_stream, GOAWAY ENHANCE_YOUR_CALM past
  the strikes), the connection age limit with grace (9d45ae9811), the
  buffered body window budget (28c60c7550, 4413b87def: what the peer may
  send plus what is buffered stays within 4 bodies' limit), a
  WINDOW_UPDATE on a reset stream ignored (fc440d86bb), and extended
  CONNECT (de9cf8af95), off by default as in Go. Each landed with its
  test. No finding.
- HTTP/2 client: SETTINGS checked as Go's Setting.Valid (0017d94aa9),
  idle pings that close a connection whose PING failed (d1a6ce521b,
  5c6fa5ee6e), max_idle_per_host's pool cap (c6565d173f). No finding.
- multipart (section 2): parse_form keeps Go's limits (max_parts 1,000,
  10,000 headers, Go's memory budget); 992389c287 only changes where a
  bad quoted-printable part resumes, under the differential fuzz
  TestMultipartFuzz. The streaming Writer writes, it reads nothing. No
  finding.
- Output only (sections 4 and 5): dump_request, dump_request_out and
  dump_response (Go's httputil bytes), encoded_responses and BodyCoder
  (compress what the handler sends), timeout_handler (Go's 503 page),
  Request.with_trace, tls_state, with_dial_addr. No new input parsing.
  No finding.
- Record and replay (decision 0350; 1eba925422 to 5ce3b2b598): the
  server's and client's reads go through fxrec, which records or replays
  what the OS returned and passes it to the same parsers; it adds no
  parsing of its own. No finding.

Result: pass. No new finding; the 2026-11-13 review's fixes keep their
tests.

## Refresh 2026-12-11 at 391c8c3f40 (task #1947)

Read the 42 commits touching the http part since 3c45170bf, the
security-relevant ones first, against
knowledgebase/infrastructure/std-security-checklist.md:
- f33afc9c9f (HPACK response header list cap): listsz adds name+value+32
  a field, over is sticky, and past it a literal decodes into a scratch
  string so only the table keeps it while data and lens stop growing;
  field strings stay under maxstr and the table under its own limit, and
  a field cut across CONTINUATIONs still returns the old data.
- ea6277a9ef (invalid response trailer): h2_trailer_invalid bounds every
  field by data.len(), checks the value, then a regular name (empty,
  non-token, upper case) and reports a pseudo-header after the loop;
  block_done fails the stream with Go's text.
- 4e547c4473 (redirect cookies): mirrors makeHeadersCopier, bounded loops,
  no new parsing; a Set-Cookie of a name the Cookie field holds drops it.
- 9e7a0b3590 (write past Content-Length): BodyWriter carries the declared
  length and sends nothing past it, so the next response cannot start
  with the extra bytes.
- 455a2c0864 (read after close): an explicit error, not an empty body.
- eab3e3f1d6 (Connection: close): a request that asks to close is not
  pooled, so the next request cannot reuse the connection.
- 832a01ba1b (late RST_STREAM after a bodyless response returns the
  connection window), 490df977ad (a streamed body is never read without
  the connection's lock; it is taken under the lock by the reader), and
  80f918f540 (Windows graceful-close lingering) all move toward more
  validation or stricter locking.
The other 33 commits are docs, tests, goldens and performance work whose
diffs add no parser, limit or error text to the list above.

No new finding. Result: pass.


Re-read 2026-12-11 at bb5af0518: since 391c8c3f40 the module's only change is one line of std/native/http_test.xo, so the findings above stand unchanged.
Re-read 2026-12-12 at 96b00d4f8e: since bb5af0518 the module's only change is eight lines of std/native/http.xo (5ef18f49b0): fsrv_serve answers 404 for a path holding a backslash on Windows, as Go's Dir refuses one there. Windows-only, and it adds no parser, limit or error text elsewhere; the findings above stand unchanged, no new finding. Result: pass.
Re-read 2026-12-12 at 413e4df18: the module's own files are unchanged since 96b00d4f8e; the 26 lines that staled this row are std/native/llrt/bigmod.xo's from_bytes (ea994eb2c3, 24 insertions, 7 deletions), which the TLS certificate path reaches. It now reads eight bytes a limb from the end with rt.bytes_word and swap_bytes, checks the bytes above n limbs are zero before the read, then assembles the front remainder; the loop lengths follow the input's length, not its bytes, and the word read's bounds hold because end - 8 >= 0 and end <= len, so no fault site was added. std/native/llrt/bigmod_test.xo checks every length 0 to 40 against the byte a step form, plus the over-limb and zero-lead boundaries. The RSA and TLS callers are unchanged. No new finding. Result: pass.
Re-read 2026-12-12 (advisories) at 413e4df18: the Go vulnerability database (https://vuln.go.dev, fetched 2026-12-12) published six entries on 2026-12-08; five touch this row's packages.
- GO-2026-7037 (https://vuln.go.dev/GO-2026-7037, excessive allocations in media type parsing): mime.parse_media_type grows its parameter map with the parameters it reads and copies a long token (OWN_MIN), taking no capacity from the header's declared or actual length, and std/multipart's part headers go through the same map; the allocation follows the parse, not the header's size. Not affected.
- GO-2026-7039 (https://vuln.go.dev/GO-2026-7039, a small field name pinning a large Content-Disposition header): a long-lived token is copied for exactly this reason (decision 0330), so a part's name does not keep its header alive. Not affected.
- GO-2026-7049 (https://vuln.go.dev/GO-2026-7049, an HTTPS proxy connection pooled under the target authority): the client answers "an https proxy for an https request is not supported" (std/native/llrt/http1.xo) and keeps no connection alive after CONNECT (keep && method != "CONNECT"), so the pooled-under-authority path does not exist. Not affected.
- GO-2026-7051 (https://vuln.go.dev/GO-2026-7051, IDNA label length before conversion): affected the shared std/idna, fixed there at 291e318425 (label code points checked before encoding under the DNS length limit), with its test. Fixed in std/idna.
- GO-2026-7052 (https://vuln.go.dev/GO-2026-7052, many trailers and the server's dedup): a received trailer section is capped at 8192 bytes and 64 fields (MAX_TRAILER_BYTES, MAX_TRAILER_COUNT, std/native/llrt/http1.xo) and merged into bounded lists, so the quadratic dedup does not exist. Not affected.
5 new advisories, 1 fixed (in std/idna), 0 new finding here. Result: pass.

Re-read 2026-12-14 at 354242864: since 2375e4b0b0 the module's only change is
047ae1de41 (task #2144), and it changes only std/native/http_test.xo: the
hostile server property now ends each case's connection inside the case
(close_write, read to the client's EOF, close) and disables the client's
idle pool, so the test world stays clean and xo test --fuzz no longer
restarts its served binary every case. No product code, limit, header
parser or default changes, so the findings and the advisory line above
stand unchanged.

## Retake 2026-12-15 at b75257c614 (task #2263)

The row went stale on the executed-code window: `std/native/llrt/fsops.xo`
67 lines (10c1ada48d, task #2225), `std/native/llrt/http1.xo` 9 lines
(bf2c1c2715, task #2249), `std/native/llrt/h2w.xo` 3 lines (251cc1bc43, task
#2257). The first is shared support code (see the fsops reading in
std/evidence/tls/review.md's 2026-12-15 retake: `write_ranges`,
`start_write_ranges`, `clone_file`; no http parser reads it). The two HTTP
changes are protocol-correctness fixes with a security surface, so I read
them against Go go1.26.11 (`net/http`, `golang.org/x/net/http2`) and
report what each could expose.

**http1.xo: Content-Length trimming (bf2c1c2715, task #2249).** Two
changes, both to match Go's `fixLength`:
1. `parse_response` now counts the `Content-Length` fields (`cl_fields`)
   and trims only when there are more than one
   (`headers.push(if cl_fields > 1 { trim_ascii(vals[j]) } else { vals[j] })`).
   A *single* Content-Length now keeps its value as received, trailing
   space and all, exactly as Go's `TrimString(contentLens[0])` only runs
   with several lenses.
2. `head_of` trims the deduplicated first value when a second
   Content-Length is dropped (`headers[e + 1] = trim_ws(headers[e + 1])`).
   What it could expose: Content-Length disagreement is the classic
   request-smuggling surface, so the question is whether the *value used
   for framing* can differ from the value a second parse would see. The
   change narrows that: the trimmed first value is what Go keeps, and the
   single-field case no longer silently trims a value Go would not. No
   new path, no length or bound is widened; the parser's cap (`MAX_HEAD`)
   and its duplicate rejection are unchanged.

**h2w.xo: SETTINGS NO_RFC7540_PRIORITIES (251cc1bc43, task #2257).** The
new `S_NO_RFC` (id 9) joins `S_ENABLE_PUSH` and `S_CONNECT` in
`settings_check`, so a value above 1 for id 9 is now PROTOCOL_ERROR
(RFC 9113 6.5.2 / RFC 8441). What it could expose: one more peer-
controlled setting is rejected rather than silently accepted; the check
reads one 16-bit id and one 32-bit value at a validated offset, so no
length or offset calculation changed. It strictly reduces what a peer
can send unchallenged.

Neither is a finding: the http1 fixes align framing with Go rather than
widening it, and the h2w change rejects more hostile input. The row is
retaken at b75257c614 with the module's source hash there.

## Retake 2026-12-17 at f749059eed (task #2413)

The 17 commits since b75257c614 that change executed http code were read
against knowledgebase/infrastructure/std-security-checklist.md, then every
place that writes an HTTP field line was swept for the gap the first finding
showed. Two header injections were found and fixed; two smaller gaps of the
same kind were fixed as task #2422.

**Finding 1, fixed (469d761f79): proxy CONNECT field names.**
`Client.with_proxy_connect_header` and `with_proxy_connect_header_func`
(2a424ddb33, shipped in v0.64.0 and v0.64.1) put each field into the proxy
CONNECT request through `connect_fields`, which turned a value's CR and LF
into spaces but wrote the name as given. A name holding CR LF wrote a header
line of its own into the CONNECT request. Go's Header.writeSubset skips a
name that fails httpguts.ValidHeaderFieldName; `connect_fields` now does
the same. The name is the program's own, not a peer's: a program that
forwards untrusted input into a CONNECT header name was exposed.

**Finding 2, fixed (469d761f79): request trailer names.** A
`Request.with_trailers` name went into the request's `Trailer` field as given
(e0444461ab, since v0.36.0): `trailer_key` made it canonical, and
canonical_key keeps a name that is not a token unchanged, CR LF included. An
end-to-end test against a raw listener saw the line `Injected, Ok` in the
request head. `trailer_key` now returns None for a name that is not a token,
which covers `with_trailers`, `Response.with_trailer_names` and the trailer
section.

**The sweep.** Checked and not affected: request header names and values
(client_do refuses a bad one before the dial, Go's TestRequestBadUserAgent
tests), response headers and trailers (std/native/http_test.xo "a CR LF in a
response header or trailer name or value writes no line of its own" passes
before and after), and ReverseProxy's 101 head (its fields were parsed, so
they hold no CR or LF). Fixed by task #2422: `dump_request`, `dump_request_out`
and `dump_response` wrote a non-token name where Go skips it, and
`send_raw`, a test's FakeNet path to a bare Listener, wrote names and values
without the client's check; both now match Go, and the client's field check
is one function (http1.fields_error).

**Compression (e50195a237).** `with_compression(false)` turns off the
Accept-Encoding the client adds and the decode of a gzip body. The buffered
client decodes a gzip body it asked for all at once, capped at
archive.gunzip's 1 GiB: a hostile server can make one response cost up to
1 GiB from about 1 MiB sent. Go's Transport decodes as the caller reads, so
the caller bounds it; a caller of Xo's buffered client that does not trust
the server should use a stream or `with_compression(false)`. Recorded, not a
defect: the raw body of the buffered client has no cap either, as with Go's
io.ReadAll over a response.

**Connection limits and timeouts (1f4269b1c9, d3e0f5f140, a0589b88a0,
d2b50618ec, 08dc93e2cd).** `with_max_conns_per_host` queues a request on the
host record's waiter list until a slot frees or its deadline passes; a timed
out waiter unlinks itself, and a connection gives its slot back wherever it is
freed (conn_free), so no path leaks one (test: "a request queued by
with_max_conns_per_host times out cleanly"). Server.with_write_timeout sets a
write deadline on the connection (a slow reader can no longer hold a handler
past it); the client's idle, response-header and TLS-handshake timeouts only
end waits earlier.

**HTTP/2 over TLS, idle (0317276616, bf76e57452).** An idle pooled HTTP/2
connection is drained with tlsio.read_ready before reuse, so a peer's
close_notify or GOAWAY is seen first; the tls review covers read_ready's
bounds and locking.

**ReverseProxy.with_error_handler (1fcdd9f442).** The handler receives the
outgoing request and the error, as Go's ErrorHandler; without one the proxy
answers as before. **Trace events, proto fields, keep-alives (6a2b2abb70,
16afc97153, 08dc93e2cd, 61a49c010c).** These copy values the exchange
already holds and change no parsing.

1e6c969d81 (header comments) changes no executed code. The advisory table and
the earlier findings stand.
