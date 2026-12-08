# std/htmlparse changes

## 2026-12-08: test: remaining tests ported or cited (task #1781)

- Kind: test
- Commit: this commit
- Why: the 7 tests are cited: the Node tests build *Node pointer trees by hand, parse_fragment takes explicit strings (no nil context), and the tokenizer rows live in std/htmltok.
- Result: gotestparity -module htmlparse reports all named; the module tests pass (xo symbols in notes/ds-1/1781-mail-html-split.md).

## 2026-12-04: test: a Go reference property for parsing and rendering

- Kind: test
- Commit: this commit
- Found by: task #1422 (a Go reference property for std/htmlparse against golang.org/x/net/html)
- Go reference: golang.org/x/net v0.62.0 html.Parse, ParseFragment and Render, with the oracle's (scripts/stdcorpus/htmlparseoracle) html5lib dump and scripting flag
- Test: std/htmlparse_test.xo, 27 tests: one reference property; `xo test --std-module=htmlparse` 27 passed; `xo test --std-module=htmlparse --fuzz --ref` 5000 cases on each of seeds 1 to 4 pass
- Shipped in: not yet released

internal/goref/htmlparse parses a generated document (misnested and
unclosed tags, tables and foster parenting, svg and math elements,
comments, doctype, entities), or an HTML fragment in a chosen context,
and compares std/htmlparse's tree dump, or its render of the document,
with x/net/html's. Fragments in svg and math contexts are left out:
x/net/html v0.62.0 recovers an internal nil pointer dereference there and
returns it as an error (ParseFragment with the context node template in
the svg namespace and the text "<html>" six times panics in
(*parser).parseCurrentToken, parse.go:2228, its inlined foreign-content
path; the package's recover in parse.go:2240 turns it into the error
"runtime error: invalid memory address or nil pointer dereference"),
while std/htmlparse parses a tree, and a generated case cannot know to
skip what would only compare a bug. The reproduction is in
~/xo-lead/notes/ds-1/htmlparse-xnet-panic.md. No std/htmlparse behavior
changed.

## 2026-12-03: test: render_test.go and parse_test.go cases not in the corpus (task #1307)

- Kind: test
- Commit: this push
- Found by: task #1307 (DeepSeek trial, owner 2026-12-03)
- Go reference: golang.org/x/net/html v0.62.0 render_test.go and parse_test.go (BSD-3-Clause, Copyright 2010 The Go Authors)
- Test: std/htmlparse module tests: TestRenderTextNodes (8 raw text elements in html, svg and math), TestRenderFosteredForeignContent (3), TestSearchTagClosesP, TestParseFragmentForeignContentTemplates (3), TestIssue70179, TestDepthLimit (4) and TestTextNodeCoalescing (2)
- Shipped in: not yet released

No behavior change.

## 2026-11-20: fix: a fragment in svg or math after </html> ends with Go's error, not a hang

