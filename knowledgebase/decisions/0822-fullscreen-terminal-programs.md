# 0822: Full-screen terminal programs in std

Status: Accepted 2026-12-14 (owner, xw decisions #893 and #894, on ask #892; drafted by xo-lang-2, task #2227).
The owner's picks: placement A (extend std/term; the line editor moves onto the new decoder); 5a the kitty
keyboard protocol later; 6a yes, the runtime restores the alternate screen and the cursor on every exit; 6b the
cell buffer with diffed redraw is built now, in stage 2 (not later, as the draft proposed); 7a add
`Signal.Continue` and `Signal.TerminalStop`, with a CHANGELOG Breaking note for exhaustive Signal matches. A
std/tui runner (option C) is not decided: ask again after visor's console has moved. Build stages 1 to 4.

## Context

xo-ai-1's visor audit (owner, 2026-12-14) found visor and hxo keeping terminal code in C shims (vhv_tty_*) and
stty workarounds. Terminal batch 1 (task #2226) gave Stdio what a full-screen program needs from the OS:
`size()`, a resize as `Proc.notify([Signal.WindowChange])`, `set_read_deadline` (key reads that time out), and
raw input restored on every way out. What is still missing is the layer above: turning raw bytes into key events,
and writing the screen. Every program that wants a full-screen UI (an editor, a pager, a dashboard, visor's
console) now writes its own escape-sequence parser and writer.

### What std has today

| Piece | Where | Covers |
|---|---|---|
| Raw input, key bytes | `Stdio.raw_input`, `read_bytes` (decision 0581), `pty.make_raw` | bytes as typed |
| Size, resize, read timeouts | `Stdio.size`, `Signal.WindowChange`, `Stdio.set_read_deadline` (task #2226) | done |
| Key decoding | std/term `bytes_to_key` (private, Go's x/term terminal.go port) | arrows, Home, End, Delete, Alt-Left/Right, bracketed paste markers; for the line editor only |
| Line editor | std/term `Terminal` (x/term), `set_bracketed_paste`, `set_size` | prompt line editing, history, completion |
| Colors | std/term `Painter` (bold, dim, underline, 7 foreground colors and gray), `EscapeCodes`/`vt100()` (x/term), `color_enabled` (NO_COLOR, FORCE_COLOR, CLICOLOR_FORCE, TERM=dumb, tty) | 16 colors, foreground only |
| Text width | std/term `cells`, `clip`, `pad` (decision 0811, std/grapheme) | wide and combining characters |
| UI model | std/ui (decision 0659) | a browser App: `init`, a pure `update(M, E) -> M`, `view(M) -> Html`, synced with a server |

Overlap with std/ui: only the shape. std/ui's App (a model, one pure update, a view) is the Elm architecture,
which is also what Bubble Tea uses for terminals. std/ui renders Html for a browser and syncs a log with a
server; none of its rendering, transport or sync applies to a terminal. A terminal runner could take the same
`update` and a `view(M) -> Screen` (option C below), so a program's model and update could serve both.

Overlap with std/term: the private `bytes_to_key` is a subset of item 5 below, and `Painter` and `EscapeCodes`
are a subset of item 6. Whatever lands here should replace them inside std/term, not sit beside them: the line
editor would decode keys with the new decoder.

### References

- golang.org/x/term (BSD-3): `terminal.go` bytesToKey, the vt100 codes, MakeRaw, GetSize; the line editor
  std/term already ports. It has no general key decoder, screen control or mouse.
- gdamore/tcell v2 (Apache-2.0): a full key and mouse decoder (xterm modifier parameters, SGR mouse, bracketed
  paste, focus), a cell screen with diffed redraw, color with 256 and true color and downgrade.
- charmbracelet/x/ansi and Bubble Tea (MIT): sequence builders (cursor, erase, modes) and a parser; Bubble Tea's
  model/update/view runner, its suspend (Ctrl-Z) handling, and termenv's NO_COLOR and COLORTERM handling.
- xterm's ctlseqs (the escape sequences themselves), no-color.org, and the kitty keyboard protocol (an optional
  newer encoding that removes the Esc ambiguity).

## Proposal

Three items, as the task lists them. Each is a std/term addition unless the owner picks another placement
(Options, below).

### (5) A key-event decoder

```
pub struct Mods { pub shift: Bool, pub alt: Bool, pub ctrl: Bool }
pub enum Key {
  Rune(r: Rune, mods: Mods)          // text; ctrl-a arrives as Rune('a', ctrl)
  Enter(mods: Mods), Tab(mods: Mods), Backspace(mods: Mods), Escape
  Up(mods: Mods), Down(mods: Mods), Left(mods: Mods), Right(mods: Mods)
  Home(mods: Mods), End(mods: Mods), PageUp(mods: Mods), PageDown(mods: Mods)
  Insert(mods: Mods), Delete(mods: Mods), F(n: Int, mods: Mods)   // F1 to F24
  Paste(text: Str)                   // everything between ESC [200~ and ESC [201~
  Mouse(m: MouseEvent)               // item 7
  Focus(gained: Bool)                // item 7
  Unknown(seq: Bytes)                // a sequence it does not know, whole
}
/// The event at b[at..] and where the next starts; None when b holds only
/// the start of one (read more, or time out: see KeyReader).
pub fn decode_key(b: Bytes, at: Int) -> (Key, Int)?
/// Reads events from a Stdio in raw mode, buffering partial sequences.
pub struct KeyReader {}
pub fn key_reader(io: Stdio, esc_wait: Duration = Duration.from_millis(50)) -> KeyReader
pub fn (r: KeyReader) next(clock: Clock) -> Key? ! IoErr uses (stdio, clock)
```

- Sequences decoded: CSI and SS3 cursor and editing keys with xterm's modifier parameter (`ESC [1;5A` is
  ctrl-Up), the `ESC [n~` forms (Insert, Delete, PageUp, PageDown, F5 to F12 and their modifiers), SS3 F1 to F4,
  Alt as an ESC prefix, the C0 controls as ctrl letters, UTF-8 text, bracketed paste as one Paste, SGR mouse and
  focus (item 7). tcell's and x/ansi's tables are the reference; their test vectors are ported (Apache-2.0 and
  MIT need attribution in the file header, as Go ports do).
- The Esc ambiguity (a lone Esc against the start of a sequence) is settled by time: KeyReader waits `esc_wait`
  for the rest with `Stdio.set_read_deadline`, the reason task #2226 added it. The decoder itself is pure over
  Bytes, so it is tested without a terminal and works on any byte source (a Pty, a Conn for a server-side UI).
- std/term's line editor moves onto decode_key; its private KEY_* codes go.
- Owner pick 5a: the kitty keyboard protocol (unambiguous keys, key release events). Proposed: not in this stage;
  decode_key leaves its `CSI ... u` forms as Unknown, so it can be added without a breaking change.

### (6) Screen control and color

```
/// Sequences as Bytes, for a program to write (batch them into one write per frame).
pub fn move_to(row: Int, col: Int) -> Bytes      // 1-based, CSI row;col H
pub fn move(rows: Int, cols: Int) -> Bytes       // relative: CSI A/B/C/D
pub fn clear_screen() -> Bytes                   // CSI 2J then home
pub fn clear_line() -> Bytes                     // CSI 2K
pub fn clear_to_end() -> Bytes                   // CSI 0J
pub fn alt_screen(on: Bool) -> Bytes             // CSI ?1049h / l
pub fn cursor_visible(on: Bool) -> Bytes         // CSI ?25h / l
pub fn scroll_region(top: Int, bottom: Int) -> Bytes
pub enum Color { Default, Ansi(n: Int), Indexed(n: Int), Rgb(r: Int, g: Int, b: Int) }
pub struct Style { pub fg: Color, pub bg: Color, pub bold: Bool, pub dim: Bool, pub italic: Bool,
                   pub underline: Bool, pub reverse: Bool, pub strike: Bool }
pub enum ColorLevel { None, Basic, Indexed, TrueColor }
pub fn color_level(out: Stdio, env: Env) -> ColorLevel uses (stdio, env)
pub fn (s: Style) sgr(level: ColorLevel) -> Bytes   // a color the level lacks is downgraded
```

- Color rules (no-color.org and termenv's practice): NO_COLOR set and not empty gives ColorLevel.None, which
  drops colors but keeps bold, dim, underline and reverse (no-color.org asks only for no color); FORCE_COLOR and
  CLICOLOR_FORCE as `color_enabled` reads them today; COLORTERM=truecolor or 24bit gives TrueColor; TERM ending
  in -256color gives Indexed; TERM=dumb or no terminal gives None. Downgrade: Rgb to the nearest of the 256
  palette, Indexed to the nearest of the 16. `Painter` keeps its API and gains `fg`, `bg` and `style` built on
  this.
- Restoring on the way out (proposed): a program that entered the alternate screen or hid the cursor gets them
  back when it exits, returns from main, faults or crashes, as raw input is (decision 0581: llrt's restore_tty).
  So `alt_screen(on)` and `cursor_visible(on)` would also be Stdio-level (a `Stdio.screen_mode(alt: Bool,
  cursor: Bool)`, or a std/term function that records the mode in llrt), not only bytes. Owner pick 6a: the
  runtime restores them (every program safe) against plain bytes only (smaller, the program's job, as in Go and
  Rust). Proposed: the runtime restores them; a crashed full-screen program that leaves the shell on the
  alternate screen with no cursor is the most common TUI bug report.
- Windows: Windows 10 and later consoles take these sequences once ENABLE_VIRTUAL_TERMINAL_PROCESSING is set on
  the output handle. llrt sets VT input in raw_input today but not VT output; the screen mode would set it.
- Owner pick 6b (scope): a cell buffer with diffed redraw (tcell's Screen: set cells, `show()` writes only what
  changed) in this ADR or later. Proposed: later (option C), after programs use the sequences directly.

### (7) Mouse, focus, suspend and resume

- Mouse: as 6a decides, a runtime-restored mode or bytes: `mouse(mode)` with modes Off, Clicks (`?1000`), Drag
  (`?1002`), Motion (`?1003`), always with SGR encoding (`?1006`), so columns past 223 work. decode_key returns
  `Key.Mouse(MouseEvent{button, action (Press, Release, Drag, Move, WheelUp, WheelDown), row, col, mods})` from
  `ESC [< b;x;y M/m`. The old X10 encoding is not decoded (Unknown).
- Focus: `focus_events(on)` (`?1004`) and `Key.Focus(true/false)` from `ESC [I` and `ESC [O`.
- Suspend: in raw mode Ctrl-Z arrives as byte 26 (decision 0581), so the program decides. Proposed
  `term.suspend(io: Stdio, proc: Proc)`: restore the terminal (cooked, main screen, cursor on, mouse and focus
  off), stop the process with SIGTSTP, and on resume put back what it had set, then return so the program
  redraws. A shell's `fg` resumes with SIGCONT. A program stopped from outside (`kill -STOP`, a job control stop
  it did not ask for) also needs to know it was resumed; that needs `Signal` to gain `Continue` (SIGCONT) for
  `Proc.notify`, the same kind of breaking change as `IoErr.Timeout` (an exhaustive `match` on Signal needs an
  arm). Owner pick 7a: add `Signal.Continue` (and `Signal.TerminalStop`, SIGTSTP, so a program not in raw mode
  can catch Ctrl-Z) or keep suspend to the program's own Ctrl-Z. Proposed: add both, listed under Breaking in
  the CHANGELOG.
- Windows has no suspend; `suspend` is an Io error there.

## Options for where it lives (owner pick)

- **A. Extend std/term (proposed).** Items 5 to 7 as std/term functions and types next to Painter and the line
  editor, which moves onto the new decoder. Smallest surface; std/term already owns terminals.
- **B. A new std/tty module** for the low layer (decoder, sequences, modes), with std/term keeping colors and
  the line editor. A cleaner split, but two modules with terminals as their purpose.
- **C. A, then a std/tui runner later**: `tui.run(app, io)` taking std/ui's App shape with a `view(M) ->
  Screen`, a cell buffer with diffed redraw, resize and key events as messages. Proposed as a second stage once
  visor's console has moved to A.

## Stages (if accepted as proposed)

1. decode_key and KeyReader with ported test vectors; std/term's line editor on it.
2. Sequences, Color, Style, ColorLevel; Painter gains fg, bg and style; the screen modes with restore on every
   way out; Windows VT output; the cell buffer with diffed redraw (6b, owner: now).
3. Mouse and focus modes and events; `Signal.Continue` and `Signal.TerminalStop`; `term.suspend`.
4. visor's console and hxo move off their C shims and stty calls (the audit's goal), measured by the shims
   deleted.
5. Option C, if the owner wants it.

Stage 1 landed (task #2230, 2026-12-14; spec/std.md 15.2). Where it differs from the sketch above:
`MouseAction` also has WheelLeft and WheelRight (buttons 66 and 67, so a later stage adds no variant); `next`
takes `var r: KeyReader` (it keeps the buffer); F codes stop at F20 (xterm sends F13 and up as modified F1 to
F12); the line editor reads through decode_key but keeps x/term's end of an unknown sequence (its first letter or
`~`), so x/term's MockTerminal rows and the term corpus pass unchanged, and its internal KEY_ codes stay, since
`set_autocomplete` passes keys as Ints (`KEY_UNKNOWN` is public).

Stage 3 landed (task #2232, 2026-12-14; spec/std.md 15.5). Mouse and focus are runtime modes
(`Stdio.mouse_mode`, kept beside screen_mode's bits and turned off on every way out) rather than bytes the
program writes, so a fault cannot leave the shell reporting mouse moves; `suspend` uses `Stdio.pause_modes`
(save, restore, SIGSTOP, re-apply). Signal's per-index pending counts became 4-bit (nine signals in one
recorded word), and the event record grew by 8 bytes.

## Consequences

- Full-screen programs need no C and no escape tables of their own; the decoder is shared with the line editor.
- Tests need no terminal: the decoder is pure, sequences are bytes, and FakeStdio already has size, resize and
  read deadlines (task #2226).
- With 6a as proposed, no exit leaves the user's terminal on the alternate screen or without a cursor.
- Breaking: 7a adds Signal variants. Programs that `match` on Signal exhaustively add arms.

## Alternatives

- Port tcell whole (screen, decoder, terminfo). Rejected for now: terminfo lookups and its many terminal
  backends are most of its size, and every terminal in common use today speaks the xterm sequences this ADR
  decodes.
- Bindings to a C library (ncurses). Rejected: C in every build, against the runtime's zero-C direction.
- Leave it to programs. Rejected by the audit: visor and hxo each carry their own C for it today.
