# xw's direct notify post uses Claude Code's internal socket format

Status: Anticipated (2026-11-24, xw task #901)

## Symptom

After a Claude Code update, xw's job notices could start arriving
through `claude -p` again. They cost tokens and take seconds again, and
xw's serve.log fills with `notify post fell back to claude -p` lines. A
worse case: a post still "succeeds" (the line is written) but the
session shows nothing.

## Cause

Since #901 the xw notifier writes each notice straight to the peer
session's messaging socket instead of starting a `claude -p` call that
runs SendMessage. That socket and its message line belong to Claude
Code itself and are not a documented API:

- xw reads the socket path from the session file
  `~/.claude/sessions/<pid>.json` (`messagingSocketPath`, with
  `peerProtocol` 1).
- A sender writes one JSON line per connection and closes, with no
  answer. The line looks like this: `{"msgV":1,"msg_id":...,"type":"user","message":{"role":"user","content":"<cross-session-message from=... from-name=... from-mode=\"prompting\">TEXT</cross-session-message>"},"priority":"next","from":...}`.
  This was captured from Claude Code 2.1.331 on 2026-11-24.

An update can rename the fields, change the version or wrap the line
differently.

## Fix

- When `peerProtocol` is missing or is not 1, xw does not post at all and
  sends by `claude -p` (workstream notify.xo `peer_socket`).
- On any dial or write error xw logs the fallback and sends that note by
  `claude -p`, so no note is dropped (test/work_test.sh, the #901 block:
  a dead socket falls back).
- The protocol has no ack, so a changed line format that the receiver
  silently ignores is not detected. After a Claude Code update, check
  `xw notify --since 1h`: if "posted" sends do not show up in the
  sessions, capture the new line with a listener (notes
  xw-1/901-capture.py) and update `peer_line`.
