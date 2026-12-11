# 0811: terminal display width and grapheme-safe slicing

Status: Accepted (owner, 2026-12-11, xw #842; lead decision #843): option 1, built in three stages (std/grapheme, then the std/term functions with std/width's lookup, then std/width's transforms); proposed by xo-lang-2, task #1966

## Context

xo-ai's feedback from Hxo's TUI (2026-12-11): a TUI that truncates or pads text to a column count has no std
help, so it splits multi-byte and wide characters or miscounts columns. Hxo carries its own answer in
`tui/markdown.xo`: `unicode_cp_width` (a hand list of wide ranges and emoji, "matching macOS terminal wcwidth"),
`ansi_vis_cols` (columns of an ANSI-styled string) and `clip_ansi_cell` (clip to N columns, add `…`). That
code counts one code point at a time, so it gets a ZWJ family (`👨‍👩‍👧`, 5 code points, 2 columns), a flag (two
regional indicators, 2 columns), and a base letter plus a combining mark that is not in its list wrong, and it
can cut between the code points of one such character.

What std has today (checked 2026-12-11 on origin/main):

- `Str.runes()`, `Str.rune_count()`, slicing by byte offset (`s[i..j]`, views since decision 0330), and the
  `Rune.is_*` class methods (std/prelude.xo). Nothing groups code points into user-perceived characters.
- std/uniclass: the `\p{...}` tables for std/regexp (Unicode 15.0.0), internal, no width or break property.
- std/norm (decision 0476): UAX #15 normalization, Unicode 15.0.0. Not segmentation.
- std/term: colors, `strip` (removes ANSI escapes), and the line editor (`Terminal`, Go's x/term), whose
  `visual_len` counts every non-escape code point as one column, as Go's x/term does.
- std/tabwriter: counts runes for cell widths, as Go's text/tabwriter does.
- No East Asian Width data anywhere in std (the wasm libc's `wcwidth.c` is musl's, not reachable from Xo).

Go's answer is split: golang.org/x/text/width gives the East Asian Width property (UAX #11) and the
fold/widen/narrow transforms, but Go has no grapheme segmentation in std or x/text. Go TUIs use
github.com/rivo/uniseg (MIT; UAX #29 grapheme clusters plus `StringWidth`), which lipgloss and bubbletea
depend on, or the older github.com/mattn/go-runewidth (per code point, like Hxo's).

## Options

1. Two pure modules plus three std/term functions (recommended):

   ```xo
   // std/width: golang.org/x/text/width (UAX #11), tables generated from x/text v0.43.0 (Unicode 15.0.0)
   pub enum Kind { Neutral, EastAsianAmbiguous, EastAsianWide, EastAsianNarrow, EastAsianFullwidth, EastAsianHalfwidth }
   pub fn lookup(r: Rune) -> Kind                    // Go's width.LookupRune(r).Kind()
   pub fn fold(s: Str) -> Str                        // Go's width.Fold.String
   pub fn widen(s: Str) -> Str                       // Go's width.Widen.String
   pub fn narrow(s: Str) -> Str                      // Go's width.Narrow.String

   // std/grapheme: UAX #29 extended grapheme clusters, Unicode 15.0.0
   pub fn clusters(s: Str) -> List[Str]              // views into s, never a split code point
   pub fn count(s: Str) -> Int                       // user-perceived characters
   pub fn next_break(s: Str, at: Int) -> Int         // byte offset of the first boundary after at
   pub fn is_break(s: Str, at: Int) -> Bool          // whether byte offset at is a cluster boundary
   pub fn cluster_width(c: Str, ambiguous_wide: Bool = false) -> Int  // 0, 1 or 2 columns, uniseg's rules

   // std/term: display width of terminal text, escapes skipped, clusters never split
   pub fn cells(s: Str, ambiguous_wide: Bool = false) -> Int
   pub fn clip(s: Str, cols: Int, tail: Str = "…", ambiguous_wide: Bool = false) -> Str
   pub fn pad(s: Str, cols: Int, align: Align = Align.Left, ambiguous_wide: Bool = false) -> Str
   ```

   - **std/width** is a straight port of x/text/width with its tests, as std/norm ported x/text/unicode/norm.
   - **std/grapheme** follows UAX #29's extended grapheme cluster rules (GB1 to GB999: CR LF, controls, Hangul
     syllables, Extend and ZWJ, SpacingMark, Prepend, emoji ZWJ sequences, regional indicator pairs). Tables:
     Grapheme_Cluster_Break and Extended_Pictographic from the Unicode 15.0.0 UCD, the same version as std/norm
     and std/uniclass. The algorithm is ported from rivo/uniseg's state machine (MIT, attribution in the
     header), which is what Go TUIs use, so Xo and Go programs agree on column counts.
   - **cluster_width** is uniseg's rule: the width of a cluster's first code point that has one (0 for
     controls, marks and zero-width code points; 2 for East Asian Wide and Fullwidth, and for
     Extended_Pictographic with emoji presentation or followed by VS16; 1 otherwise), with East Asian
     Ambiguous as 1, or 2 when `ambiguous_wide` (CJK locales; uniseg's `EastAsianAmbiguousWidth`, runewidth's
     `IsEastAsian`).
   - **term.cells** and **term.clip** skip the escapes `term.strip` removes (CSI and OSC), so styled text
     measures and clips as Hxo's `ansi_vis_cols` and `clip_ansi_cell` meant to: `clip` keeps every escape
     (a style still closes) and drops only text, cuts at a cluster boundary, and puts `tail` within `cols`
     (a wide cluster that would straddle the edge is dropped and the gap filled with a space). `pad` adds spaces
     to `cols` cells (`Align` is std/term's new `Left`, `Right`, `Center`).

   Where they live: std/width and std/grapheme are pure and know nothing about terminals (a web page or a
   fixed-width file report needs them too); std/term owns escapes and the "how many columns" question. The
   tables are included only in programs that import the modules (they stay out of std/prelude, so `Str`
   costs no program anything). Follow-ups, separate tasks after acceptance, each a behavior change with its
   change log and CHANGELOG line: std/term's `Terminal` measures the prompt and line with `cells` (Go's x/term
   counts code points, so this one departs from Go), and Hxo replaces its three helpers with std/term's.

   Cost: a generator in scripts/ (x/text's width table, and GraphemeBreakProperty.txt and emoji-data.txt
   of Unicode 15.0.0, committed with checksums as gennorm does), the two modules (estimated, unverified: 150
   lines for width plus its table, 300 for grapheme plus its table, 150 for the term functions), spec/std.md
   sections, change logs, and evidence: Unicode's GraphemeBreakTest.txt (the conformance file, every case),
   x/text/width's tests, and a seeded corpus compared with uniseg's `Graphemes` and `StringWidth` and
   x/text/width in internal/goref (uniseg is a new test-only Go dependency there). Table size is reported as
   0476 did: `__text` and binary size of a program importing each module.
2. Display width per code point only (Hxo's and go-runewidth's approach, in std/term): smaller (no break
   tables), but wrong for ZWJ sequences, flags, and marks outside the list, and a clip can still split one
   user-perceived character. Rejected as the end state; it is what Hxo has today.
3. Grapheme clusters as `Str` methods in std/prelude (`s.graphemes()`): convenient, but the break tables
   (estimated tens of KB) would ship in every program's prelude and in xo's own closure. Rejected for the
   tables, so the module is the place.
4. Call the platform's `wcwidth`: differs between macOS, glibc, musl and Windows (no wcwidth there), is absent on
   wasm, and is per code point. Rejected.

## Recommendation

Option 1, built in this order so the owner can stop after any step: std/grapheme (the splitting bug), then
the std/term functions with std/width's lookup (the width bug), then the rest of std/width's transforms.

## Consequences

Two new public modules (hence this ADR), std/term grows three functions and an enum, and an estimated (unverified)
50 to 100 KB of generated tables in programs that import them. The Unicode version stays pinned at 15.0.0 with
std/norm and std/uniclass; a bump regenerates all three together, with change log entries. Column counts match
Go programs built on uniseg; terminals that render emoji or ambiguous characters differently (some do) still
differ, which `ambiguous_wide` covers for the common CJK case only.

Stage 1 (task #1967, 2026-12-11) ships std/grapheme without `cluster_width`: the width needs std/width's East Asian
Width table and uniseg's emoji presentation table, so it comes with stage 2. Stage 2 (task #1969) and stage 3
(task #1972) followed the same day.

## Alternatives

Listed above (2, 3, 4). Also considered: one module (`std/textwidth`) holding both; rejected because
segmentation is useful without width (a cursor that moves by character, a text field's backspace) and
x/text/width's API is ported whole as its own module, as std follows Go's package boundaries where Go has one.
