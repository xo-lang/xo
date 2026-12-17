# std/grapheme feature audit (decision 0691)

Every feature spec/std.md section 101 and decision 0811 stages 1 and 2 promise for std/grapheme, each with the test
that holds it (`std/grapheme_test.xo:NAME` is the `test "NAME"` there). The reference is github.com/rivo/uniseg v0.4.7
(graphemerules.go, its Grapheme_Cluster_Break and Extended_Pictographic tables, and StringWidth) over UAX #29 Unicode
15.0.0; no Go package maps to the module in scripts/stdaudit/map.txt (Go's std and x/text have no grapheme
segmentation). Keep this list current in each std/grapheme change (0691 item 4). Written 2026-12-17 (ds-1, task
#2400).

- [x] unicode_version is 15.0.0, the version of std/norm and std/uniclass | 0811 | std/grapheme_test.xo:the tables are Unicode 15.0.0
- [x] clusters: the extended grapheme clusters of a Str as views into it, joined they are s; every GraphemeBreakTest.txt and uniseg case splits as Unicode 15.0.0 says | spec 101 | std/grapheme_test.xo:every GraphemeBreakTest.txt and uniseg case splits as Unicode 15.0.0 says
- [x] clusters of accents, flags, ZWJ families, skin tones and Hangul jamo; CR LF is one cluster | spec 101 | std/grapheme_test.xo:the clusters of a TUI's text: accents, flags, ZWJ families, skin tones, Hangul jamo
- [x] count: the number of clusters (uniseg's GraphemeClusterCount) | spec 101 | std/grapheme_test.xo:the clusters of a TUI's text: accents, flags, ZWJ families, skin tones, Hangul jamo
- [x] next_break: the end of the cluster starting at a boundary offset; s.len() at or past the end | spec 101 | std/grapheme_test.xo:next_break walks from any boundary and stops at the end
- [x] is_break: whether a byte offset is a boundary, walking from 0; false outside s | spec 101 | std/grapheme_test.xo:is_break is false outside s
- [x] cluster_width: terminal columns as uniseg's StringWidth on every width_test.go case | 0811 stage 2 | std/grapheme_test.xo:cluster_width is uniseg's StringWidth on every width_test.go case
- [x] cluster_width: CJK, emoji presentation, VS15 and VS16, flags, ambiguous runes, controls and marks 0, U+2FFFE to U+3FFFF 1 | 0811 stage 2 | std/grapheme_test.xo:cluster_width: CJK, emoji presentation, VS15 and VS16, flags, ambiguous runes
- [x] the tables are 1104 ranges of Grapheme_Cluster_Break and Extended_Pictographic, generated from uniseg's; Hangul LV and LVT are computed | spec 101 | std/grapheme_test.xo:every GraphemeBreakTest.txt and uniseg case splits as Unicode 15.0.0 says
- [x] as github.com/rivo/uniseg: cluster ends, count and width on generated text and invalid bytes (reference internal/goref/grapheme, task #1988) | 0811 | std/grapheme_test.xo:as github.com/rivo/uniseg: cluster ends, count and width (task #1988)
- [x] a base with a run of combining marks counts in linear time (scaling guard: marks) | 0760 | std/grapheme_test.xo:one base with a run of combining marks counts in linear time (scaling guard: marks)
- [x] a run of regional indicators counts in linear time (scaling guard: flags) | 0760 | std/grapheme_test.xo:a run of regional indicators counts in linear time (scaling guard: flags)
