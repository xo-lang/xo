Six synthetic PTY captures and their oracles for `std/term/vt` (decision
0827): `vim`, `less`, `dashboard` (a full-screen redraw in the manner of
`top`), `colour-and-width`, `cursor-erase-scroll` and `flood`.

`<name>.json` is a capture: a JSON list of events, `{"k":"size","c":COLS,"r":ROWS}`
or `{"k":"data","b":BASE64}` (the bytes a program wrote, in the chunks it
wrote them). They were recorded from scripted programs by Crosswalk's
recorder (internal/screen's testdata/record.go in that repository, not in
this tree) and hold nothing from the recording machine: they were scanned
for the user name, host name, home and temp paths and the product name.
They are inputs only; nothing here regenerates them.

`<name>.vt.json` is what `github.com/charmbracelet/x/vt` v0.1.0 makes of the
capture, untrimmed: at each resize and at the end, `String()`, `Render()`
(styles as SGR, links as OSC 8), every scrollback line's `String()` and
`Render()` (2000 lines kept), the cursor, and every byte the emulator wrote
back (base64). Since task #2333 (decision 0828) each snapshot also holds
`widths` (a string per screen row, a digit per cell: its column width) and
`links` (`y,x,url_hex,params_hex` for each linked cell), each scrollback
line its `widths` and `links` (`x,url_hex,params_hex`), and the file ends
with `events`: one tab-separated string per vt callback in order (`alt`,
`cursor`, `mode NUM DEC SET`, `bell`, `title`, `icon`, `cwd`, `shape` and
the color callbacks). `std/term/vt_test.xo` checks `std/term/vt` against
it byte for byte. Regenerate it, or check it, with the vendored library:

    cd bench/perf/termvt/govendor
    go run -mod=vendor ./vtref ../../../../std/term/testdata/term_vt          # write
    go run -mod=vendor ./vtref -check ../../../../std/term/testdata/term_vt   # compare

Two runs give identical files. `internal/stdtest` TestTermVtCaptureOracle
runs the check, and TestTermVtDifferential compares `std/term/vt` with vt on
seeded random streams (task #2334).

Where vt and xterm disagree, measured 2026-12-16 with these files (Crosswalk's
xterm.js replay):

- `vim`, `less`, `dashboard`: identical at every size.
- `flood`: the scrollback differs because the capture keeps 2000 lines and
  the replay 10000, and xterm reflows wrapped lines on a resize where vt does
  not.
- `colour-and-width`: 3 rows at 100 columns (wide characters and emoji), and
  the reflow at 60.
- `cursor-erase-scroll`: vt behaves differently from xterm. Lines that scroll
  out of a region that does not start at the top row go into vt's scrollback
  (xterm drops them), the cursor saved with `CSI s` comes back somewhere else
  after `CSI u`, and `CSI S`/`CSI T` move different rows. The port keeps vt's
  behavior; where it deliberately differs from vt is decision 0828.