- Kind: fix
- Commit: this push
- Found by: the owner's v0.51.1 evaluation, b49 (task #240)
- Go reference: golang.org/x/net v0.62.0 html/parse.go (insertionModeStack.pop, nodeStack.top; parse's recover)
- Test: std/htmlparse_test.xo "a fragment in svg or math after </html> ends with Go's error"
- Timing: none

`parse_fragment` in an svg or math context closes its html root at
`</html>`. A template end tag after that pops an empty template stack,
and text reads an empty open stack. Go panics in both places and its
parse recovers the panic into the returned error. The port instead
looped on the same token (`</html><template><d></template><r>`) or
returned an empty tree (`</html>x`). Both now return Go's errors:
`runtime error: index out of range [-1]` and `runtime error: invalid
memory address or nil pointer dereference`.

## 2026-11-16: feature: Go's tree editing and walking (node.go, iter.go)

- Kind: feature
- Commit: this push
- Found by: task #89 (features Proven): x/net/html pinned in stdaudit, its Node.InsertBefore, AppendChild, RemoveChild, Ancestors, ChildNodes, Descendants and NodeType.String were missing
- Go reference: golang.org/x/net v0.62.0 html/node.go and iter.go
- Test: std/htmlparse_test.xo: Go's iter_test.go (ChildNodes, Descendants, Ancestors of chains to 10,000) and an edit sequence whose renders are x/net's
- Timing: none

`Tree.new_node`, `insert_before`, `append_child` and `remove_child` edit
the tree by node index with Go's rules and panic texts (as faults);
`ancestors`, `child_nodes` and `descendants` return node indexes in Go's
order; `NodeType.display()` is Go's String. spec/std.md gains section 88
for the module.

## 2026-11-11: refactor: std/htmlparse is one file (decisions 0588, 0597)

- Kind: refactor
- Commit: this push
- Found by: decision 0597 (std/native/htmlparse.xo imports nothing native)
- Go reference: none (no behavior change)
- Test: TestStdCorpora htmlparse on go, arm64, llvm; xo test --std-module=htmlparse (14 passed) on arm64 and llvm
- Shipped in: not yet released

std/native/htmlparse.xo moved into std/htmlparse.xo, its tests into
std/htmlparse_test.xo. The Go backend compiles it from that source; the
Go twin of its error displays (std/rt/htmlparse.go) is gone.

## 2026-11-08: perf: a node's namespace is tested empty by its length

- Kind: perf
- Commit: this push
- Found by: profile of `parse` on host 1 (XO_PROF=cpu, 5 kHz): obj.str_eq 4.6% of samples across 11 callers, 3 of 11 ms from `run`'s `namespace != ""`
- Go reference: golang.org/x/net v0.62.0 html (parse.go)
- Test: internal/stdtest/testdata/corpus/htmlparse unchanged on arm64, LLVM and the Go backend
- Timing: host 1 (linux/arm64) A/B against the parent, bench/perf/htmlparse `parse`: 0.989 (0.981 to 0.994, n=6; 247.2 to 244.4 ms)
- Shipped in: not yet released

The 17 `namespace == ""` and `!= ""` tests (every element visit in `run`, the scope walk and the adoption agency) compare lengths
instead of calling the string compare. Measured and not done: integer atoms for tags would save at most the remaining str_eq (about 3.5%, spread over
11 callers, none above 1.3%); a per-node flag needs a field on the public `Node`.

## 2026-11-08: perf: Parse follows the tokenizer's speedup

- Kind: perf
- Commit: this push
- Found by: the lead's queue after the port (tokenizer 55% of Parse at 1.65x x/net)
- Go reference: golang.org/x/net v0.62.0 html (parse.go)
- Test: internal/stdtest/testdata/corpus/htmlparse unchanged on arm64, LLVM and the Go backend
- Timing: host 1 (linux/arm64) A/B against the push's parent, 7 rounds, bench/perf/htmlparse `parse` workload: 0.749 of the parent (0.743 to 0.752, n=6; 315.5 to 236.2 ms; x/net 209 ms in the port's run, about 1.1x Go on this host); the changes are in std/htmltok (see its log)
- Shipped in: not yet released

No change to the parser itself; the tokenizer it drives is faster (std/changes/htmltok.md).

## 2026-11-08: port: std/htmlparse, golang.org/x/net/html's tree builder and Render

- Kind: port
- Commit: this push
- Found by: the Polar Bear Blog port (its html2text port walks the tree html.Parse builds), decision 0570
- Go reference: golang.org/x/net v0.62.0 html (parse.go, node.go, const.go, foreign.go, doctype.go, render.go, escape.go)
- Test: internal/stdtest/testdata/corpus/htmlparse (1,789 cases of x/net's html5lib and Go tree-construction files, curated documents and 1,200 seeded random documents, tree dumps against Go with and without scripting and in fragment contexts, and Go's Render of every parsed document) on arm64, LLVM and the Go backend; `xo test --std-module=native/htmlparse` (Go's issue 16318, render, escape, the 512 element limit, a render and re-parse property, a seeded no-fault run)
- Timing: host 1 (linux/arm64), best of 7, Xo against x/net v0.62.0 on a 12 KB page of posts (bench/perf/htmlparse, twincheck's programs cross built): Parse 1,000 times 344 ms against 209 ms (1.65x Go), Render 1,000 times 53 ms against 46 ms (1.15x). Profile of Parse (XO_PROF=cpu, 5 kHz, host 1) is flat: the tokenizer (std/htmltok next and token, itself 1.4x Go) is 55% of the samples, the tree builder's largest items are tag name comparisons as text where Go compares atoms (str_eq 6%), append_child 6% and run 6%; no one or two fast paths explain the gap, so none was ported. First port: Render 1.9x until the output went into one StrBuilder instead of a list of pieces; the scope functions take their tag names as strings, not lists, so no call allocates. Parallel lists for the node fields in place of an array of structs measured no faster and were dropped
- Shipped in: not yet released

`htmlparse.parse(text)`, `parse_with`, `parse_fragment`, `parse_fragment_with`, `Tree.render`, `render_node`, `dump`, `escape` (spec/std.md 75). One source (std/native/htmlparse.xo) for the native backends and, through std/go_compiled.txt, the Go backend; std/rt/htmlparse.go has the two error display methods. The tree is an arena (`Tree.nodes`, a node is its index, -1 is nil). Go's panics (a stack of open elements deeper than 512) are a `ParseErr` with Go's text.
