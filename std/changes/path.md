# std/path changes

## 2026-12-04: test: a Go-reference property for path (task #1384)

- Kind: test
- Commit: this push
- Found by: task #1384 (Go-reference properties, decision 0764 item 7)
- Go reference: Go 1.26.11's path (Clean, Join, Split, Base, Dir, Ext, IsAbs, Match)
- Test: std/path_test.xo "std/path answers as Go's path (reference internal/goref/path)": 5000 cases, seeds 1 to 4, each asking Go (internal/goref/path) about the generated paths; all pass
- Shipped in: not yet released

No behavior change. The property asks Go itself beside the file's own
model test, which stays.

## 2026-12-04: feature: split_list, to_slash, from_slash and abs (Go's filepath)

- Kind: feature
- Commit: this commit
- Found by: task #1268, the owner's gap list from #1263
- Go reference: Go 1.26 path/filepath (SplitList from path_unix.go and path_windows.go; ToSlash and FromSlash from internal/filepathlite/path.go; Abs from path_unix.go and internal/filepathlite's unixAbs; VolumeName and IsAbs from path_windows.go)
- Test: std/path_test.xo ("filepath.SplitList", "filepath.ToSlash and FromSlash", "the Windows path rules", "filepath.Abs"), the Windows rules on every host and the public functions by the target, and the corpus's Unix rows (internal/stdtest/testdata/corpus/path: SEP_CASES and ABS_CASES, from Go's filepath)
- Shipped in: not yet released

Four functions, beside the module's `/` path helpers: `split_list` splits
PATH-style text on the target's list separator (`:` elsewhere, `;` on
Windows, where a quoted span keeps its `;` and every quote is removed),
`to_slash` and `from_slash` convert between the `/` form std gives on every
OS and Windows' `\` form, and `abs(fs, p)` cleans an absolute path or joins
p with the Fs working directory, reading a Windows drive path, UNC path or
rooted `/` path as os.fs does. A Windows drive-relative path (`C:foo`) joins
the Fs working directory when it is on that drive, else that drive's root
(`C:/foo`): an Fs holds no per-drive working directory. The Windows rules are
resolved from the
build's target at compile time, as std/native's own fs helpers do.

## 2026-12-03: test: Go's path and path/filepath test tables, in the module's own tests (task #1263)

- Kind: test
- Commit: this commit
- Found by: task #1263 (test gaps against Go's own tests)
- Go reference: path/path_test.go and path/filepath/path_test.go (go1.26.11; Copyright 2009 The Go Authors, BSD-style license): cleantests, splittests, jointests, exttests, basetests, dirtests, isAbsTests, reltests and islocaltests, and path/match_test.go's matchTests, Unix rows
- Test: std/path_test.xo, 10 new tests (xo test --std-module=path: 12 passed); every case equal
- Shipped in: not yet released

No difference found. Clean is also checked to be a fixed point of itself,
as Go's TestClean does. Join ports only two element rows (Xo's join takes
two elements). Go's SplitList, FromSlash, ToSlash and Abs have no
std/path function, and the Windows volume and separator tables are Go's
other platform, so no case for them is ported.

## 2026-11-17: perf: is_match reads an ASCII byte of a class or `?` without a rune decode

- Kind: perf
- Commit: this push
- Found by: task #302, the match row of bench/perf/path at 1.070 of Go on linux/amd64
- Go reference: path.Match (go1.26.11), whose utf8.DecodeRuneInString inlines its ASCII test
- Test: internal/arm64 TestTextCost/match (1,801,812,599 instructions on the Mac before, 1,494,515,542 after, ceiling 1.6 G), std/path module tests
- Timing: bench/perf/path match on the Mac: 135 M instructions before, 125 M after (Go 119 to 127 M).

`get_esc` and `match_chunk` called `decode_rune` for every byte of a
class and every `?`; an ASCII byte is its own rune, so they take it
directly. The results are the same.

## 2026-11-17: perf: base returns a view without a count; ext reads each byte once

- Kind: perf
- Commit: this push
- Found by: task #101, the parts row of bench/perf/path over 1.05
- Go reference: path.Base and path.Ext (go1.26.11)
- Test: test/codegen/retview (a path.base call on a borrowed Str makes no RC call; it made two before), internal/stdtest/testdata/corpus/path and pathfuzz
- Timing: bench/perf/path on linux/arm64 host 1 (twincheck -time 9, Xo / Go): parts 1.136 before, 1.075 after; clean 0.949, join 1.132 and match 1.021 unchanged within noise (bonly on the Mac: 98 ms before, 70 ms after).

`path.base` of a path without a slash returned its argument itself, so
the argument was not borrowed and every call counted it up and dropped
the result (decision 0465); it returns a view of it now. `path.ext`
reads each byte once. The results are the same.

## 2026-11-16: perf: base finds the last slash first

