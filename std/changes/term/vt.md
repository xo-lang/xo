# std/term/vt changes

## 2026-12-16: fixed: opt-in events, xterm's UTF-8 0x9c in OSC/DCS, vt widths and no faults on vt's panic streams (decision 0828, task #2333)

- Kind: fixed
- Commit: this commit
- Found by: Crosswalk's vt report and xo-1's review of the port (task #2332); owner decision xw #927
- Go reference: github.com/charmbracelet/x/vt v0.1.0 (vendored at bench/perf/termvt/govendor)
- Test: std/term/vt_test.xo: 36 passed, 0 failed, 0 skipped: the six captures now also match cell widths, link params and events; the 2,007,040 cursor-toggle flood with events off keeps memory flat; OSC 0 with U+2733 to a BEL and ESC \ terminator gives title "✳ Claude Code" and row 0 "after"; a write split between 👍 and 🏽 keeps the modifier in its own width-2 cell; SO/SI are ignored as vt; the ten seed 1 streams that panic vt v0.1.0 do not fault; send -> decode_key round-trips every key beyond vt's set; scrollback_texts and blank scrollback cells; the differential harness matches vt on all 1,508 seed 1 and 3,978 seed 2 streams it does not panic on
- Shipped in: not yet released

Events are off until `set_events(true)` and kept until `events()` drains
them; `replies()` stays uncapped and its doc says the caller drains it
(it interleaves program replies with `send` and `send_text` input). An OSC
or DCS string decodes UTF-8 by xterm's rule: a 0x9c byte continuing a
sequence is text, not ST (the port's one deliberate divergence from vt
v0.1.0). A cluster led by an emoji modifier is width 2 as vt's displaywidth
measures it (std/grapheme gives 0); SO/SI are ignored as vt ignores them;
where vt v0.1.0 panics the port returns a screen. `scrollback_cell` past a
line's end returns the blank width-1 cell and `scrollback_texts(from, to)`
reads a range of line texts. `send` encodes F13 to F20. The capture oracle
gains `widths`, `links` (hex url and params) and `events` fields.

## 2026-12-16: new: the port of charmbracelet/x/vt v0.1.0 behind the decision 0827 API (task #2323)

- Kind: new
- Commit: this commit
- Found by: task #2323 (owner decision, xw #920; API accepted in decision
  0827, task #2324)
- Go reference: github.com/charmbracelet/x/vt v0.1.0 (Emulator, Screen,
  Scrollback, parser handlers, input encoding), github.com/charmbracelet/x/ansi
  v0.11.7 (DEC parser and tables, SGR and colors, mouse and OSC reports)
  and github.com/charmbracelet/ultraviolet
  v0.0.0-20260303162955-0b88c25f3fff (cell buffer, styles, links, line
  rendering); MIT, listed as items 15 to 17 in THIRD_PARTY_NOTICES
- Test: std/term/vt_test.xo: 30 passed, 0 failed, 0 skipped: all 93
  emulator_test.go cases, the six synthetic PTY captures
  (std/term/testdata/term_vt/) matched byte for byte on text, render,
  scrollback, cursor and replies, and the ported scrollback, utf8, osc,
  draw_test and input tests, plus events, OSC 4/10/11/12, send and draw
- Timing: std/evidence/term/perf.md (linux/amd64, perf -rounds 30):
  bench/perf/termvt/paint Go 48.7 ms, Xo 45.0 ms, Xo / Go 0.921;
  bench/perf/termvt/scroll Go 159.2 ms, Xo 97.2 ms, Xo / Go 0.611;
  none under 5 ms (0.481); result pass, worst Xo / Go 1.028 over the 10
  cases of the 3 term twin directories
- Shipped in: not yet released

`xo test --std-module=term/vt` (and `std/term/vt`) resolves: compiler/xo's
std_tested_modules now finds a nested module's tests beside its source
(std/term/vt_test.xo), which TestStdModules calls (task #2323).

The whole API of std/term/vt is implemented: `new`, `write`, `replies`,
`events`, `resize`, `text`, `render`, `cell`, `cursor`, `alt_screen`,
`title`, the scrollback accessors, `set_scrollback`, `clear_scrollback`,
`send`, `send_text`, `set_default_colors`, `set_palette` and `draw`. The
implementation is the port built for task #2323, renamed to the accepted
API (rows first, private internals, term.Color in CellStyle), with vt's
callbacks recorded as events, decode_key's inverse in `send`, OSC 4 over
the palette for `set_palette`, and `draw` onto a term.Screen. The capture
oracle lives in std/term/testdata/term_vt/ (embed paths stay below the
declaring file; the decision's std/testdata path is corrected to match).

## 2026-12-16: new: the API of std/term/vt, a terminal emulator, as a stub (decision 0827, task #2324)

- Kind: new
- Commit: this commit
- Found by: task #2324 (owner split, 2026-12-16)
- Go reference: github.com/charmbracelet/x/vt v0.1.0
- Test: none yet (every function faults "not implemented"); the oracle test comes with checkpoint 1
- Shipped in: not yet released

std/term/vt has its proposed API (decision 0827, accepted): `new`, `write`, `replies`, `events`, `resize`, `text`, `render`, the cursor, the scrollback, `send` and `draw`. Every function faults until the port lands.
