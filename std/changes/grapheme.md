# std/grapheme changes

## 2026-12-11: test: a property against github.com/rivo/uniseg v0.4.7, scaling guards and evidence programs (task #1988)

- Kind: test
- Commit: this commit
- Found by: task #1988 (batch 10: std/grapheme enters Proven)
- Go reference: github.com/rivo/uniseg v0.4.7 through internal/goref/grapheme
- Test: std/grapheme_test.xo's property "as github.com/rivo/uniseg" (cluster ends, count and width, 20,000 cases match), two "scaling guard" tests on testing.growth; std/evidence/grapheme/scaling and interop programs
- Shipped in: not yet released

std/grapheme's fuzz, interop and scaling evidence can run: `stdproven fuzz grapheme` uses the property, and the scaling cases grow about tenfold from n to 10n.

## 2026-12-11: feature: cluster_width, terminal columns as uniseg's StringWidth (decision 0811 stage 2, task #1969)

- Kind: feature
- Commit: this commit
- Found by: decision 0811 (owner xw #842)
- Go reference: github.com/rivo/uniseg v0.4.7 width.go (runeWidth, StringWidth), grapheme.go (FirstGraphemeClusterInString's width), emojipresentation.go
- Measured: bench/perf/grapheme `width` against uniseg.StringWidth, twincheck -time 5 on darwin/arm64 (a survey): 0.895 Xo / Go
- Test: std/grapheme_test.xo: every case of uniseg's width_test.go (333) and edges (VS15, VS16, ambiguous_wide, U+2FFFE), the golden term_cells
- Shipped in: not yet released

`grapheme.cluster_width(c, ambiguous_wide: false)` gives the terminal columns of c, cluster by cluster, as uniseg's
StringWidth: wide CJK and emoji 2, combining marks 0, Ambiguous runes 2 when `ambiguous_wide`.

## 2026-12-11: feature: UAX #29 grapheme clusters (decision 0811 stage 1, task #1967)

- Kind: feature
- Commit: this commit
- Found by: task #1966 (xo-ai's feedback from Hxo's TUI, 2026-12-11; decision 0811, owner xw #842)
- Go reference: github.com/rivo/uniseg v0.4.7 grapheme.go (Graphemes, GraphemeClusterCount, FirstGraphemeClusterInString), graphemerules.go and graphemeproperties.go
- Measured: bench/perf/grapheme against uniseg, twincheck -time 5 on darwin/arm64 (a survey, not an --ab): count 0.586, clusters 0.442, ascii 0.188 Xo / Go
- Test: std/grapheme_test.xo (5 pass): every GraphemeBreakTest.txt case of Unicode 15.0.0 and uniseg's grapheme cases (625), boundaries, the ASCII fast path, offsets outside s
- Shipped in: not yet released

New module. `grapheme.clusters(s)` splits a Str into user-perceived characters (views into s), `count(s)` counts
them, `next_break(s, at)` and `is_break(s, at)` find boundaries by byte offset, so a TUI cuts text without splitting
an accent from its letter, a flag, an emoji ZWJ sequence or a Hangul syllable of jamo. Unicode 15.0.0, as std/norm.
