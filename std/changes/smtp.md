# std/smtp changes
## 2026-12-16: feature: check without sending a message (task #2347)

- Kind: feature
- Commit: this commit
- Found by: Crosswalk's pty host (owner decision xw #929)
- Go reference: net/smtp Client.Auth then Quit (the greeting, EHLO/HELO, STARTTLS and AUTH steps of SendMail, then QUIT, without Mail, Rcpt or Data)
- Test: std/smtp_test.xo, four check tests (good and refused AUTH, no AUTH, arguments refused before dial, STARTTLS and implicit TLS servers): `xo test --std-module=smtp`
- Shipped in: not yet released

`std/smtp.check(net, addr, auth, security, roots, hello)` runs the
handshake send runs and ends with QUIT, sending no message. run's
greeting, EHLO/HELO, STARTTLS and AUTH steps are factored into
`handshake`, shared with send; the pre-dial checks are `prepare`, and the
dial and implicit TLS are `dial_client`.
## 2026-12-05: test: the reply bytes and a hang up, and the smtp fuzz harness retired (task #1505)

- Kind: test (decision 0764 stage F)
- Commit: this push
- Found by: task #1505 (the smtp fuzz harness, retired)
- Go reference: Go's textproto (a line that is not UTF-8 is read as sent, an error quotes the bytes as sent, a last line without CRLF is a line) and its TCP read after a peer's hang up with the command unread (EOF); the property above compares SendMail sessions through internal/goref/smtp
- Test: std/smtp_test.xo "a reply is read as the bytes sent, and its error quotes them" and "a hang up with the command unread is EOF" (TestSmtpReplyBytes and TestSmfHangUpUnreadIsEOF, retired with the harness); the property passes 5000 cases on each of seeds 1 to 4
- Timing: none

internal/stdtest/smtpfuzz_test.go and scripts/smtpdiff go; the
property is the port (its server and transcript are scripts/stdcorpus
smtp.go's, which stays with the frozen corpus).

## 2026-12-04: test: a Go reference property for SendMail sessions, and Go's TestHELOFailed

- Kind: test
- Commit: this commit
- Found by: task #1404 (a Go reference property for std/smtp against Go's net/smtp)
- Go reference: Go 1.26.11 net/smtp (smtp.go SendMail with hello, MAIL, RCPT, Data, Quit; auth.go PlainAuth and CRAMMD5Auth), smtp_test.go's TestHELOFailed (a refused EHLO then a refused HELO is the 502, with no QUIT)
- Test: std/smtp_test.xo, 21 tests: one reference property plus Go's TestHELOFailed; `xo test --std-module=smtp` 21 passed; `xo test --std-module=smtp --fuzz --ref` 5000 cases on each of seeds 1 to 4 pass
- Shipped in: not yet released

internal/goref/smtp runs SendMail against a scripted server for
generated cases and answers the result and the transcript of what the
client sent (the corpus's server and transcript, scripts/stdcorpus
smtp.go); the property compares the session line for line and the error
over generated greetings, EHLO and the HELO fallback, extensions (no
STARTTLS), AUTH PLAIN and CRAM-MD5 challenges, MAIL, RCPT, DATA and its
end, QUIT, addresses and messages, including CR or LF in an address.
TestHELOFailed is the row above the property. Not ported: the Client
tests (std/smtp exports no Client), PlainAuth's identity (Auth.Plain
has none), and TestClientAuthTrimSpace (Auth.Plain and CramMd5 always
send a first response). No std/smtp behavior changed.

## 2026-12-04: test: Go's SendMail, AuthFailed and CRAM-MD5 sessions

- Kind: test
- Commit: this commit
- Found by: task #1340 (std conformance with Go's own tests)
- Go reference: net/smtp smtp_test.go TestSendMail (injection refused, sendMailClient line for line), TestAuthFailed (authFailedClient, the quoted 535 error), TestAuth (CRAM-MD5 digest; a challenge to PLAIN) (go1.26.11)
- Test: std/smtp_test.xo "as Go's ..." (four tests, fake server)
- Shipped in: not yet released

The scripted server answers a 334 challenge's reply and "*". Not ported:
the Client tests (std/smtp exports no Client) and PlainAuth's identity
(Auth.Plain has none). No behavior change.

## 2026-11-16: fix: replies are read as Go's textproto reads them (bytes that are not UTF-8, a last line without CRLF)

