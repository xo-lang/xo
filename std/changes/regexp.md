# std/regexp changes

## 2026-12-14: test: a class name no Unicode table resolves is refused (task #2203)

- Kind: test
- Commit: this commit
- Found by: task #2203, from the #2181 oracle audit: "a class name Go rejects is resolved instead"
- Go reference: go1.26.11's regexp.Compile, run directly for six spellings; and Go 1.27's

  aliases.scripts (b66, task #871) for the accept direction the neighbouring test pins
- Test: std/regexp "a class name no Unicode table resolves is refused (task #2203)"

No behavior change: the test pins what the tree already does. `\\p{_Aladam}`,
`\\p{_Aladam_}`, `\\p{Zzzz}`, `\\p{Nosuchclass}`, `\\P{_Aladam}` and
`\\p{OldItalicc}` all error in Xo and in Go 1.26.11, so the divergence #2203
reported no longer reproduces: it was closed by #871's canonical-name lookup,
which is what made every spelling of a real script resolve.

The accept direction was already pinned ("a script with an underscore is found
by any spelling"); this is the other direction, so a lookup that fell back to
some table on a miss would now fail instead of silently compiling. Checked to
bite: making class_of's miss arm return table 0 fails the test with all six
spellings "compiled".

`\\p{Adlam_}` is deliberately not in the list: Go 1.26.11 accepts it, so Xo
accepting it is agreement, not a divergence.

- Shipped in: not yet released

## 2026-12-12: perf: one store per run queue entry

- Kind: perf
- Commit: this commit
- Found by: task #2067 (bench/perf/regexp replace_all 1.067 of Go on linux/amd64; callgrind put 1311M of Xo's 2023M in add against Go's machine.add at 910M)
- Go reference: regexp exec.go queue (sparse and dense, an entry's thread pointer nil when no thread waits)
- Test: test/codegen/regexpq (regexp.add stores no zero to a second list per entry)
- Shipped in: not yet released

The run queue kept whether a thread waits at an entry in a list of its own,
so adding an entry stored twice and checked two lists unshared. The flag is
now the low bit of the entry's pc: replace_all 2023.4M to 1928.6M
instructions (callgrind, linux/amd64).

## 2026-12-06: test: Go's regexp tables and RE2 files as a corpus

- Kind: test
- Commit: this commit
- Found by: task #1642 (the find, compile, replace and QuoteMeta tables were pinned in std/regexp_test.xo with Go's answers, but no citation made gotestparity count them, and the RE2 files ran only through the native engine's own test)
- Go reference: regexp find_test.go findTests; all_test.go replaceTests, replaceLiteralTests, splitTests (n == -1), metaTests, goodRe and badRe; testdata/re2-search.txt and re2-exhaustive.txt.bz2 (go1.26.11)
- Test: internal/stdtest/testdata/corpus/regexpgotests "go's regexp find tables answer as go does" and its seven siblings, run by TestStdCorpora on arm64 and LLVM
- Shipped in: not yet released

scripts/regexpgotests reads the Go tables and asks internal/goref/regexp for
each answer, so the corpus compares std/regexp with Go rather than with
transcribed expectations: 87 find rows (first match and every match's
submatch indexes), 72 ReplaceAll and 15 ReplaceAllLiteral rows, 18 split
rows (Go's n == -1 rows; std's split takes no n), QuoteMeta's 6 rows, the
17 accepted and 11 rejected expressions with Go's error text, the 1,888
(pattern, text) pairs of re2-search.txt, and every 1000th pair of
re2-exhaustive.txt.bz2 (5,716 of the file's millions, Go's CI-sized run).
Patterns Go's parser refuses, like `\C`, are skipped as Go's own harness
skips them. The header lists what is skipped and why: Longest, Expand,
SubexpNames and LiteralPrefix are not std/regexp's API, and the internals
tests stay internals. std/regexp's cited Go tests go from 8 of 31 to 32 of
35 (the three left are MatchFunction, ParseAndCompile and CompileOnePass).

## 2026-12-04: test: Go's findTests, compile, replace and QuoteMeta tables

- Kind: test
- Commit: this commit
- Found by: task #1304 (GO_CASES carries re2-search.txt and extras; these Go tables were not ported)
- Go reference: regexp find_test.go findTests and all_test.go goodRe, badRe, replaceTests, replaceLiteralTests, replaceFuncTests and metaTests (go1.26.11)
- Test: std/regexp_test.xo "as Go's regexp findTests: FindAllStringSubmatchIndex", "as Go's regexp TestGoodCompile: every good expression compiles", "as Go's regexp TestBadCompile: every bad expression gives Go's error text", "as Go's regexp TestReplaceAll and TestReplaceAllLiteral", "as Go's regexp TestReplaceAllFunc", "as Go's regexp TestQuoteMeta: the metacharacters, and the quoted pattern matches itself"
- Shipped in: not yet released

The find table's 81 rows pin every match's group indexes (the six rows that need
invalid UTF-8 bytes are left out, as std/regexp takes a Str); the compile tables pin
17 accepted and 11 rejected expressions with Go's error text; 72 ReplaceAll, 15
ReplaceAllLiteral and 3 ReplaceAllFunc rows pin `$name`, `$$` and literal replacement;
and QuoteMeta's six rows pin the escapes and that a quoted pattern matches its own text.

## 2026-11-24: fix: a script with an underscore is a class again (b66)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b66 (task #871)
- Go reference: Go 1.27 regexp/syntax unicodeTable (aliases.scripts); Go 1.25 and 1.26 refuse these names, Go 1.24 took the exact ones
- Test: std/regexp module tests "a script with an underscore is found by any spelling" and "Go's regexp on its Unicode classes" (229 rows, Go 1.27's answers on Unicode 15), both failing before
- Shipped in: not yet released

`\p{Old_Italic}`, `\p{Linear_B}` and the other 43 Unicode scripts with an
underscore in the name were refused ("invalid character class range"),
in every spelling: the port of Go 1.25's canonical name lookup drops the
underscores and then missed the script. std/uniclass now finds a script
by its canonical name, as Go 1.27 does.

## 2026-11-19: fix: a group repeated zero times is still a group

- Kind: fix
- Commit: this commit
- Found by: std/evidence/regexp gotests (task #403: Go's findTests[54], `(a){0}` on "", gave one span, Go's two)
- Go reference: regexp/regexp.go (pad: a match is padded with -1 to 2*(numSubexp+1), numSubexp from the parse before Simplify), go1.26
- Test: std/regexp module test "a group repeated zero times still counts" (fails before: captures_index gave [Some((0, 0))])
- Shipped in: not yet released

Simplify drops the capture of a group repeated `{0}` times, so its match
had no positions for it, and captures, captures_all, captures_index and
captures_all_index left it out (a later group moved down one). Each now
gives every parsed group, None for one that did not take part, as Go's
FindStringSubmatchIndex.

## 2026-11-18: fix: a pattern past Go's size or rune limits is "expression too large"

- Kind: fix
- Commit: this commit
- Found by: TestUniclassFuzz's hostile cases (task #352: a class nested 100,000 deep compiled here and was too large in Go)
- Go reference: regexp/syntax/parse.go (checkLimits, checkSize, calcSize; maxSize 3355443, maxRunes 33554432), go1.26
- Test: std/regexp module test "Go's size and rune limits" (fails before: every case compiled); TestUniclassFuzz seeds 2 and 3 pass
- Shipped in: not yet released

The parser now counts runes on every push and, once the repeat count could
pass Go's maxSize, the program size of each node, as Go's parser does, and
fails at the same point with ErrLarge's text. The thresholds match Go's:
`^(?:` nested 8,485 deep around `\p{L}` compiles and 8,486 does not;
`a{1000}` repeated 3,355 times compiles and 3,356 does not.

## 2026-11-17: perf: the backtracker allocates one buffer a search and pushes its ALT job inline

- Kind: perf
- Commit: this push
- Found by: task #271 (std performance to Proven; bench/perf/regexp match was 1.137 of Go's wall on host 1, 1.154 on the Mac)
- Go reference: regexp/backtrack.go (Go keeps its bitState in a pool; Xo keeps no package caches, so the three lists a search allocated become one)
- Test: the regexp module tests (arm64, llvm); bench/perf/regexp's checksums equal Go's (twincheck)
- Timing: Mac, 3,000,000 is_match calls: 0.54 s to 0.45 s user; twincheck -time 5 match 1.154 to 1.010 of Go's wall; host 1 `xo bench --ab` (ab-host.sh d166da7d4 f23cd9e21, n=3) wall 0.882 (0.854 to 0.907), better
- Shipped in: not yet released

A backtracking search allocated a visited bitmap, a job stack and the
capture positions separately; they now share one list (captures, then
the visited bits, then the jobs, which grow at the end), and the push of
an ALT's second branch, the hottest, is written inline in the loop.

## 2026-11-16: fix: a backslash before a non-ASCII rune is an invalid escape, not a fault

- Kind: fix
- Commit: this push
- Found by: internal/stdtest/regexpfuzz_test.go (task #108), its first 20,000 cases
- Go reference: regexp/syntax parse.go (parsePerlClassEscape, t[:2]; Copyright 2011 The Go Authors, BSD-style license)
- Test: std/regexp_test.xo "a backslash before a non-ASCII rune is Go's invalid escape, in a class and out" (faulted before); TestRegexpFuzz 20,000 cases (arm64)
- Shipped in: not yet released

`compile("[\\é]")` and `compile("\\é")` faulted (a slice of the pattern cut the rune after the backslash, where Go's parser looks for a Perl class in the next two bytes); they now fail with Go's message, invalid escape sequence and the escape (``\é``).

## 2026-11-15: feature: all matches with groups, positions, a function per match

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): FindAll(String)Submatch, Find(String)SubmatchIndex, FindAll(String)SubmatchIndex, FindAll(String)Index, ReplaceAll(String)Func
- Go reference: regexp (go1.26.1)
- Test: internal/stdtest/testdata/corpus/regexp (scripts/stdcorpus regexp): every pattern and input of the corpus also checks the five new forms against Go (go, arm64, llvm)
- Shipped in: not yet released
- Timing: none

`captures_all`, `captures_index`, `captures_all_index`, `find_all_index`
and `replace_all_with` over the same matcher and match walk as
`find_all` and `replace_all`.

## 2026-11-11: port: one file, and the Go backend runs the Xo port

- Kind: port
- Commit: this push
- Found by: decision 0597 part 2 (std modules and native imports)
- Go reference: regexp, regexp/syntax (go1.26.1)
- Test: std/regexp_test.xo on arm64 and LLVM; internal/stdtest corpus regexp (go, arm64, LLVM); bench/perf/regexp's five checksums equal on arm64, LLVM and Go

std/regexp.xo holds the whole engine; the native fast paths it used
(raw.zero_ints, scan.find, raw.byte_at) became portable code, except
`zeros` (one zeroed allocation), `must` (a fault at the caller's line)
and `simple_fold` (native/llrt/unicode's table), which are its native
part. The Unicode class tables moved to the internal module
std/uniclass. The Go backend, which called Go's regexp, now runs the
same Xo engine, so its matches and errors are the native ones. Timing: bench/perf/regexp, xo bench --ab on linux/arm64 host 1 against the base 9e8095f26: compile 0.968 (0.963 to 0.982), match 0.994, replace_all 1.012 and captures 0.998 within noise, find_all 1.036 (1.029 to 1.044) slower: the port reads input bytes with a bounds-checked b[pos] where the native code used an unchecked raw.byte_at, and the arm64 bounds analysis (opt.xo, decision 0184) has no loop lower bound to drop the check; a compiler item removes it.

## 2026-11-04: fix: a pattern with a surrogate literal compiles and matches nothing

- Kind: fix
- Commit: this push
- Found by: the surrogate audit after b27 (every Rune conversion of decoded input in std)
- Go reference: regexp/syntax accepts `\x{D800}` (it matches no text); `\x{110000}` is an error
- Test: golden std_surrogate_decoders
- Shipped in: not yet released

`regexp.compile("\\x{D800}")` faulted while computing the literal prefix. The prefix now stops before a surrogate.

## 2026-10-29: perf: compile sets a class's ASCII bitmap a 32 bit word at a time

- Kind: perf
- Commit: this commit
- Found by: bench/perf/regexp compile's profile after 910c0f906 (ascii_bytes 7.7%: a bit at a time for every rune of a range, and all 128 for `.`)
- Go reference: none (the ASCII bitmap is Xo's own matching filter; Go's compile has no such step)
- Test: std/native/regexp_test.xo; internal/stdtest corpus regexp (go, arm64, LLVM); bench/perf/regexp's checksums equal Go's

ascii_range sets the bits of a range's ASCII part a word at a time (at
most four words), where the loop set one bit for each rune; `.` and
`(?s).` set the four words whole, less the newline's bit for `.`. Quiet
--ab, 15 rounds, the parent's std as A (bench/perf/regexp): compile wall
0.945 (0.944 to 0.95), instructions 0.944; match the same instructions,
wall 0.982. Against Go: compile 1.147 (1.138 to 1.155; 910c0f906 left it
at 1.208, 1.68 before both), instructions 1.007.

## 2026-10-28: perf: compile walks the tree's height only past 1000 nodes, makes its lists once, and takes \d, \s, \w as they are

- Kind: perf
- Commit: this commit
- Found by: bench/perf/regexp's compile row at 1.68 times Go's time; its CPU profile (list growth in Parser.node and Prog.inst, Parser.height on every pattern, perl classes copied and cleaned each use)
- Go reference: regexp/syntax parse.go (checkHeight returns while numRegexp < maxHeight; perlGroup's tables)
- Test: std/native/regexp_test.xo; internal/stdtest corpus regexp (go, arm64, LLVM); bench/perf/regexp's checksums equal Go's

compile() checked the parse tree's height (Go's maxHeight 1000) by
walking the whole tree for every pattern; a tree's height is at most its
node count, so it walks only past 1000 nodes, as Go. The parser's nine
lists and the program's five are made with a capacity from the pattern's
length, where every node grew all of them from empty. Prog.compile reads
the parser (not `var`). `\d`, `\s` and `\w` without case folding are
their constant ranges, already sorted and apart, where each use appended
them to a new list and sorted it. Quiet --ab, 15 rounds, the parent's
std as A (bench/perf/regexp): compile wall 0.726 (0.718 to 0.732),
instructions 0.714; match's instructions equal (1.0), its wall 1.022
(1.012 to 1.033; the same instructions, so layout); find_all,
replace_all and captures instructions 0.9999 to 1.0. Against Go: compile
1.208 (1.2 to 1.222; was 1.68), instructions 1.065.

## 2026-10-22: perf: the Pike step adds threads straight from the run queue's group positions

- Kind: perf
- Commit: b487f0c33
- Found by: XO_PROF of the replace row (`add` and `exec`, the Pike matcher)
- Go reference: none (Go copies each thread's captures; this reads them in place)
- Test: std/native/regexp_test.xo, internal/llvm testdata golden regexp_table, internal/stdtest corpus regexp; timing row against Go: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md

Stepping a thread copied its group positions into a scratch list, and
`add` copied them again into the next queue. `add` now takes the source
list and an offset and reads the run queue's positions in place (a capture
instruction sets and restores its slot there), so a surviving thread is
copied once. Matches are unchanged.

## 2026-10-22: perf: compiling builds the ASCII bitmaps from the class ranges

- Kind: perf
- Commit: c635bbd80
- Found by: XO_PROF of the compile row (half the time was in the ASCII bitmap and first byte setup)
- Go reference: none (Go has no ASCII bitmaps; this is Xo's own table, built cheaper)
- Test: std/native/regexp_test.xo, internal/llvm testdata golden regexp_table, internal/stdtest corpus regexp; timing row against Go: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md

Compiling a pattern built each rune instruction's 128 bit ASCII bitmap by
testing every byte with a binary search over the class, and the first byte
filter did the same again. The bitmap is now set from the class's ranges
(clipped to ASCII), and the first byte filter ORs the bitmaps. Matching is
unchanged.

Instructions, `xo bench --ab --rounds=5`, new over old (B / A): compile 0.400
(wall 0.513), alt_compile 0.481. Against Go (Xo / Go): compile 1.48x (was
3.57x), alt_compile 1.72x (was 3.30x).

## 2026-10-22: perf: the parser factors common prefixes out of alternations

- Kind: perf
- Commit: 64973154a
- Found by: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md (three of onepass_test.go's one-pass patterns were not one-pass here; Go's parser factors `a|aa`)
- Go reference: regexp/syntax/parse.go (maybeConcat, factor, swapVerticalBar, cleanAlt, mergeCharClass; go1.26.1)
- Test: std/native/regexp_test.xo (11,508 alternation cases from Go), internal/llvm/testdata/golden/regexp_table, internal/stdtest corpus regexp; timing row against Go: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md

The parser now joins adjacent literals into strings and factors the common
prefix out of an alternation as Go's does: `abc|abd|aef` is `a(?:b[cd]|ef)`,
`a|b|c` is `[a-c]`, a common leading class or fixed repeat is shared, and a
run of empty arms is one. Matches and groups are the same (4,760 anchored and
11,508 alternation cases from Go's package pass); the programs are smaller, so
the matchers do less work on keyword alternations, and `a|aa` style patterns
are one-pass again. `xo bench --ab` instructions: matching keyword alternations
(`GET|POST|...`, month names, URL schemes) 0.79x, compiling them 0.93x;
compiling patterns without an alternation 1.013x (the extra parser work).

## 2026-10-22: perf: Go's one-pass matcher for patterns anchored with \A

- Kind: perf
- Commit: 7c1a454e5
- Found by: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md (the one-pass matcher was the last of Go's matchers not ported; anchored row 1.20x Go's instructions)
- Go reference: regexp/onepass.go, regexp/exec.go doOnePass (go1.26.1); onepass_test.go's patterns
- Test: std/native/regexp_test.xo (4,760 anchored cases from Go), internal/llvm/testdata/golden/regexp_table, internal/stdtest corpus regexp; timing row against Go: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md

A pattern starting with `\A` (`^` without `(?m)`) whose every alternation is
decided by the next rune now runs in one pass over the text: no backtracking,
no visited bits, no thread list. Compile checks the program as Go's
compileOnePass does (alternation legs with disjoint rune sets, empty matches
only at `\z`, fewer than 1,000 instructions) and keeps its tables in
`Prog.one`; other patterns run as before. `xo bench --ab` instructions on the
anchored row (short texts, `is_match` and `captures`): 0.87x of the
backtracker, 1.04x Go's; the unanchored rows moved within 0.3%.

## 2026-10-22: perf: the Pike matcher skips empty width contexts it cannot use

- Kind: perf
- Commit: 08c6beb97
- Found by: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md (replace 1.53x Go; profile: add 51%, exec 30%, empty_context and is_word_char 8%)
- Go reference: regexp/exec.go (the context of each position is only needed by empty width instructions)
- Test: internal/llvm/testdata/golden/regexp_table, internal/stdtest corpus regexp, std/native/regexp_test.xo; timing row against Go: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md

The compiled program records whether any instruction is an empty width
assertion (^, $, \b); when none is, the Pike loop no longer computes the
before and after context at every position, and the step copies a thread's
first two group positions without a loop. `xo bench --ab` instructions
against the previous step: find_all 0.968x, replace 0.965x (replace 1.47x Go's
instructions); the backtracker's rows moved within 0.3%; output unchanged.

## 2026-10-22: perf: the Pike matcher's threads without a call or a copy loop

- Kind: perf
- Commit: 6370baa83
- Found by: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md (replace 1.68x Go)
- Go reference: regexp/exec.go add (go1.26.1)
- Test: internal/llvm/testdata/golden/regexp_table, internal/stdtest corpus regexp, std/native/regexp_test.xo; timing row against Go in the result file

`add` copies a thread's first two group positions without a loop and queues the
thread of an ALT's first branch directly when it is a rune instruction. `xo
bench --ab` instructions against the previous step: find_all 0.887x, replace
0.911x (find_all now 0.93x Go's instructions, replace 1.53x); output unchanged.

## 2026-10-22: perf: ASCII bitmaps and inlined hot calls in both matchers

- Kind: perf
- Commit: a5d648ddc
- Found by: bench/results/regexp-first-byte-2026-10-22.md (match 1.87x, replace 1.98x Go)
- Go reference: regexp/backtrack.go (shouldVisit, push) and regexp/exec.go (add), whose calls Go's compiler inlines
- Test: internal/llvm/testdata/golden/regexp_table, internal/stdtest corpus regexp, std/native/regexp_test.xo; timing row against Go: bench/results/regexp-ascii-bitmap-inline-2026-10-22.md

The compiled program keeps a bitmap of the ASCII bytes each rune instruction
accepts and its literal prefix (rebuilt on every call before); the backtracker
appends ALT and capture-restore jobs without a push call and checks the visited
bit inline; the Pike queue's membership test is inline in `add`. `xo bench
--ab` instructions: match 0.567x, find_all 0.807x, replace 0.849x, captures
0.694x (match 1.87x to 1.06x Go's instructions, captures 0.84x Go); output
unchanged.

## 2026-10-22: perf: a first byte filter and one Int per backtrack job

- Kind: perf
- Commit: efc7374be
- Found by: bench/results/regexp-time-csv-vs-go-2026-10-21.md, re-measured in bench/results/regexp-first-byte-2026-10-22.md
- Go reference: regexp/backtrack.go (bitState jobs); the first byte filter is Xo's own (Go's prefix scan only covers literal prefixes)
- Test: internal/llvm/testdata/golden/regexp_table (extended: folds to ASCII, empty matches, assertions), internal/stdtest corpus regexp

The compiled program records the ASCII bytes a match can start with (when no
match is empty); both matchers skip start positions at other ASCII bytes
(non-ASCII bytes are always tried). The backtracker's three job lists are one
list of packed Ints. `xo bench --ab`: match wall 0.757x, find_all 0.911x,
captures 0.636x; replace is flat (+0.9% instructions, wall within noise).

## 2026-10-21: perf: patterns anchored at the start try one position

- Kind: perf
- Commit: (filled in after the push)
- Found by: bench/results/regexp-time-csv-vs-go-2026-10-21.md
- Go reference: regexp/backtrack.go startCond (go1.26.1)
- Test: internal/stdtest/testdata/corpus/regexp (go, arm64, LLVM)

A pattern starting with `^` (without the multiline flag) is tried at position 0
only. Anchored short-text matching is 1.35 times fewer instructions.

## 2026-10-21: perf: literal-prefix scan and the bit-state backtracker

- Kind: perf
- Commit: (filled in after the push)
- Found by: bench/results/regexp-time-csv-vs-go-2026-10-21.md
- Go reference: regexp/backtrack.go, Prog.Prefix (go1.26.1)
- Test: internal/stdtest/testdata/corpus/regexp (go, arm64, LLVM)

Texts shorter than 262,144 divided by the program's length (programs up to 500
instructions) are searched by backtracking with a visited bit per state, as
Go does; a literal prefix of the pattern is searched for when no thread is
alive. `is_match` on short strings is 2.1 times faster than before the
afternoon's work in total (29,759 M to 8,186 M instructions; Go 3,943 M).
Results are the same on the corpus.

## 2026-10-21: test: a Go-generated corpus for regexp

- Kind: test
- Commit: (filled in after the push)
- Found by: the lead's plan for the regexp fast paths (Go's order, each proved by a corpus)
- Go reference: regexp (go1.26.1)
- Test: internal/stdtest/testdata/corpus/regexp (go, arm64, LLVM); scripts/stdcorpus regexp

260 patterns (curated: anchors, classes, repeats, lazy forms, alternation,
groups, flags, folding, empty matches, bad syntax; and seeded random ones)
against 40 texts: whether the pattern compiles, find_index, find_all,
captures, replace_all, replace_all_literal, and split, equal to Go's. It
passes on the current engine on all three backends.

## 2026-10-21: perf: the Pike VM queues are flat and preallocated

- Kind: perf
- Commit: (filled in after the push)
- Found by: XO_PROF=cpu (bench/results/regexp-time-csv-vs-go-2026-10-21.md)
- Go reference: regexp/exec.go queue (sparse set with a dense entry array)
- Test: std module tests native/regexp on arm64 and LLVM

Per match the queues and thread captures are allocated once, not per input
position. match 1.7 times faster, find_all and replace_all 1.9, captures 1.7
(instructions); results are the same.

## 2026-10-21: port: every Unicode class natively

- Kind: port
- Commit: 9212b69b
- Found by: the std coverage table (decision 0276)
- Go reference: regexp/syntax unicodeTable, unicode.Categories, Scripts, FoldCategory, FoldScript, CategoryAliases (go1.26.1, Unicode 15.0.0)
- Test: std/native/regexp_test.xo (1,092 cases: `\p{NAME}`, `\P{NAME}`, and `(?i)[\p{NAME}]` for every category, script, and alias, on the runes at the edges of the class's ranges, against Go's ReplaceAllString), TestUnicodeTables

Native builds had only `\pL`, `\p{Nd}`, `\p{Any}`, and `\p{ASCII}`; any
other class Go knows (`\p{Greek}`, `\pN`, `\p{Lu}`) was an error. They now
have all of them, generated from Go's tables (std/native/llrt/unicode_classes.xo,
about 64 KB more in a program that uses regexp). As in Go, a script
name with an underscore (`\p{Old_Italic}`) is an invalid class: Go's
lookup canonicalizes it to `Olditalic`, which no table has.

## 2026-10-21: test: Go's RE2 search tests

- Kind: test
- Commit: b2ef88de
- Found by: differential test against Go
- Go reference: regexp/testdata/re2-search.txt, regexp Compile, FindStringSubmatchIndex (go1.26.1)
- Test: std/native/regexp_test.xo (1,486 pattern and text pairs: compile errors, the match, every capture)

No difference found: the native engine compiles, rejects, and matches as
Go's regexp on every pair, except patterns with a Unicode class native
builds did not have yet (`\p{Greek}`, decision 0172), which the test
counted apart until the entry above.
