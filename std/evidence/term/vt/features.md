# std/term/vt feature audit (decision 0691)

Every feature spec/std.md section 15.6 and decisions 0827 and 0828 promise for std/term/vt, each with the test that
holds it (`std/term/vt_test.xo:NAME` is the `test "NAME"` there). The reference is github.com/charmbracelet/x/vt
v0.1.0: its Go tests are ported to std/term/vt_test.xo, six recorded programs are matched byte for byte
(std/term/testdata/term_vt/, oracle bench/perf/termvt/govendor/vtref), and generated sessions are matched through
internal/goref/termvt. No Go standard library package maps to the module. Keep this list current in each
std/term/vt change (0691 item 4). Written 2026-12-17 (xo-1, task #2404).

- [x] the six recorded programs match vt v0.1.0 byte for byte: text, render, cursor, cell widths, links, scrollback, replies, events | 0827 | std/term/vt_test.xo:the synthetic PTY captures match vt v0.1.0 byte for byte
- [x] generated sessions (control sequences, text, queries, split writes, resizes) match vt v0.1.0 | 0827 | std/term/vt_test.xo:std/term/vt answers a generated session as charmbracelet/x/vt v0.1.0 does
- [x] vt's emulator_test.go cases | 0827 | std/term/vt_test.xo:vt emulator: the Go emulator_test.go cases
- [x] scrollback: push, len, max lines, set_scrollback, clear_scrollback | spec 15.6 | std/term/vt_test.xo:scrollback in the emulator, content, max lines and clear
- [x] the alternate screen keeps the main screen, its cursor and its scrollback | 0827 | std/term/vt_test.xo:the alternate screen keeps the main screen and its cursor
- [x] ED 2 saves lines to scrollback and ED 3 clears it | 0827 | std/term/vt_test.xo:ED 2 saves non-empty lines to scrollback and ED 3 clears it
- [x] clusters and widths as vt: uax29 and displaywidth, ported | spec 15.6 | std/term/vt_test.xo:utf8: clusters split by uax29 and measured by displaywidth as in vt v0.1.0
- [x] a write flushes the pending grapheme cluster when it ends | spec 15.6 | std/term/vt_test.xo:utf8: a write ending flushes the cluster as vt v0.1.0 does
- [x] SO and SI are ignored | spec 15.6 | std/term/vt_test.xo:charsets: SO and SI are ignored as in vt v0.1.0
- [x] OSC and DCS decode UTF-8 as xterm does: 0x9c inside a sequence is text (first deliberate divergence) | 0828 | std/term/vt_test.xo:OSC and DCS: 0x9c inside a UTF-8 sequence is text (decision 0828)
- [x] OSC 4 queries and sets the palette in xterm's form (second deliberate divergence; vt v0.1.0 has no OSC 4) | spec 15.6 | std/term/vt_test.xo:OSC 4 answers in xterm's form, ending in BEL as vt's color answers do
- [x] set_palette: the entries OSC 4 answers | spec 15.6 | std/term/vt_test.xo:OSC 4 queries and sets the palette
- [x] OSC 10, 11, 12 queries and 110, 111, 112 resets; set_default_colors | spec 15.6 | std/term/vt_test.xo:OSC 10/11/12 queries and resets use the defaults and set colors
- [x] OSC 8 links: url and params in each cell | 0827 | std/term/vt_test.xo:OSC 8: the hyperlink stores url and params in their fields
- [x] SGR: truecolor, indexed colors, underline styles and color, attribute resets | 0827 | std/term/vt_test.xo:SGR: truecolor, indexed colors, underline styles and attribute resets
- [x] cursor visibility and shape (DECTCEM, DECSCUSR) | 0827 | std/term/vt_test.xo:cursor visibility and style follow DECTCEM and DECSCUSR
- [x] replies: DA1, DA2, DSR, DECRQM and color reports | 0827 | std/term/vt_test.xo:device attributes, status, mode and color reports
- [x] in-band resize reports (mode 2048) | 0827 | std/term/vt_test.xo:in-band resize reports the new size when mode 2048 is set
- [x] resize: no reflow, the cursor clamped, the cells that fit kept | spec 15.6 | std/term/vt_test.xo:resize clamps the cursor and keeps the cells that fit
- [x] text and render repeat the screen; trailing spaces and empty lines dropped | spec 15.6 | std/term/vt_test.xo:text and render repeat the screen without changes
- [x] scrollback_text, scrollback_render, scrollback_cell, scrollback_texts | spec 15.6 | std/term/vt_test.xo:scrollback text, render and cell accessors
- [x] events: off by default, set_events records bell, title, icon name, working directory and modes | 0828 | std/term/vt_test.xo:events: bell, title, icon name, working directory and modes
- [x] events: alternate screen, cursor shape and colors | 0827 | std/term/vt_test.xo:events: alternate screen, cursor shape and colors
- [x] events: RIS resets modes and reports them | 0827 | std/term/vt_test.xo:events: RIS resets modes and reports them
- [x] events off: a cursor-toggle flood keeps memory flat | 0828 | std/term/vt_test.xo:events: off by default, the cursor-toggle flood keeps memory flat
- [x] send: printable text, application cursor keys and keypad | spec 15.6 | std/term/vt_test.xo:send: printable text, application cursor keys and keypad
- [x] send: control keys, alt, escape and backspace | spec 15.6 | std/term/vt_test.xo:send: control keys, alt, escape and backspace
- [x] send: paste, focus and mouse modes (X10 and SGR) | spec 15.6 | std/term/vt_test.xo:send: paste, focus and mouse modes
- [x] send is decode_key's inverse | spec 15.6 | std/term/vt_test.xo:send: encode is decode_key's inverse for every key beyond vt's set
- [x] paste, send_text and focus write to the program's input | spec 15.6 | std/term/vt_test.xo:paste, send_text and focus write to the program's input
- [x] draw paints into a term.Screen at top and left, clipped | spec 15.6 | std/term/vt_test.xo:draw paints the screen into a term.Screen at top and left, clipped
- [x] CellStyle.term_style | spec 15.6 | std/term/vt_test.xo:CellStyle.term_style keeps its colors and attributes, dropping blink and conceal
- [x] no fault where vt v0.1.0 panics | 0828 | std/term/vt_test.xo:streams vt v0.1.0 panics on do not fault
- [x] an OSC command or CSI parameter past Int wraps as Go's int, no fault | spec 15.6 | std/term/vt_test.xo:an OSC command or CSI parameter past Int wraps and does not fault
- [x] a long combining run stays linear | 0760 | std/term/vt_test.xo:utf8: a long combining cluster run stays linear
- [x] text written to a scrolling screen stays linear | 0769 | std/term/vt_test.xo:text written to a scrolling screen stays linear (scaling guard: write_text)
