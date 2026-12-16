# 0828: std/term/vt: UTF-8 0x9c inside OSC/DCS is text (xterm)

Status: Accepted 2026-12-16 (owner, xw decision #927; ds-1, task #2333).
Amends 0827.

## Context

Crosswalk (the session console, and its port to Xo and hxo) ran on
std/term/vt and checked its output against charmbracelet/x/vt v0.1.0 and
xterm:
std/term/vt matched vt everywhere they tested except two behaviors the owner
had to decide (report: lead's notes crosswalk-vt-report-2026-12-16.md):

- An OSC (or DCS) string ended at a 0x9c byte that is part of a UTF-8
  sequence. OSC 0 with the title `✳ Claude Code` (U+2733 is e2 9c b3) and a
  BEL terminator ended the title at the 0x9c byte (`e2` alone), lost `b3`
  and the rest, and left the title as U+FFFD. xterm decodes UTF-8 in these
  strings, so the 0x9c is a continuation byte there; vt v0.1.0 does not.
- `events()` queued an event per bell, title, mode or cursor change even
  when the caller never drained them: 2,007,040 cursor toggles in a 24x80
  emulator held 4,014,080 events and about 390 MB RSS.

xo-1's review of the port (task #2332, differential harness) also found:
the pending grapheme flush differs for a cluster led by an emoji modifier
(`a👍` then `🏽b`: vt keeps the modifier in its own width-2 cell; the port
used std/grapheme's width 0 and the next character overwrote it); SO/SI
changed the GL charset where vt v0.1.0 ignores them (its control handler
loop starts at C1 PAD = 0x80, so C0 SO/SI are never registered); and vt
panics on 10 of 1,518 seeded streams (40 of 4,018) after DECSTBM with a
bottom past the screen and a resize, an index out of range in ultraviolet's
Buffer.DeleteLineArea through ScrollUp, where the port returns a screen.

## Decision

1. **xterm's UTF-8 rule in OSC and DCS strings** (owner, #927). A 0x9c byte
   that continues a UTF-8 sequence (a byte after a lead byte C2-F4 that the
   sequence still expects) is text (PutAction), not ST. A 0x9c outside a
   sequence still ends the string, as do BEL (OSC) and ESC \, and CAN/SUB
   cancel it. This is the first deliberate divergence from vt v0.1.0; the
   port keeps vt's behavior otherwise.
2. **Events are opt-in** (owner, #927). `set_events(on: Bool)` turns
   recording on; it is off by default and nothing is queued while off.
   While on, every event is kept in order until `events()` drains it.
   `events()` returns what is queued (empty by default). `replies()` keeps
   no cap: the caller drains it as vt's blocking Read applies back pressure;
   its doc comment says that it interleaves program replies with `send` and
   `send_text` input and must be drained. `reply_buf` is a BytesBuilder.
3. **Faithful-port fixes.** A grapheme cluster led by an emoji modifier
   (U+1F3FB to U+1F3FF) is width 2 as vt measures it with displaywidth
   (std/grapheme counts it 0; `a👍` then `🏽b` is `a👍🏽b`, cursor 6, the
   modifier in its own width-2 cell). SO and SI are ignored, as vt v0.1.0
   ignores them. A write still flushes the pending cluster when the write
   ends, as vt's Write does. `send` encodes F13 to F20's tilde codes and a
   test holds `send` and `term.decode_key` inverse for every key beyond
   vt's set (modified cursor, Home/End, Insert/Delete/Page keys, F1-F20,
   control runes, paste, focus and SGR mouse).
   Clusters are split and measured as vt's x/ansi does, with uax29 v2.7.0
   (Unicode 17.0.0) and displaywidth v0.11.0 ported privately into
   std/term/vt (task #2335), not with std/grapheme: std/grapheme ports
   uniseg (Unicode 15.0.0), which splits Indic conjuncts (GB9c) and
   measures 4193 code points differently, so a faithful port cannot use it;
   std/grapheme stays uniseg's, and a public width module would be its own
   decision.
4. **No fault on terminal input.** Where vt v0.1.0 panics the port returns
   a screen; a std module must not fault on bytes from a program. That is
   a recorded divergence from vt; a test replays the ten seed 1 streams
   that panic vt (and must not fault). `scrollback_cell` past a line's end
   returns the blank width-1 cell, as `cell` does; `scrollback_texts(from,
   to)` returns a range of scrollback line texts.
5. **The capture oracle checks cells, widths, links and events.** Each
   snapshot's `widths` holds a digit per cell, `links` lists linked cells
   with hex url and params, scrollback lines carry `widths` and `links`,
   and each file carries `events` in order (vt's callbacks). The original
   fields are unchanged.

## Consequences

- `std/term/vt`'s API gains `set_events` and `scrollback_texts`; spec
  15.6, the std change log and CHANGELOG record them.
- The six captures (std/term/testdata/term_vt/) are matched on text,
  render, scrollback text/render/widths/links, screen widths/links, cursor
  and events, plus the 93 Go emulator cases and the ported utf8, osc, draw
  and input tests (36 tests).
- The differential harness (seed 1: 1,518 streams, seed 2: 4,018) matches
  vt on every stream vt does not panic on; the 10 and 40 panics are the
  only differences, and the port does not fault on them.
- Fixes to vt's other differences from xterm remain separate decisions.

## Alternatives

- Keep vt's OSC/DCS rule: rejected by the owner; it breaks titles with
  characters whose UTF-8 has 0x9c (✳ and others) in the session console.
- Cap the event queue (drop oldest with a count) instead of opt-in: the
  owner chose opt-in, which costs nothing when events are not wanted.
- Fault where vt panics: rejected; terminal input is untrusted.
