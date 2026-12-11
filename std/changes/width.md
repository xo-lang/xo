# std/width changes

## 2026-12-11: feature: East Asian Width, as golang.org/x/text/width (decision 0811 stage 2, task #1969)

- Kind: feature
- Commit: this commit
- Found by: decision 0811 (owner xw #842), from xo-ai's feedback on Hxo's TUI
- Go reference: golang.org/x/text v0.43.0 width (Kind, LookupRune; tables15.0.0.go, the go1.26 build's)
- Measured: bench/perf/width against x/text, twincheck -time 5 on darwin/arm64 (a survey, not an --ab): every rune 0.491, a text's runes 0.816 Xo / Go
- Test: std/width_test.xo (3 pass), the golden term_cells
- Shipped in: not yet released

New module. `width.lookup(r)` is the rune's East Asian Width `Kind` (Neutral, EastAsianAmbiguous, EastAsianWide,
EastAsianNarrow, EastAsianFullwidth, EastAsianHalfwidth), from a two-stage table generated off x/text for every rune.