- Kind: perf
- Commit: this push
- Found by: task #101, the parts row of bench/perf/path over 1.05
- Go reference: path.Base (strip trailing slashes, then strings.LastIndex)
- Test: internal/stdtest/testdata/corpus/path (clean, dir, base and ext are Go's: Go's basetests and seeded random paths)
- Timing: bench/perf/path parts 1.03 to 1.09 of Go before, 0.89 to 1.00 after (Mac, three runs each; host 1 row to follow)

`path.base` of a path without a trailing slash, the common case, now
takes the bytes after the last slash in one backward scan, without the
trailing slash loop first. The results are the same.

## 2026-11-15: feature: eval_symlinks (Go's filepath.EvalSymlinks)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655)
- Go reference: path/filepath symlink.go walkSymlinks (go1.26.1)
- Test: internal/stdtest/testdata/corpus/path (scripts/stdcorpus path): Go's TestEvalSymlinks tree (with issue 23444's) plus a link loop, a file and a dangling link, built on disk; 25 paths with Go's EvalSymlinks result or error kind (arm64, LLVM, Go)
- Timing: none

`path.eval_symlinks(fs, p)` resolves every symbolic link in p through
an Fs, as Go's filepath.EvalSymlinks does.

## 2026-11-15: feature: rel and is_local (Go's filepath.Rel and IsLocal)

- Kind: feature
- Commit: this push
- Found by: scripts/stdaudit gaps filepath.Rel and filepath.IsLocal (decision 0655)
- Go reference: path/filepath Rel and internal/filepathlite unixIsLocal (go1.26.11; Copyright 2009 The Go Authors, BSD-style license)
- Test: internal/stdtest corpus path "rel" and "is_local": Go's reltests and islocaltests, the join pairs, and 1,200 seeded random pairs and every corpus input against Go (go, arm64, llvm)
- Shipped in: not yet released

`path.rel(base, target)` returns None where Go's Rel errors; `path.is_local(p)` follows the Unix rules, as every Fs path uses `/` (std.md 3.1).

## 2026-11-10: internal: std/path merged with its implementation

- Kind: internal
- Commit: this push
- Found by: decisions 0588 (one file per module) and 0597 (portable intrinsics)
- Go reference: path (go1.26.1), unchanged
- Test: the path corpus on go, arm64 and llvm; `xo test --std-module=path` on native and llvm; goldens fs_glob* and path* on arm64 and Go parity
- Shipped in: not yet released

std/path.xo now holds the bodies (std/native/path.xo, std/rt/path.go and the generated Go twins are
gone); its three `rt.cast[Bytes, Str]` views stay, the one intrinsic a merged module may call
(decision 0597). No API or output change.

## 2026-11-07: perf: path cuts are views with no UTF-8 boundary check, and clean's result is not revalidated

- Kind: perf
- Commit: this push
- Found by: the Xo-vs-Go survey (bench/results/xo-vs-go-survey-2026-11-07.md: path/parts 1.33x Go)
- Go reference: path Clean, Dir, Base, Ext, Split (go1.26.1)
- Test: the path corpus on go, arm64 and llvm; `xo test --std-module=native/path`; the self build
- Timing: bench/perf/path on linux/arm64 host 1, --ab against main e705f53ad (7 rounds): parts 0.918 (0.881 to 0.952, n=6), clean 0.934 (0.922 to 0.945, n=6), join 0.942 (0.933 to 0.959, n=6)
- Shipped in: not yet released

`dir`, `base`, `ext` and `split` cut the path at `/` and `.` bytes, which are never inside a UTF-8 sequence,
so their pieces are byte views (`rt.cast[Bytes, Str]`) instead of Str slices that check both ends
(llrt_str_slice_chk was 7.5% of the parts row, as a call). `clean` builds its result from such ranges and
`/` and `.`, so it no longer revalidates it as UTF-8 (utf8_valid was 9.3%). Results unchanged.

## 2026-10-29: perf: clean writes a short kept element a byte at a time

