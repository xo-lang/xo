Six more captures, recorded by `record.go` from scripted programs, in the same
format: `vim`, `less`, `dashboard` (a full-screen redraw in the manner of
`top`), `colour-and-width`, `cursor-erase-scroll` and `flood`. They hold
nothing from this machine or this repository (scanned for the user name, host
name, home and temp paths and the product name), so unlike `session.json`
they may be copied elsewhere. `top` itself was tried and dropped: it lists
every process, user names and paths included.

    go run testdata/record.go            # from internal/screen
    go run testdata/vtref.go             # writes <name>.vt.json
    node replay.mjs <name>.json <name>.xterm.json

`<name>.vt.json` is what `github.com/charmbracelet/x/vt` v0.1.0 makes of a
capture, untrimmed: at each resize and at the end, `String()`, `Render()`
(styles as SGR), every scrollback line's `String()` and `Render()`, the
cursor, and every byte the emulator wrote back. It is the oracle for
`std/term/vt`, Xo's port of that library, which must match it byte for byte.
Two runs give identical files.

Where `vt` and xterm disagree, measured 2026-12-16 with these files:

- `vim`, `less`, `dashboard`: identical at every size.
- `flood`: the scrollback differs because the service keeps 2000 lines and
  `replay.mjs` 10000, and xterm reflows wrapped lines on a resize where `vt`
  does not.
- `colour-and-width`: 3 rows at 100 columns (wide characters and emoji), and
  the reflow at 60.
- `cursor-erase-scroll`: **`vt` behaves differently from xterm.** Lines that
  scroll out of a region that does not start at the top row go into `vt`'s
  scrollback (xterm drops them), the cursor saved with `CSI s` comes back
  somewhere else after `CSI u`, and `CSI S`/`CSI T` move different rows. A
  faithful port keeps all of it; fixing it is a separate change with xterm as
  the reference. **Untested:** whether any agent's interface uses these
  sequences in a way that reaches what an agent reads.