- Kind: fix
- Commit: this push
- Found by: internal/stdtest TestSmtpFuzz (task #90): seed 2 case 9 (an EHLO line with \xff read as "", then HELO), seed 5 case 1418 (AUTH's 535 with U+FFFD), seed 5 case 1258 (a reply cut before its CRLF was EOF)
- Go reference: net/textproto Reader.ReadLine (bufio.Reader.ReadLine returns a last line without its end), ReadResponse, Error.Error (%q of the bytes)
- Test: internal/stdtest TestSmtpReplyBytes (all 4 cases fail on the old std, pass now; Go's SendMail checks each expectation); TestSmtpFuzz seeds 2 to 4 (300 sessions) and 5 to 8 (3000), arm64 and llvm
- Timing: none (a reply's bytes are kept as read; the text is made once)
- Shipped in: not yet released

## 2026-11-13: behavior: a reply's error quotes its text, as Go 1.26.2 and later

- Kind: behavior
- Commit: this push
- Found by: the Go 1.26.1 to 1.26.11 toolchain trial (owner item 9, 2026-11-13: TestGoldenGoParity's http_client_responses differed)
- Go reference: net/textproto textproto.go Error.Error and reader.go readCodeLine (go1.26.11; go1.26.1 printed the text raw)
- Test: the smtp corpus regenerated with go1.26.11, on go, arm64, llvm
- Timing: none (error text only)
- Shipped in: not yet released

`SmtpErr.display()` of a reply reads `550 "5.1.1 no such user"` (net/textproto's Error is `%03d %q` since Go's quoting fix), and `short response` and `invalid response code` quote the line.

## 2026-11-11: fix: DATA dot-encodes as Go's DotWriter (std/textproto.dot_encode)

- Kind: fix
- Commit: this push
- Found by: decision 0598 stage 2
- Go reference: net/textproto (go1.26.1)
- Test: `xo test --std-module=textproto` (dot_encode against Go's DotWriter in the textproto corpus); the smtp corpus on go, arm64, llvm
- Timing: none (header and DATA handling, not a hot path)
- Shipped in: not yet released

The message DATA sends is std/textproto's dot_encode, where smtp had its own copy. A message ending in a lone `\r` now ends `\r\n.\r\n` as Go's does; the copy wrote `\r\r\n.\r\n`. Other messages are unchanged.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: internal/stdtest corpus smtp on go, arm64 and llvm

std/smtp.xo now holds the bodies of std/native/smtp.xo (removed), and the Go
backend compiles them from it as its own package. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-10-23: behavior: SmtpErr prints `CODE MSG` (decision 0358)

- Kind: behavior
- Commit: this commit
- Found by: the Intel field report on 0.26.0 (error texts nested Debug output)
- Go reference: net/http, net/smtp and text/template error texts
- Test: golden error_text_http (arm64, LLVM, Go parity)

`Display` of `SmtpErr` printed `SmtpErr(code: 550, msg: "...")`; it prints
`550 5.1.1 no such user` (net/textproto's Error), or the message alone for
code 0. `Debug` and value comparison are unchanged.

## 2026-10-21: behavior: the Go backend runs smtp.xo too

- Kind: behavior
- Commit: 8c5bf765
- Found by: decision 0312 (std written once)
- Go reference: net/smtp (go1.26.1), as ported in std/native/smtp.xo
- Test: internal/stdtest/testdata/corpus/smtp (go, arm64, LLVM); golden test_smtp

The Go backend compiles std/native/smtp.xo instead of its own Go port
(std/rt/smtp.go, deleted), so every backend runs one implementation; the
steps and texts are the same. The corpus (in-process servers) takes 0.16 s of
CPU on the Go backend instead of 0.12 s.

## 2026-10-21: fix: replies, HELO, AUTH, and an empty message as Go's net/smtp

- Kind: fix
- Commit: 52e13d37
- Found by: differential test against Go (scripts/stdcorpus smtp: net/smtp's SendMail and std/smtp against the same scripted server, 500 sessions)
- Go reference: net/smtp smtp.go (SendMail, hello, ehlo, Auth), auth.go; net/textproto reader.go ReadResponse, writer.go dotWriter (go1.26.1)
- Test: internal/stdtest/testdata/corpus/smtp

Both backends' ports of SendMail differed from Go in five ways:

- In a multi-line reply, a line with another code is now kept and reading
  goes on, as textproto does; it used to fail with `status code
  mismatch`.
- After the HELO fallback there are no extensions, so AUTH is skipped and
  MAIL FROM has no BODY=8BITMIME, where `smtp: server doesn't support
  AUTH` was reported.
- Extension names keep the server's case.
- AUTH follows Go's loop:
  - a 235 ends it, CRAM-MD5 included;
  - another reply, or a challenge that is not base64, sends `*` and QUIT
    before the error.
- An empty message is sent as an empty line before the dot.

## 2026-10-20: port: std/smtp, Go's net/smtp SendMail

- Kind: port
- Commit: 4855efd0
- Found by: survey (rank 7: the job worker and the auth service send mail)
- Go reference: net/smtp smtp.go and auth.go, net/textproto ReadResponse and DotWriter (go1.26.1)
- Test: internal/gen/testdata/golden/test_smtp (a fake server on FakeNet; Go, arm64, LLVM)

New module (decision 0290): `smtp.send` with STARTTLS required by
default, implicit TLS, plain text only to loopback, PLAIN and CRAM-MD5,
and Go's checks and texts.