- Kind: perf
- Commit: this commit
- Found by: Lang 3 (the std-vs-Go survey's path parts row, 1.24 times Go)
- Go reference: path/path.go Clean (lazybuf writes the result a byte at a time)
- Test: internal/stdtest/testdata/corpus/path on the Go, arm64 and LLVM backends (unchanged)
- Timing: bench/perf/path parts, quiet `xo bench --ab`, 15 rounds, A the parent's std, B this one: wall 0.944 (0.926 to 0.977), instructions 0.946; B against the Go twin 1.09 times its wall (A 1.14); a 8M-pass copy of parts: wall 0.948, instructions 0.928

`clean` copied each kept element of an unclean path with a slice and a `write` (a range check, a count and a drop, and the builder's call each); elements of up to 24 bytes are now written with the builder's inline `write_byte`, and longer ones still with one `write`. Output is unchanged.

## 2026-10-27: perf: clean keeps up to 8 elements in locals, with no list

- Kind: perf
- Commit: this commit
- Found by: path parts at 1.265x Go (measured); a dir-only twin: unclean prefixes at 1.70x Go's cycles (1.28x its instructions), the list of element offsets 21% of an unclean dir (allocation and free); a stub without clean ran parts in 0.508 of the time
- Go reference: path.Clean (lazybuf: one buffer, no list)
- Test: internal/stdtest/testdata/corpus/path (go, arm64, LLVM), the generator adding deep paths for the over-8 form (9 to 12 kept elements, `..` late and early, leading `..`); twincheck's checksums agree on clean, join, parts, match
- Timing: bench/perf/path, quiet --ab, 15 rounds, the parent's std as A: parts 0.927 (0.904 to 0.971), instructions 0.947, cycles 0.918; Xo / Go about 1.17 (estimate: 1.265 x 0.927), from 1.265

clean keeps the kept elements, each its start and end in one word, in
eight locals, and counts their bytes as they come and go, so a path of up
to 8 kept elements at a time allocates only its result; a deeper one is
cleaned by clean_list, the list form before. Three other shapes measured
no gain and were left out: the list packed one word an element (0.988),
no list at all with a backward pass marking kept elements in a bit mask
(0.982; instructions 1.042), and a StrBuilder result, which skips the
UTF-8 check of BytesBuilder's freeze().to_str() (instructions 1.066).

## 2026-10-27: perf: dir cleans its prefix without the trailing slash

- Kind: perf
- Commit: this commit
- Found by: path's parts profile (dir 70%: clean of a prefix ending in `/`, which is never clean, so every dir built its result and validated it as UTF-8)
- Go reference: path.Dir (Clean(path[:lastSlash+1]); Clean drops a trailing `/`)
- Test: internal/stdtest/testdata/corpus/path (go, arm64, LLVM), with dir's edges added to the generator (`a//b`, `//a`, `///a`, `a//`, `/a/`, `a/b//`, `/../a`, `..//a` and more); twincheck's checksums agree on clean, join, parts, match
- Timing: bench/perf/path, quiet --ab, 15 rounds: parts 0.865 of the parent's wall (0.857 to 0.889), instructions 0.844; Xo / Go about 1.38 (estimate: 1.596 x 0.865), from 1.596

dir passed `p[0..i+1]` to clean, a prefix that always ends in `/`, so
is_clean never held and every call built the cleaned text. Clean drops a
trailing `/` of anything longer than `/`, so dir now passes `p[0..i]`
(and `p[0..1]` when the only `/` leads): the same result, and an already
clean directory comes back as a view with nothing allocated. parts stays
over the 1.2x bar: what is left is the other half of dir's prefixes (those
with `.`, `..` or repeated slashes, which clean rebuilds) and the checked
Str slices of split, base and ext.

## 2026-10-27: perf: clean finds the elements once and returns a clean path as it is

- Kind: perf
- Commit: this commit
- Found by: path's parts profile (clean 54%, its byte at a time List[UInt8] buffer 22%)
- Go reference: path.Clean (its result; Go's lazybuf replaced)
- Test: internal/stdtest/testdata/corpus/path (go, arm64, LLVM); twincheck bench/perf/path agrees on clean, join, parts, match
- Timing: bench/perf/path, quiet --ab, 15 rounds: clean 0.850 of the parent's wall (instructions 0.649), 1.016 of Go's (was 1.15); join 0.981 of the parent (instructions 0.703), 1.11 of Go's; parts 1.54 of Go's, unchanged; match 0.975

A path with no empty, `.` or `..` element and no trailing `/` is returned
as it is with nothing allocated (dir's prefixes mostly are); any other is
scanned once into its kept elements, a list of start and end offsets made
at its final size (a list grown by pushes measured slower than the byte
buffer), and written an element at a time. An output as long as the input
is the input. parts stays at 1.54x Go's time: what is left is outside
clean (the slice checks of split, base and ext).

## 2026-10-26: perf: is_match walks the pattern and the name by offset; base cuts once

- Kind: perf
- Commit: this commit
- Found by: Lang 3's twin (bench/perf/path, std-go-timing-audit: match 1.70x, parts 1.54x Go's wall)
- Go reference: path/match.go (Match, scanChunk, matchChunk, getEsc) and path.Base
- Test: internal/stdtest/testdata/corpus/path (go, arm64, LLVM); twincheck bench/perf/path agrees on clean, join, parts, match
- Timing: bench/perf/path, quiet --ab, 15 rounds: match against the parent 0.623 (cycles 0.543), against Go's 0.998; parts 1.02 against the parent, 1.53 against Go's (unchanged within noise); clean 1.15, join 1.17

Go reslices the pattern and the name at every step; each Xo slice is a
view (decision 0330) but pays a range check, a count and a drop, so the
port now carries offsets (get_esc, match_chunk and scan_chunk take
and return positions) and is_match makes no copy at all. base finds its
end and start by index and cuts once, where it cut a copy per trailing
slash. parts stays over Go: its profile is clean (dir calls it), whose
copy buffer is a List[UInt8] pushed a byte at a time, and the slice checks.

## 2026-10-23: feature: split, is_abs and is_match, and a generated corpus

- Kind: feature
- Commit: this commit
- Found by: lead request; Go's path has Split, IsAbs and Match, and the module had neither the functions nor a corpus whose generator is in the repository
- Go reference: path/path.go Split and IsAbs, path/match.go Match, ErrBadPattern, scanChunk, matchChunk and getEsc (go1.26.1)
- Test: internal/stdtest/testdata/corpus/path, generated by scripts/stdcorpus/path.go (every input of the replaced std/native/path_test.xo, Go's cleantests, splittests, jointests, exttests, basetests, dirtests, isAbsTests and matchTests, and seeded random paths and patterns; TestStdCorpora arm64 and llvm, 6 tests each); internal/llvm/testdata/golden/std_path gains split, is_abs and is_match (TestGolden and TestGoldenGoParity std_path pass); std/native/path_test.xo keeps a sample for the arm64 front end cache tests; the fixed point's s2 and s3 assembly and binaries are identical

`split` is Go's, the directory up to and including the last `/` and the
file after it. `is_abs` is `p` starting with `/`. `is_match` is Go's Match,
a shell pattern match over the whole name (`*`, `?`, byte classes and `\`
escapes), ported from path/match.go; it is named `is_match` because `match`
is a keyword, and `PathErr`'s display is hand written Go in std/rt/path.go
as the Go backend's other module displays are. A malformed pattern is `PathErr`, which displays as Go's
"syntax error in pattern" with the pattern, and is reported even when the
name cannot match, as Go does.

The test moves: std/native/path_test.xo was generated by a Go program that
is not in the repository, so it could not be regenerated or checked. Its
3,549 cases (its Go table literals and 600 random paths, and 801 joins)
are kept as the corpus's inputs, so the corpus is a superset of it, and
`go run ./scripts/stdcorpus -check` now covers path.

## 2026-10-21: perf: clean's buffer is bytes, written by index

- Kind: perf
- Commit: f04d9d05
- Found by: Xo Publish's profile of the Go backend (go-backend-path-profile-2: the lazy buffer was a List[Int] grown from empty, 17%)
- Go reference: path.go lazybuf (go1.26.1)
- Test: std/native/path_test.xo; goldens std_path and std06_path

`clean`'s lazy buffer is a `List[UInt8]` made once at the input's length and
written by index, as Go's, and the bytes are compared and copied as bytes
(no widening to Int). 3,000,000 iterations of clean(join) + base + ext +
dir, median of 5 on a busy machine: the Go backend 0.97 s to 0.75 s, native
1.43 s to 1.03 s; the output is the same.

## 2026-10-21: behavior: the Go backend runs path.xo too

- Kind: behavior
- Commit: 09c320f9
- Found by: decision 0312 (std written once, the pilot)
- Go reference: path/path.go (go1.26.1), as ported in std/native/path.xo
- Test: internal/gen/testdata/golden/std06_path; internal/llvm/testdata/golden/std_path (Go parity)

The Go backend compiles std/native/path.xo instead of calling Go's path
package, so every backend runs one implementation. The results are the
same; on the Go backend a path call costs about 2.6 times Go's package.

## 2026-10-21: perf: clean is Go's algorithm natively

- Kind: perf
- Commit: 5cb4ffe1
- Found by: decision 0312's measurement, profiled by Xo Publish (clean was about 80% of a path loop, and its split-and-join algorithm, not the code generator, made most of the 4x against Go)
- Go reference: path/path.go Clean and lazybuf (go1.26.1)
- Test: std/native/path_test.xo (Go's results on path_test.go's strings and 600 random paths); internal/llvm/testdata/golden/std_path

Natively, `clean` is Go's one-pass scan into a lazy buffer. It returns
its input unchanged when nothing needs cleaning, where it used to split
the path into a list and join it again. `join` and `dir` use it, as in
Go. The results are the same.

## 2026-10-21: test: Go's path package on its test strings

- Kind: test
- Commit: 98e4292f
- Found by: the std coverage table (decision 0276: a shipped module without Go's tests)
- Go reference: path Clean, Join, Dir, Base, Ext and path/path_test.go (go1.26.1)
- Test: std/native/path_test.xo (3,549 cases: clean, dir, base, and ext of every string literal of path_test.go and 600 random paths, and 801 joins)

No difference found: the native port gives Go's result on every case.
The Go backend calls Go's path package itself.
