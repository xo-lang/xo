# std/term changes


## 2026-12-15: fix: the line editor skips six byte sequences x/term does not know

- Kind: fix
- Commit: this commit
- Found by: the term corpus fuzz on linux/arm64 host 2 (task #2264, seed 414,
  case 41); ds-2 bisected it to a173484f7e (task #2230)
- Tool: go run ./scripts/stdproven fuzz, then a bisect with xo test
  --std-module=std/term
- Go reference: golang.org/x/term bytesToKey, whose only six byte keys are
  ESC [1;3C, ESC [1;3D and the paste start
- Test: std/term_test.xo: two MockTerminal rows (ESC [1;0~ and ESC [1;1D
  between typed runes) and the fuzz corpus file 3fe4e12e285321ed; 36 passed,
  2 failed before, 38 passed, 0 failed after (1 skipped, the clock one)
- Shipped in: not yet released (a known issue in 0.62.0, xw decision #903)

Since the editor decodes with decode_key (task #2230), it kept any six byte
sequence decode_key knew, so ESC [1;0~ moved the cursor as Home and ESC [1;1D
as Left, where x/term skips both as unknown: a line typed across them came out
in another order, and the editor wrote a stray ESC [D ESC [C before the final
CRLF. Six byte sequences now count only when they are those three exact forms.

## 2026-12-14: perf: queue_of writes an ASCII rune's byte without Rune.try

- Kind: perf
- Commit: this commit
- Found by: the XO_PROF=cpu profile of the termline wrap case (task #2254):
  queue_of was 13.3 percent of self instructions, 40.7M of them in the inlined
  rune_try call
- Tool: XO_PROF=cpu
- Go reference: golang.org/x/term Terminal.queue, which appends the rune's
  bytes to outBuf directly; Rune.try is only needed where a rune may not be a
  scalar
- Test: std/term_test.xo: the term module's tests, 38 passed, 0 failed, 1
  skipped (the clock one); bench/perf/termline output and checksum match its Go
  twin
- Timing: bench/perf/termline wrap 6 on the linux/amd64 host whole (xo bench
  --ab, 5 rounds: 6 rounds, 0 loaded): wall 214.3 to 210.5 ms (0.982, 0.979 to
  0.993), cpu 214.0 to 210.3 ms (0.983, 0.979 to 0.994), max RSS 33068 to
  33068 (1.0)
- Shipped in: not yet released

queue_of wrote every rune through `Rune.try(r) ?? '\u{FFFD}'` and Int(c)
before checking the ASCII case, so an ASCII byte paid the Option construction
and the scalar-range check on every key. A rune below 0x80 is now pushed
directly; a negative or out-of-range one still writes U+FFFD as the three bytes
it did, and the non-ASCII path is unchanged.

## 2026-12-14: perf: take_out keeps the output buffer's array (List.clear, decision 0823)

- Kind: perf
- Commit: this commit
- Found by: ds-3's linux/amd64 row (task #2254): `s.out = []` dropped the
  buffer each flush, which then grew again (8.5% inclusive in its profile)
- Go reference: golang.org/x/term Terminal's outBuf, reset with
  `t.outBuf = t.outBuf[:0]`
- Change: take_out copies the bytes out, then `s.out.clear()`
- Test: the term module's tests (38 passed); llvm goldens list_truncate
- Timing: bench/perf/termline type 10 on the linux/amd64 host whole (ab-host,
  4 rounds): 321.8 to 324.7 ms, 1.009 (0.98 to 1.013), within noise; the
  regrowth is not a wall-time cost on this row
- Shipped in: not yet released

## 2026-12-14: perf: move_to reuses the prompt's width instead of walking it

- Kind: perf
- Commit: this commit
- Found by: std/evidence/term/perf.md (bench/perf/termline 1.017 of Go's wall) and
  an XO_PROF=cpu profile of the termline `type` case on the linux/arm64 host (task
  #2254): move_to was 28.6 percent of flat samples
- Tool: XO_PROF=cpu
- Go reference: golang.org/x/term Terminal.moveTo, whose visualLength(t.prompt)
  also walks the prompt each call; Xo now does less than Go there
- Test: std/term_test.xo "a prompt changed mid-line moves the cursor by the new
  prompt's width" (fails when the cache is not updated), and the term module's
  tests: 37 passed
- Timing: bench/perf/termline type 189.5 to 182.3 ms (0.962, 0.949 to 0.972; xo
  bench --ab, 4 rounds at reps 6, linux/arm64 host), wrap 198.1 to 192.7 ms
  (0.973, 0.964 to 0.988); the twincheck row at reps 6 reads type 0.999, wrap 1.039
- Shipped in: not yet released

TermState keeps the prompt's display width in prompt_vis, set with the prompt
through set_prompt_runes (new_terminal, set_prompt and read_password's set and
restore are its only writers), and move_to reads it instead of walking
visual_len over the whole prompt on every call. move_to runs once per key from
add_key and twice from set_line.

## 2026-12-14: feature: mouse, MouseMode and suspend (decision 0822 stage 3, task #2232)

- Kind: feature
- Commit: this commit
- Found by: decision 0822 stage 3
- Go reference: tcell v2.13.10 EnableMouse and Suspend (the modes and the order: restore, stop, re-apply)
- Measured: no speed claim
- Test: std/term_test.xo "mouse writes its modes on a fake terminal"; cmd/xo TestStdioScreenMode mouse and susp; corpus term/mouse_test.xo
- Shipped in: not yet released

## 2026-12-14: feature: Screen, a cell buffer whose render writes only the cells that changed (decision 0822 stage 2, owner pick 6b, task #2231)

- Kind: feature
- Commit: this commit
- Found by: decision 0822 (owner pick 6b: the cell buffer now, xw #894)
- Go reference: gdamore/tcell v2's Screen (SetContent and Show's diffed redraw)
- Measured: no speed claim
- Test: five tests in std/term_test.xo (full then diffed render, wide clusters, styles at a level, the cursor, resize, fill and clear)
- Shipped in: not yet released

## 2026-12-14: feature: screen sequences, Color, Style, ColorLevel and Painter's fg, bg and style (decision 0822 stage 2, task #2231)

- Kind: feature
- Commit: this commit
- Found by: decision 0822 (owner xw #893, #894): full-screen programs wrote their own escape tables
- Go reference: charmbracelet/x/ansi v0.12.0 and termenv (the 256 color conversion; Go's x/term has no color); xterm's ctlseqs for the sequences
- Measured: no speed claim
- Test: five tests in std/term_test.xo (the sequences, sgr at each level with downgrade, the 256 conversion's vectors, color_level's variables, Painter's fg, bg and style)
- Shipped in: not yet released

## 2026-12-14: feature: Key, decode_key and KeyReader decode a terminal's keys, paste, mouse and focus (decision 0822 stage 1, task #2230)

- Kind: feature
- Commit: this commit
- Found by: decision 0822 (owner xw #893, #894): full-screen programs (visor's console, hxo) decoded keys in C shims of their own
- Go reference: gdamore/tcell v2.13.10 input.go and charmbracelet/x/input v0.3.7 (Go has no key decoder in its standard library or x/term); their vectors are ported
- Measured: no speed claim
- Test: 15 tests in std/term_test.xo (text and Alt, controls, a lone Esc, UTF-8, CSI and SS3 with modifiers, ESC ESC, the ~ keys, F1 to F20, modifyOtherKeys, kitty left Unknown, paste, focus, SGR mouse, an Esc inside a CSI, the CSI cap, KeyReader with a held input and its deadline); the line editor's MockTerminal rows and internal/stdtest's term corpus pass unchanged on it
- Shipped in: not yet released

## 2026-12-11: feature: cells, clip and pad measure text in terminal columns (decision 0811 stage 2, task #1969)

- Kind: feature
- Commit: this commit
- Found by: xo-ai's feedback from Hxo's TUI (2026-12-11; decision 0811, owner xw #842): Hxo carried its own per-rune width and clip helpers, which split ZWJ sequences and flags
- Go reference: github.com/rivo/uniseg v0.4.7 StringWidth (the column count Go TUIs use; Go's x/term has none)
- Measured: no speed claim (std/grapheme's twin covers the measuring)
- Test: three tests in std/term_test.xo (cells, clip at every width for wide, emoji and styled text, pad), the golden term_cells
- Shipped in: not yet released

`term.cells(s)` counts the columns s takes (escapes nothing, CJK and emoji 2, marks 0); `term.clip(s, cols, tail:
"…")` cuts to cols columns between grapheme clusters, keeping every escape so a style still closes; `term.pad(s, cols,
align:)` fills with spaces by `Align.Left`, `Right` or `Center`. `ambiguous_wide` counts East Asian Ambiguous runes as 2.

## 2026-12-08: test: TestReadLineProcessesDataWithEOF attached to the row that is it (task #1826)

- Kind: test
- Commit: this commit
- Why: the task #1781 cite said std's read_line has no data-buffer form; std/term's func_port (xo symbols std/term.xo:136) is that form, and the existing "line editor reads, echoes and edits" row already runs x/term's "foo\r" then EOF case. The citation is attached to the row instead of claiming an absent API.

## 2026-12-08: test: the remaining tests cited (task #1781)

- Kind: test
- Commit: this commit
- Why: the 7 x/term file-descriptor and raw-mode tests (IsTerminal, readLine data buffers, SetSize on an fd, ReadPassword callbacks, MakeRaw state) are cited: std/term wraps read_line/read_password/set_size over stdio and std/pty has its own RawState.
- Result: gotestparity -module term now reports all named (xo symbols results in notes/ds-1/1781-term-base32-rate-split.md).

## 2026-12-05: test: the line editor in a Go reference property (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, the term corpus fuzz retired)
- Go reference: golang.org/x/term v0.48.0's Terminal over terminal_test.go's MockTerminal (internal/goref/term, new)
- Test: std/term_test.xo "std/term's line editor answers and writes what x/term's Terminal does (task #1539)": 3000 cases on each of seeds 1 to 4 pass; Ctrl-T needing three runes to transpose fails on seed 1
- Timing: none
- Shipped in: not yet released

The property draws termoracle's random and harsh sessions (keys, runes,
bytes that are not UTF-8, escape sequences cut short, long runs at small
widths, SetSize, Write, ReadPassword, bracketed paste and the Tab
autocomplete). The test file's session runner now sets that autocomplete
when the session asks for it (it ignored the flag). TestTermFuzz and its
stdproven line are removed.

## 2026-12-03: test: the module's first test file (task #1323)

- Kind: test
- Commit: this push
- Found by: task #1323: std/term had no _test.xo, so `xo test --std-module=term` ran nothing
- Go reference: the ANSI SGR layout fatih/color writes (ESC[<code>m text ESC[0m), golang.org/x/term v0.48.0's vt100EscapeCodes and MockTerminal answers (terminal_test.go, BSD-3-Clause)
- Test: std/term_test.xo: 5 tests, 0 skipped; the editor rows are a sample whose answers internal/stdtest/testdata/corpus/term regenerates from x/term
- Shipped in: not yet released

No behavior change. The coverage: every Painter style's bytes and the off painter, the vt100 codes, color_enabled over NO_COLOR, FORCE_COLOR, CLICOLOR_FORCE, TERM=dumb and the tty (an injected Env and Stdio), strip over SGR, CSI, lone ESC and non-ASCII text, and five line-editor sessions (end of input, a typed line, a right arrow, a bracketed paste with backspace, a 15 column width).

## 2026-11-18: fix: a byte that is not UTF-8 no longer stalls read_line

- Kind: fix
- Commit: this push
- Found by: #152, TestTermFuzz seed 2 (1347 of 2000 sessions differed from golang.org/x/term)
- Go reference: golang.org/x/term v0.48.0 Terminal.readLine (it keeps the rest bytesToKey returns for utf8.RuneError)
- Test: corpus term (21 new sessions: 0x80, 0xff, 0xfe, cut 2, 3 and 4 byte runes before ASCII, at 0, 1 and 3 bytes a read); TestTermFuzz
- Shipped in: not yet released

A byte that cannot start or continue a UTF-8 sequence (0x80, 0xff, a lead
byte followed by ASCII) stayed at the front of the input, so read_line
read until the input ended and answered Eof without the line typed after
it. It is now dropped, as Go's Terminal drops it, and the rest is read on.

## 2026-11-17: perf: strip copies the text between escapes in runs

- Kind: perf
- Commit: this push
- Found by: #88, the bench/perf/term strip row (1.123 of Go on host 1)
- Go reference: the twin's strip (a builder of len(s), as Go programs write it)
- Test: goldens test_term (new cases: escapes at either end, an unterminated CSI, multibyte runs, an escape that cuts a UTF-8 sequence); bench/perf/term strip output matches its Go twin
- Shipped in: not yet released

strip wrote each byte with write_byte into a growing builder; it now
reserves the input's size and writes each run between escapes with one
copy. Mac, 20M painted lines: 1.41 to 1.08 s (Go 1.45 s). Host 1 `xo bench --ab` bench/perf/term strip: 0.837 of before (wall 15.02 to 12.57 ms).

## 2026-11-17: perf: strip's plain path saves no registers (#103)

- Kind: perf
- Commit: this push
- Found by: #103 lever 5 (callgrind: strip's prologue saved the registers its escape loop uses before the ESC check)
- Go reference: strings.Contains(s, "\x1b") (IndexByte)
- Test: internal/arm64 TestEscCheckFast (instruction count of 10,000,000 checks); bench/perf/strcontains strip
- Shipped in: not yet released

strip checks for ESC and returns, and only a string holding one goes to
strip_esc, so the common plain call does not set up the escape loop's
frame. 10,000,000 checks: 1,190M to under 900M instructions.

## 2026-11-16: perf: strip checks for ESC with one byte search (#103)

- Kind: perf
- Commit: this push
- Found by: #103 (term.strip's plain path, Str.contains of one byte through the general substring search)
- Go reference: strings.Contains(s, "\x1b") (IndexByte)
- Test: bench/perf/strcontains strip (output matches its Go twin); goldens term_stdio
- Shipped in: not yet released

strip's check for an escape uses contains_rune, one find_byte, instead of
Str.contains' general search. Host 1, `xo bench --ab` on
bench/perf/strcontains strip (20M calls on short lines): 0.853 of before
(100.6 to 85.8 ms). Mac: xo 0.08 s, Go 0.06 to 0.07 s.
## 2026-11-16: perf: painting with one allocation, color_enabled at Go's speed

- Kind: perf
- Commit: this push
- Found by: the bench/perf/term Go twin (#88, ADR 0655 rule 7): tty 2.74 and paint 1.82 times golang.org/x/term v0.48.0 and the Go wrap on the Mac
- Go reference: golang.org/x/term IsTerminal (TIOCGETA), os.LookupEnv
- Test: goldens term_stdio and env_index (arm64, llvm); bench/perf/term twincheck (4 workloads agree)
- Shipped in: not yet released
- Timing: Mac, twincheck -time 7: tty 2.74 to 1.06 to 1.08 (three runs), paint 1.82 to 0.92 to 1.05, strip 0.82 to 0.90, none 0.86 to 0.91

A Painter's color wraps its text by interpolation, one allocation, not
four concatenations. color_enabled checks FORCE_COLOR and CLICOLOR_FORCE
without a list literal (one allocation a call). Its four environment
reads go through the environment's new index (prelude.md, same day) and its terminal
check on macOS is TIOCGETA through ioctl as x/term's, not the C
library's isatty (1.7 times as long per call).
## 2026-11-16: feature: the line editor, golang.org/x/term's Terminal (decision 0684)

- Kind: feature
- Commit: this push
- Found by: task #89 (map.txt's 11 term gaps)
- Go reference: golang.org/x/term v0.48.0 terminal.go (Terminal, NewTerminal, ReadLine, ReadPassword, Write, SetPrompt, SetSize, SetBracketedPasteMode, History, EscapeCodes, ErrPasteIndicator)
- Test: corpus term (arm64, llvm, go): 710 sessions through Go's Terminal over terminal_test.go's MockTerminal (keyPressTests, renderTests, TestCRLF, the password and SetSize tests at read sizes 1, 2, 3, 5 and whole, 400 seeded random sessions with widths, SetSize, Write, ReadPassword, pastes and an autocomplete callback), each line and every byte written equal to Go's; conn_port over a loopback connection, ring_history, set_prompt, the escape codes
- Timing: bench/perf/termline against golang.org/x/term v0.48.0 on linux/arm64 host 1 (xo bench --ab, 15 rounds, Xo/Go): type 0.996 (0.987 to 1.007; 1.51 before writing lines from an index and escape sequences into the output directly), wrap 1.046 (1.021 to 1.05), none 0.485; max RSS 0.40
- Shipped in: not yet released

`term.new_terminal(port, prompt)` over a `Port` (`stdio_port`, `conn_port`, `func_port`): read_line with editing keys, history and bracketed paste (`Line.pasted` is Go's ErrPasteIndicator), read_password, write above the prompt from another task, set_size, set_prompt, set_history, set_autocomplete, and the VT100 escape codes. Differences from Go: a Port read cannot return data and the end of input together (Go's dataAndEOFReader case reads once more); History and the autocomplete function run with the terminal locked (Go unlocks for them), so they must not call it.

## 2026-11-11: refactor: std/term is one file (decisions 0588, 0597)

- Kind: refactor
- Commit: this push
- Found by: decision 0597 (std/native/term.xo imports nothing native)
- Go reference: none (no behavior change)
- Test: goldens term_stdio (arm64, llvm, Go parity) and test_term (Go backend)
- Shipped in: not yet released

std/native/term.xo moved into std/term.xo. The Go backend compiles it
from that source too: the std/term part of its Go twin (std/rt/term.go)
is gone.
