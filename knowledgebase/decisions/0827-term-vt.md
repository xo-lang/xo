# 0827: std/term/vt, a terminal emulator in std

Status: Accepted 2026-12-16 (owner, xw decision #922: this API, rows first, term.Color and term.Key reused, enums, events(), internals private; ds-1's working port is the engine, wrapped to it). Earlier: #920 (std/term/vt in std, after 0.63.1) and #921 (the split). Drafted by xo-1 (task #2324); ds-1's draft (task #2323) folded in. Amended by 0828 (events opt-in, UTF-8 0x9c in OSC/DCS strings, set_events and scrollback_texts, no fault where vt panics).

## Context

Crosswalk (the session console, and its port to Xo and hxo) needs the
input side of a terminal on the Xo side. More generally, a program that
drives another program through a PTY (an agent driving an interactive
CLI, a test of a full-screen program, a recorder) needs to
know what that program's terminal shows: feed it the PTY's bytes, read the
screen back as text or styled text, keep what scrolled off, and answer the
program's queries as a terminal would. std has the other side: std/term
writes to a terminal (sequences, Style, the cell buffer `Screen`, decision
0822) and reads keys from one (`decode_key`, decisions 0684 and 0822); it
cannot be one.

The owner picked `github.com/charmbracelet/x/vt` v0.1.0 (MIT) as the
library to port, held to its own output. Its oracle exists:
crosswalk's internal/screen/testdata/ holds six synthetic captures recorded
from scripted programs (`vim`, `less`, `dashboard`, `colour-and-width`,
`cursor-erase-scroll`, `flood`), each with `<name>.vt.json`, what vt
v0.1.0 makes of it: at each resize and at the end `String()`, `Render()`,
every scrollback line's `String()` and `Render()`, the cursor and its
visibility, and every byte the emulator wrote back. Two runs give
identical files. Those six sets hold nothing from the machine they were
recorded on (crosswalk's README: scanned for user and host names, home and
temp paths), so they may be copied into this repository. `session.json`
and `session.xterm.json` are a real session and are never copied or read.

crosswalk's README also measured where vt and xterm (@xterm/headless 6.0.0)
disagree: `vim`, `less` and `dashboard` are identical at every size;
`flood` differs in scrollback length and in xterm's reflow on resize;
`colour-and-width` in 3 rows of wide characters and emoji at 100 columns
and the reflow at 60; `cursor-erase-scroll` in three real behaviors (lines
leaving a scroll region that does not start at the top row go to vt's
scrollback, CSI s / CSI u restore the cursor elsewhere, CSI S / CSI T move
different rows).

## Decision

A new std module, `std/term/vt` (file std/term/vt.xo, a merged module,
decision 0588), pure Xo on every backend with its own cell buffer,
screen, scrollback and parser, ports vt v0.1.0 (with what it uses of
charmbracelet/x/ansi's parser and charmbracelet/ultraviolet's cell
buffer; uniseg and runewidth replaced by std's grapheme widths) and matches its oracle byte for byte,
its differences from xterm included. Fixing those differences is a later,
separate decision with xterm as the reference; this one is a faithful
port.

### API

```
pub fn new(rows: Int, cols: Int) -> Emulator           // vt.NewEmulator(w, h)
fn (var e: Emulator) write(b: Bytes)                    // Write: the program's output
fn (var e: Emulator) replies() -> Bytes                 // Read, not blocking: replies and sent input
fn (var e: Emulator) events() -> List[Event]            // the Callbacks, as values
fn (var e: Emulator) resize(rows: Int, cols: Int)       // Resize, no reflow
fn (e: Emulator) rows() -> Int / cols() -> Int          // Height, Width
fn (e: Emulator) text() -> Str                          // String
fn (e: Emulator) render() -> Str                        // Render (SGR and OSC 8)
fn (e: Emulator) cell(row: Int, col: Int) -> Cell?      // CellAt
fn (e: Emulator) cursor() -> Cursor                     // CursorPosition, CursorHidden, CursorStyle
fn (e: Emulator) alt_screen() -> Bool                   // IsAltScreen
fn (e: Emulator) title() -> Str
fn (var e: Emulator) set_scrollback(lines: Int)         // SetScrollbackSize
fn (e: Emulator) scrollback_len() -> Int                // ScrollbackLen
fn (e: Emulator) scrollback_text(i: Int) -> Str         // Scrollback().Line(i).String()
fn (e: Emulator) scrollback_render(i: Int) -> Str       // ... .Render()
fn (e: Emulator) scrollback_cell(i: Int, col: Int) -> Cell?   // ScrollbackCellAt
fn (var e: Emulator) clear_scrollback()                 // ClearScrollback
fn (var e: Emulator) send(k: term.Key)                  // SendKey, Paste, SendMouse, Focus, Blur
fn (var e: Emulator) send_text(text: Str)               // SendText
fn (var e: Emulator) set_default_colors(fg: term.Color, bg: term.Color, cursor: term.Color)
fn (var e: Emulator) set_palette(n: Int, c: term.Color) // SetIndexedColor
fn (e: Emulator) draw(s: term.Screen, top: Int, left: Int) -> term.Screen   // Draw
pub const DEFAULT_SCROLLBACK: Int = 10000

struct Cell { text: Str, width: Int, style: CellStyle, link: Link }
struct CellStyle { fg, bg, underline_color: term.Color, underline: Underline,
                   bold, dim, italic, blink, rapid_blink, reverse, conceal, strike: Bool }
fn (s: CellStyle) term_style() -> term.Style
enum Underline { None, Single, Double, Curly, Dotted, Dashed }
struct Link { url: Str, params: Str }
struct Cursor { row: Int, col: Int, hidden: Bool, shape: CursorShape, blink: Bool }
enum CursorShape { Block, Underline, Bar }
enum Event { Bell, Title(text), IconName(text), WorkingDirectory(url), AltScreen(on),
             CursorVisible(on), CursorShape(shape, blink), ForegroundColor(c: term.Color?),
             BackgroundColor(c: term.Color?), CursorColor(c: term.Color?), Mode(n, private, on) }
```

The stub (std/term/vt.xo, this change) has every signature and doc
comment; every body faults "not implemented (decision 0827)".

### How it maps from vt, and why

- **Rows first.** `new(rows, cols)` and `resize(rows, cols)` take rows
  first, and positions are (row, col) from 0, as std/term's
  `new_screen(rows, cols)` and `Screen.cell(row, col)`. vt is (w, h) and
  (x, y). The oracle's `cursor_x`/`cursor_y` are `cursor().col`/`.row`.
- **No io.Reader.** vt's `Read` blocks on a pipe that its input and its
  replies feed; `replies()` returns what has queued since the last call,
  empty when nothing has, in the same order. A program that wants vt's
  shape loops `write` then `replies`. Close has no port (the value is
  dropped).
- **Callbacks become events.** vt calls a Go func per event (Bell,
  Title, IconName, AltScreen, CursorPosition, CursorVisibility,
  CursorStyle, CursorColor, BackgroundColor, ForegroundColor,
  WorkingDirectory, EnableMode, DisableMode). Xo closures that a value
  keeps would carry effects into it; `events()` returns them as values
  in order instead. CursorPosition is left out (it fires on every move;
  `cursor()` answers it).
- **One `send` for input.** std/term's `Key` already has keys with
  modifiers, `Paste`, `Mouse` and `Focus`, so `send(k)` encodes any of
  them as the terminal's modes ask (decode_key's inverse) and
  replaces SendKey, SendKeys, Paste, SendMouse, Focus and Blur. SendText
  stays (`send_text`).
- **Cells keep everything Render needs.** Render prints underline
  styles and colors, blink, conceal and OSC 8 links, which std/term's
  `Style` does not have, so `Cell` has its own `CellStyle` (a superset)
  and `Link`; `term_style()` and `draw` give the std/term view.
- **Widths are std's.** vt measures with uniseg's grapheme widths
  (uv's GraphemeWidth); the port uses std/grapheme's clusters and
  std/width's columns (`term.cells`, ambiguous narrow). Where they
  disagree with uniseg on an oracle row, the oracle wins and the
  difference is recorded with the checkpoint (their Unicode versions
  may differ; unverified, a gotcha if it shows).
- **Left out.** `SafeEmulator` (a mutex around Emulator: one task owns
  the value), `Touched` and the Damage types (redraw tracking, not part
  of the oracle; a later addition if a caller needs it), `SetLogger`,
  custom handlers (`DcsHandler` and the rest: vt's extension hook), and
  `SetCell` (a caller edits the screen through `write`). Each can be
  added without changing the rest.

### Checkpoints for ds-1

The split is decision #921: xo-1 writes this API, ds-1 ports vt to it,
and the lead reviews checkpoint 1 (the parser and cursor moves) before
ds-1 goes on; if ds-1 stalls, the port goes to xo-1. vt's MIT notice is
kept: in std/term/vt.xo's header and THIRD_PARTY_NOTICES from
checkpoint 1 (with charmbracelet/x/ansi's and ultraviolet's for the parts
ported from them).

Two oracles, both from the first checkpoint on:

- **vt's Go tests**, ported to std/term/vt_test.xo: `TestTerminal`
  (emulator_test.go, a table of about 136 sequence cases, each ported in
  the checkpoint that implements its sequences), the four in utf8_test.go,
  the five in draw_test.go, osc_test.go's hyperlink test and
  scrollback_test.go's.
- **The captures**: the six `.vt.json` files copied to
  std/term/testdata/term_vt/ (with their `.json` inputs and the README's
  provenance paragraph; never `session*`), replayed as crosswalk's
  recorder ran vt: `new` at the first size, `set_scrollback(2000)`,
  `write` for each data event, `resize` for each size event; every
  snapshot's text, render, scrollback (text and render per line), cursor
  and hidden, and at the end the concatenated `replies()`. A checkpoint
  turns on the comparisons it makes true.

Each checkpoint lands with its tests, a std/changes/term/vt.md entry and
the spec line it makes true.

1. **Parser and cursor moves (the lead's review).** charmbracelet/x/ansi's
   state machine ported (print, execute, CSI, ESC, OSC, DCS, sequences
   split across writes), UTF-8 and grapheme flushing (utf8_test.go),
   printing with wrap and the pending-wrap state, cursor moves (CUP, CUU,
   CUD, CUF, CUB, CNL, CPL, CHA, VPA, HPA, CR, LF, BS, HT and tab stops),
   CSI s / u and DECSC / DECRC, erase (ED, EL, ECH), insert and delete
   (ICH, DCH, IL, DL), and the full-screen scroll a line feed at the
   bottom makes. Oracle: TestTerminal's cases for these; `less` and the
   first `flood` snapshot's `text()` and cursor.
2. Scroll regions (DECSTBM, DECSLRM), origin mode, IND, RI, CSI S / T:
   `cursor-erase-scroll` text and cursor, vt's xterm differences kept.
3. SGR (16, 256 and RGB colors, every attribute, underline styles and
   color), OSC 8 links and `render()`: `colour-and-width` and `dashboard`
   render, the hyperlink test.
4. Scrollback and resize: `flood` (2000 lines) text and render per line,
   resize without reflow, scrollback_test.go.
5. Alternate screen and modes (DECSET/DECRST, the 1049 save and
   restore): `vim` and `less` at every size.
6. Replies: DA1/DA2, DSR (5n, 6n), DECRQM, OSC 4/10/11/12 queries, and
   `send` (cursor keys and keypad modes, bracketed paste, SGR mouse,
   focus): every oracle's `replies` string and draw_test.go's SendKey
   tests.
7. `events()`, `title()`, `draw()`, `term_style()`, draw_test.go's
   frame and cursor tests; a timing row against vt (std's port rule):
   `write` of `flood` and `vim`.
8. Proven evidence (fuzz `write` with split points: output independent
   of how the bytes are split; scaling of `write` on growing input).

## Consequences

- std gains its first nested module path (`std/term/vt`). It resolves
  and builds as any std module once xo is built from a tree that holds it
  (checked 2026-12-16 with this stub: `vt.new` runs and faults); a
  `bin/xo` built before the file exists reports XO1201 for its functions.
- The oracle pins vt v0.1.0's behavior, its xterm differences included:
  a program reading `cursor-erase-scroll`-like output sees what vt shows,
  not what xterm shows, until a later decision changes it.
- `term.Key` becomes an input to `send` as well as decode_key's output, so
  a new Key variant needs an encoding here too.

## Alternatives

- **Bind a C emulator** (libvterm and the like): against the zero-C
  direction, and no byte-for-byte oracle for it here.
- **Reuse std/term's `Screen`**: it has no parser, scrollback or the
  attributes Render needs; it stays the output side's cell buffer, and
  `draw` connects the two.
- **Port xterm's engine (@xterm/headless) instead.** It is the reference
  crosswalk's frontend shows, but it is TypeScript with a reflowing buffer
  and no Go oracle in this repository; the owner picked vt.
- **vt's exact Go shape** (`Write`/`Read` as io.Writer/io.Reader,
  callbacks as funcs, (w, h) order). Familiar to Go readers, but it would
  bring a blocking pipe and effectful closures into a value type and
  fight std/term's row-first coordinates.
- **Extend std/term itself** (an `Emulator` type in std/term.xo).
  std/term is already the largest terminal module and the emulator brings
  a parser and its tables; a nested module keeps `use std/term` programs
  from compiling it.
- **Fix vt's xterm differences in the port.** Rejected for this decision:
  the oracle is vt's output, and a fix needs its own reference and tests.
