# std/grapheme changes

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
