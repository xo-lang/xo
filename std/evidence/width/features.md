# std/width feature audit (decision 0691)

Every feature spec/std.md section 102 and decision 0811 stage 3 promise for std/width, each with the test that holds
it (`std/width_test.xo:NAME` is the `test "NAME"` there). The reference is golang.org/x/text v0.43.0's width package
(Kind, LookupRune, Properties.Folded, Narrow and Wide, and the Fold, Widen and Narrow transforms, checked against it
in internal/goref/width) over UAX #11 Unicode 15.0.0. No Go package row names the module in
scripts/stdaudit/map.txt (it is x/text's width package, a third-party module). Keep this list current in each
std/width change (0691 item 4). Written 2026-12-17 (ds-1, task #2400).

- [x] Kind: the six East Asian Width classes Neutral, EastAsianAmbiguous, EastAsianWide, EastAsianNarrow, EastAsianFullwidth and EastAsianHalfwidth | spec 102 | std/width_test.xo:a rune of each kind, as x/text's LookupRune
- [x] Kind prints as Go's Kind.String (EastAsianWide) | spec 102 | std/width_test.xo:Kind prints as Go's Kind.String
- [x] unicode_version is 15.0.0 | spec 102 | std/width_test.xo:the two-stage table: a block for each 256 runes, kinds 0 to 5
- [x] lookup: the Kind of a rune as x/text's LookupRune | spec 102 | std/width_test.xo:a rune of each kind, as x/text's LookupRune
- [x] kind_index: the Kind's index 0 to 5 in Go's order, 0 outside 0..=0x10FFFF | spec 102 | std/width_test.xo:the two-stage table: a block for each 256 runes, kinds 0 to 5
- [x] the table is two stages: 0x1100 blocks of 256 runes and 49 distinct 4-bit kinds | spec 102 | std/width_test.xo:the two-stage table: a block for each 256 runes, kinds 0 to 5
- [x] folded, narrowed and widened: Go's Properties.Folded, Narrow and Wide, None where there is no variant | spec 102 | std/width_test.xo:a rune's variants, as x/text's Properties
- [x] fold maps fullwidth to narrow and halfwidth to wide as x/text's transform_test.go | 0811 stage 3 | std/width_test.xo:fold, widen and narrow give x/text's transform_test.go results
- [x] narrow and widen map only runes with a narrow or wide form, returning s itself when no rune changes | 0811 stage 3 | std/width_test.xo:fold, widen and narrow give x/text's transform_test.go results
- [x] the transform tables (226 runes in 65 runs each) are generated from x/text's Properties by scripts/genwidth and exercised by the transform cases and property test | 0811 stage 3 | std/width_test.xo:fold, widen and narrow give x/text's transform_test.go results
- [x] as golang.org/x/text/width: kinds, fold, narrow and widen on generated text (reference internal/goref/width, task #1988) | 0811 stage 3 | std/width_test.xo:as golang.org/x/text/width: kinds, fold, narrow and widen (task #1988)
- [x] fold of fullwidth and halfwidth text runs in linear time (scaling guard: fold) | 0760 | std/width_test.xo:fold of fullwidth and halfwidth text runs in linear time (scaling guard: fold)
- [x] widen of ASCII runs in linear time (scaling guard: widen) | 0760 | std/width_test.xo:widen of ASCII runs in linear time (scaling guard: widen)
