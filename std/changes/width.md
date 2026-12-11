# std/width changes

## 2026-12-11: feature: fold, narrow and widen, as x/text's width transforms (decision 0811 stage 3, task #1972)

- Kind: feature
- Commit: this commit
- Found by: decision 0811 (owner xw #842), stage 3
- Go reference: golang.org/x/text v0.43.0 width (Properties.Folded, Narrow, Wide; Fold, Narrow, Widen; transform_test.go TestFold, TestWiden, TestNarrow)
- Measured: bench/perf/width against x/text, twincheck -time 5 on darwin/arm64 (a survey, not an --ab): fold 0.686, narrow 0.872, widen 1.109 Xo / Go (widen writes three bytes for each ASCII rune; open)
- Test: std/width_test.xo: x/text's 27 transform cases whose source is valid UTF-8 (the others test a streaming buffer), the variants of single runes; the golden width_fold
- Shipped in: not yet released

`width.fold(s)`, `narrow(s)` and `widen(s)` replace each rune that has a variant (fullwidth `Ａ` and `A`, halfwidth `ｱ`
and `ア`, a space and U+3000), and `folded(r)`, `narrowed(r)` and `widened(r)` give a rune's variant or None.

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
