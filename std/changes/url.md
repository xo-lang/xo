## 2026-12-06: test: the URL value tables (stringURLTests, TestURLRedacted, requritests) (task #1644)

- Kind: test (task #1644)
- Go reference: internal/goref/neturl kinds string, redacted and requ build Go's url.URL from the table's own fields (Scheme, Opaque, User or UserPassword, Host, Path, RawPath, RawQuery, ForceQuery, Fragment, RawFragment, OmitHost) and answer URL.String, URL.Redacted and URL.RequestURI; for every row the reference must agree with the table's want at generation
- Rows: 4 stringURLTests (a path without a leading slash, a relative first segment carrying a colon, a scheme and host), 4 TestURLRedacted (a password shown as xxxxx, an empty password, an empty username, none) and 12 requritests (an empty path as "/", a RawPath that wins, an opaque URL, a query); the corpus's u_from builds std's Url from the same fields
- Test: internal/stdtest/testdata/corpus/urlgotests, 10 passed on arm64 and LLVM; rewriting one redacted answer fails the corpus (with --count=1: the corpus cache does not notice testdata edits)
- gotestparity: TestURLString, TestURLRedacted and TestRequestURI join net/url's cited tests (attributed to std/http)
- Shipped in: not yet released


# std/url changes

## 2026-12-08: test: four rows, three cites (task #1781)

- Kind: test
- Commit: this commit
- Ported: TestQueryValues, TestParseFailure, TestNilUser and
  TestInvalidUserPassword.
- Cited: TestParseQueryLimits (parse_query has no limit and no GODEBUG
  switch), TestURLErrorImplementsNetError (UrlErr has display only) and
  TestParseStrictIpv6 (GODEBUG's lenient mode; std parses strictly).
- Result: gotestparity -module url reports 21 of 21 named (was 14 of
  21); the module's tests pass.

## 2026-12-06: test: Go's net/url exported-API tables as a corpus

- Kind: test
- Commit: this commit
- Found by: task #1644 (the tables ran through the stdproven gotests harness but no `// go:` citation made gotestparity count them)
- Go reference: net/url url_test.go urltests, TestParseErrors.tests, parseRequestURLTests, unescapeTests, queryEscapeTests, pathEscapeTests, resolveReferenceTests, parseTests, TestURLHostnameAndPort.tests, encodeQueryTests and TestJoinPath (go1.26.11)
- Test: internal/stdtest/testdata/corpus/urlgotests "go's net/url parse tables answer as go does" and its eight siblings, run by TestStdCorpora on arm64 and LLVM
- Shipped in: not yet released

scripts/urlgotests reads the Go tables and asks internal/goref/neturl for
each answer (new kinds parse, request, resolve, escape, unescape, query,
hostport, encode and join), so the 276 case corpus compares std/url with
Go rather than with transcribed expectations: 61 Parse and ParseError
rows (the parsed URL's String or Go's *url.Error text), 43 ParseRequestURI
rows, 14 unescape rows (query, and path for the plus inputs), 12 escape
rows, 93 ResolveReference pairs, 17 ParseQuery rows, the 6 Hostname/Port
rows (the Host field, as Go's test builds it), the EncodeQuery values and
24 JoinPath rows. The header lists what is skipped and why: stringURLTests
and requritests build URL values directly rather than from text (the parse
rows cover the round trip), TestURLRedacted is std's own tests, and the
rest are internals. gotestparity attributes net/url's tests to std/http
(map.txt's url.* keys), so its row goes from 12 to 22 named tests with
these citations.

## 2026-11-24: fix: a `..` before an empty path element leaves one leading slash (b90)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b90 (task #871)
- Go reference: go1.26.8 net/url resolvePath (first = len(dst) == 1 after a `..`)
- Test: std/url module test "a `..` before an empty element leaves one leading slash, as go1.26.8 does (b90)", failing before
- Shipped in: not yet released

`parse_ref` and `resolve_reference` with base `https://app.example/a/b`
and reference `..//evil.example/x` gave the path `//evil.example/x`, which
reads as a protocol relative host; Go gives `/evil.example/x`, and so does
Xo now.

## 2026-11-15: perf: display joins fewer pieces; first_escape eight bytes a step

- Kind: perf
- Commit: this push
- Found by: the decision 0616 perf kind after 6f65d0d73: urltype string 1.197 of Go
- Go reference: net/url URL.String, shouldEscape
- Change: display writes the scheme's colon and the slashes as one piece (`://`), and a URL without a user has no userinfo pieces, where each empty piece was a copy call; first_escape (native) tests eight bytes a step against the modes table before its byte loop
- Measured: linux/arm64 host 1, --ab against the parent, n=3: urltype string 0.856 (14.8 to 12.66 ms, better), urltype parse 0.953 (better), url escape 1.023 (0.99 to 1.048, within noise)
- Test: internal/stdtest TestStdModules for url and its users, the url goldens on arm64 and llvm (gate), corpora urlfuzz, urltypefuzz and httpurl
- Affected: every backend (display is Xo; first_escape native only)
- Shipped in: not yet released

## 2026-11-15: perf: escape and the encoding checks find their first byte in native code; parse's control byte check a word at a time

- Kind: perf
- Commit: this push
- Found by: the decision 0616 perf kind on linux/arm64 host 1 at source 22ca5e53: urltype parse 1.129, string 1.226 of Go
- Go reference: net/url shouldEscape, escape, validEncoded, stringContainsCTLByte
- Change: escape_in finds the first byte to escape (first_escape, native: a table load a byte with no bounds check) and escapes from it in one counted pass into a buffer of the exact size (escape_from: the kept runs copied whole, each `%XX` from a table), where it appended run by run to a growing Str; valid_encoded is the same scan with a bit of its own in the modes table (M_VALID) where it walked a byte at a time; parse's control byte check is llrt scan.ctl_at, eight bytes a step; display writes a password's `:` as a piece of its own
- Measured: linux/arm64 host 1, --ab against the parent (with the prelude's rfind, n=3): urltype parse 0.859 (33.8 to 29.0 ms), url escape 0.837 (12.5 to 10.5 ms); urltype string 1.045 (0.938 to 1.088), resolve 1.012, url query 1.010, encode 0.959 within noise; url unescape 1.079 (1.007 to 1.081), which this change does not touch (code layout). Against Go after this push (stdproven perf, twincheck -time 9): escape 0.918, unescape 0.908, query 0.918, encode 0.778, urltype parse 0.982, resolve 1.006, string 1.197 (still over 1.05)
- Test: internal/stdtest TestStdModules for url and every module that uses it (the gate's stdmods step, arm64), the std tests on wasm; the decision 0616 fuzz, stress and race kinds rerun at this source
- Affected: every backend (the Go backend's first_escape, escape_from and has_ctl are in std/rt/url.go)
- Shipped in: not yet released

## 2026-11-14: fix: a bracketed host byte from 0x80 is refused as Go refuses it; resolve and join in a byte an element

- Kind: fix
- Commit: this push
- Found by: TestUrlTypeFuzz seed 11 (an error text that differed from Go's), then reading parse_host; resolve_path's memory by the review's second reader
- Go reference: net/url parseHost, resolvePath (go1.26.11), path.Clean
- Change: parse_host decodes a bracketed host's part before the zone as bytes; when they are not UTF-8 it refuses the URL with Go's ParseAddr text, where it turned them into `%XX` text first, which netip then read as a zone (`http://[::1%80]/` parsed as ::1 in zone 80; Go refuses it). resolve_path and clean_path (join_path's) find each element's fate in one backward pass, a byte an element, and write the kept ones once, where resolve_path kept three Ints an element in a list sized from the whole input (about 12 bytes a byte, 24 for a path of slashes) and clean_path a Str an element
- Measured: Mac, 16 MB references: a path of slashes resolves in 76 ms at 70 MB maximum resident (the input itself is 16 MB, the full path and the result 32 MB more), dot segments in 39 ms at 46 MB; urltype resolve 0.91 of Go
- Test: std/url_test.xo "parse refuses the hosts Go refuses, with Go's texts" (12 hosts and a port, Go's answers) and "resolve_reference and join_path stay linear on long dot segments"; TestUrlTypeFuzz seeds 11, 12 and 13 at 20,000 cases; xo test --std-module=url on native and llvm (600); corpora urlfuzz, urltypefuzz and httpurl on go, arm64 and llvm
- Affected: every backend, the URL type only (e2feedd59, not released)
- Shipped in: not yet released

## 2026-11-14: perf: the URL type's display, escape and resolve_reference

- Kind: perf
- Commit: this push
- Found by: the decision 0616 perf kind on linux/arm64 host 1 at e2feedd59: parse 1.157, string 1.325, resolve 1.215 of Go, and escape 1.167 (bench/perf/url's main had grown the URL type's workloads, slowing its old ones)
- Go reference: net/url URL.String, escape, resolvePath, ResolveReference
- Change: the URL type's workloads move to bench/perf/urltype, so bench/perf/url is as it was; escape_in appends the runs it keeps and each `%XX` to one Str (no UTF-8 check of its result); resolve_path keeps each element as offsets in a list sized up front and writes them as slices; resolve_reference builds each result directly; display is one interpolation (presized by the compiler since the commit before)
- Measured: Mac, scripts/twincheck -time 9, Xo / Go: urltype parse 0.99, string 1.04, resolve 0.83; url escape 1.06, unescape 0.87, query 0.84, encode 0.69 (noisy; the Proven perf kind runs on host 1 after this push)
- Test: xo test --std-module=url (598); the urlfuzz and urltypefuzz corpora; twincheck output identical
- Affected: every backend
- Shipped in: not yet released

## 2026-11-14: fix: a path or fragment whose decoded bytes are not UTF-8 displays as Go's

- Kind: fix
- Commit: this push
- Found by: internal/stdtest/urltypefuzz_test.go (new, decision 0616's fuzz kind for the URL type): `http://example.com/%ff#f` through parse_request_uri displayed `%25FF%23f` where Go writes `%FF%23f`
- Go reference: net/url setPath, EscapedPath, setFragment, EscapedFragment
- Change: set_path and set_fragment keep the decoded bytes' escaped form in raw_path and raw_fragment when those bytes are not UTF-8 (the text as written when it is a valid encoding, else Go's escape of the bytes), so display, request_uri, resolve_reference and join_path write Go's text; the path itself still holds each invalid byte as its `%XX` escape (spec std 20.1)
- Measured: no change to the common path (no escapes)
- Test: TestUrlTypeFuzz (seed 7, 20,000 cases, arm64 and llvm) and its seed 1 corpus urltypefuzz on go, arm64 and llvm; xo test --std-module=url
- Affected: every backend, e2feedd59 only (the URL type's first push)
- Shipped in: not yet released

## 2026-11-14: feature: the URL type (Go's url.URL)

- Kind: feature
- Commit: this push
- Found by: the decision 0616 features axis (lead, 2026-11-14): std/url's net/url row was partial, with no URL type
- Go reference: net/url URL, Userinfo, Parse, ParseRequestURI, String, Redacted, ResolveReference, Query, RequestURI, Hostname, Port, JoinPath, and the escape modes of encoding_table.go (go1.26)
- Change: `Url`, `Userinfo` and `UrlErr`, with `parse`, `parse_request_uri` and `join_path` and the methods above (decision 0642), ported from url.go: Go's results and error texts, urlstrictcolons at its 1.26 default, decoded bytes that are not UTF-8 kept as their `%XX` escapes. Fast paths Go's String and setPath do not need: one buffer sized up front for display, a path with nothing to escape set without decoding, raw_path compared with path as it decodes, and resolve_reference's dot segments kept in a list and written once
- Measured: bench/perf/url gains parse, string and resolve workloads against Go's twin (scripts/twincheck -time 7 on the Mac, Xo / Go: parse 0.966, string 1.029, resolve 1.075 to 1.125 across runs; output identical); the Proven perf kind runs on linux/arm64 host 1 after this push
- Test: 529 cases from Go's url_test.go tables with Go's answers (scripts/genurltest) in url_test.xo, xo test --std-module=url on native and llvm; the Go backend's generated file builds (stdsync), and a probe of parse, display, resolve and join_path prints the same on arm64, the Go backend and Go
- Affected: every backend
- Shipped in: not yet released

## 2026-11-14: perf: parse_query finds each pair in one pass and unescapes only parts with an escape; encode sorts key indexes

- Kind: perf
- Commit: this push
- Found by: the decision 0616 std/url perf round (Xo Lang 3; XO_PROF on bench/perf/url query: the split list and a second unescape scan of every key and value)
- Go reference: net/url parseQuery (strings.Cut per pair, QueryUnescape per part) and Values.Encode (sorted keys)
- Change: parse_query counts the `&` separators and finds a `;` in one byte pass (the 10,000 parameter check first, GO-2026-4341), then walks the pairs with their first `=` in a second, with no list of parts, and calls the unescape only for a key or value with a `%` or `+`; encode of up to 16 keys orders key indexes by an insertion sort, reading each key's values at its index
- Measured: bench/perf/url on linux/arm64 host 1, --ab against 9799b18d0, 6 rounds each: query 0.81 (0.798 to 0.834), encode 0.729 (0.708 to 0.752); output unchanged
- Test: xo test --std-module=url on native and llvm; TestUrlFuzz (seed 2, arm64 and llvm) and TestUrlFuzzCorpusCurrent
- Affected: every backend
- Shipped in: not yet released

## 2026-11-14: perf, security: Values is an insertion-ordered Map of each key's values

- Kind: perf, security
- Commit: this push
- Found by: the decision 0616 std/url review (Xo Lang 3): get, all, has, add, set and remove scanned a key list, and add and parse_query copied a key's values to add one, so a handler reading every key of a query a peer fills with up to 10,000 parameters, or one key's 10,000 values, did quadratic work
- Go reference: net/url Values is a map[string][]string
- Form: up to 16 keys the key and value lists (bench/perf/url encode: a Map for a few keys was 1.083 of them on host 1), past 16 the Map
- Measured (Mac, native, 9,999 parameters): get of every key 65 ms to 0.15 ms (Go 0.17 ms); add of every key 78 ms to 0.56 ms (Go 4.5 ms); 9,999 values of one key parsed and added 189 ms to 0.54 ms; remove of every key 15 ms to 0.15 ms; parse_query and encode of distinct keys unchanged
- Test: std/url_test.xo "Values finds keys through add, set, remove and parse_query, in first-appearance order" and "many values of one key, parsed and added"; goldens http_form, http_tls, parse_edge_formats, url_basic, views_parsers on arm64, llvm and go; TestStdCorpora url and urlfuzz
- Affected: every backend; bounded by parse_query's 10,000 parameter limit (GO-2026-4341), so a cost per request, not unbounded
- Shipped in: not yet released

## 2026-11-13: fix: such an escape before a %25 zone fails with Go's ParseAddr error too

- Kind: fix
- Commit: this push
- Found by: the std/http 1M-case fuzz (decision 0616, TestHttpUrlFuzz seed 38 against go1.26.11)
- Go reference: net/url url.go parseHost unescapes the address before %25 and the zone after it, and netip.ParseAddr quotes both, taking "(at ...)" from the address alone
- Test: internal/stdtest/httpurlfuzz_test.go regressions `HTTP://[%e80::1%25eth0]/...`, `http://[fe80::%e9%25en%2525]/`, `http://[%c3%a9::1%25x]/`
- Shipped in: not yet released

## 2026-11-13: fix: an escape of a byte from 0x80 in an IP literal fails as Go's ParseAddr of that byte

- Kind: fix
- Commit: this push
- Found by: the std/http long fuzz (decision 0616, TestHttpUrlFuzz seed 11 against go1.26.11)
- Go reference: net/url url.go parseHost: the bracketed host is unescaped, and only %25 starts a zone, so `[fe80::1%A5eth0]` gives netip.ParseAddr("fe80::1\xa5eth0"), which fails
- Test: internal/stdtest/httpurlfuzz_test.go regressions `https://[fe80::1%A5eth0]/...`, `http://[%C3%A9::1]/`, `http://[::1%A5]/`
- Affected: native and LLVM backends; such a byte stayed escaped (decision 0259: not UTF-8), and netip read `%A5eth0` as a zone, so the URL parsed
- Shipped in: not yet released

## 2026-11-13: fix: a host's port starts at the last colon for every scheme but http and https, as Go 1.26.11

- Kind: fix
- Commit: this push
- Found by: the std/http long fuzz (decision 0616, TestHttpUrlFuzz seed 2 against go1.26.11)
- Go reference: net/url url.go parseHost (go.dev/issue/75223 and 78077): strict colon checking for http and https only; any other scheme takes the last colon as the start of the port, so comma-separated database host lists parse
- Test: internal/stdtest/httpurlfuzz_test.go regressions `a://h:8:/π#` (a host with an empty port) and `ftp://#fe80::1%25eth0]/π?a=%zz` (invalid port ":1%25eth0]")
- Affected: native and LLVM backends; before, only postgres and postgresql took the last colon (Go 1.26's rule), so `a://h:8:/` failed with invalid port ":8:"
- Shipped in: not yet released

## 2026-11-13: security: parse_query counts its separators before it splits

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2026-4341 (CVE-2025-61726)
- Go reference: net/url url.go parseQuery (the limit checked on a count of separators before any parameter is made), fixed in go1.25.6
- Test: std/url_test.xo "parse_query counts the separators before it splits"
- Affected: every release up to 0.50.1, all backends (the Go backend runs the generated port of parse_query, std/rt/std_gen_url.go, so Request.form there split first too; the regeneration fixes it)
- Shipped in: not yet released

`parse_query` split the whole text on `&` before it checked the 10,000 parameter limit, so a long query or form body (`Request.form`, up to the server's 64 MiB body limit) made one list entry per separator first, costing far more memory than its bytes (a denial of service class). The separators are now counted first and the limit fails before any part is made.

- Remote trigger: any client of a handler that calls `Request.form()` or `url.parse_query` on request data.

## 2026-11-11: internal: merged, escape's fast path in std/native/url_native.xo

- Kind: internal
- Commit: this push
- Found by: decisions 0588 and 0597 part 2
- Go reference: net/url url.go (go1.26.1)
- Test: `xo test --std-module=url` (native, LLVM); the url, httpurl, multipart and mime corpora on go, arm64, llvm; goldens url_basic, http_*, multipart*
- Timing: none (the code is the same); the portable escape measured 1.075 (BytesBuilder) and 1.041 (one write_be per escape) of this on host 1 and was not taken
- Shipped in: not yet released

std/url.xo holds the module and its tests (std/url_test.xo); escape is declared there with its body in std/native/url_native.xo (Go's PathEscape and QueryEscape on the Go backend). The Go backend now runs the port's parse_query and Values (generated into std/rt), where it ran net/url. std/native/url.xo is removed. Output unchanged.

## 2026-11-04: fix: url parsing keeps the path as written for the client's request target

- Kind: fix
- Commit: this push
- Found by: aws-19 (2026-11-04), see std/changes/http.md
- Go reference: net/url URL.setPath, RawPath
- Test: golden http_raw_path
- Timing: none
- Shipped in: not yet released

llrt/neturl's Url carries the path text before unescaping (`rawtext`);
http.new_request keeps it as Go's RawPath when it differs from the
default escaping of the decoded path. `url.parse` and `url.Url` are
unchanged.

## 2026-11-04: perf: escape, parse_query and Values.encode

- Kind: perf
- Commit: this push
- Found by: the new bench/perf/url twin (escape 1.55, parse_query 1.50, encode 1.21 of Go's net/url wall)
- Go reference: net/url escape (a shouldEscape table, one exact size buffer), ParseQuery
- Test: the url and httpurl corpora (arm64, LLVM, Go backend), `xo test --std-module=native/url`, twincheck bench/perf/url
- Timing: host 1 A/B against the parent: escape 0.695 (0.672-0.731), parse_query 0.788 (0.771-0.808), encode 0.894 (0.843-0.922), n=6 each
- Shipped in: not yet released

`query_escape` and `path_escape` classify bytes through a 256 byte table and write the result into an exact size buffer with `mem_copy` runs for the kept bytes. `parse_query` splits the query once and tests for `;` on the whole text. `Values.encode` sorts key indexes and reads each key's values by index. Results are unchanged.

## 2026-10-23: fix: a postgres URL keeps its comma-separated host list, as Go 1.26's parseHost

- Kind: fix
- Commit: this commit
- Found by: differential test against Go (internal/stdtest/testdata/corpus/httpurl, Go's url_test.go inputs)
- Go reference: net/url url.go parseHost, url_test.go urltests (go1.26.1, go.dev/issue/75223, 75859)
- Test: internal/stdtest/testdata/corpus/httpurl (TestStdCorpora, arm64 and LLVM)

`postgres://host1:1,host2:2,host3:3` failed with `invalid port ":1,host2:2,host3:3"
after host`. Go 1.26 keeps strict colon checking except for the postgres and
postgresql schemes, where the last colon starts the port. neturl.parse_host
now takes that case.

## 2026-10-22: perf: parse_query copies its keys and values of a long query

- Kind: perf
- Commit: 4438a0bf0
- Found by: memory probe (300 queries of 1 MiB, one kept key: 318 MB retained)
- Go reference: net/url url.go parseQuery (go1.26.1)
- Test: internal/llvm/testdata/golden/views_parsers (arm64, LLVM, go)

Slices are views (decision 0330), so a kept key or value of a long query
held all of it. Over 4 KiB each key and value is copied: 318 MB to 6 MB in
the probe; a shorter query keeps slices (bench/results/views-parsers-clone-2026-10-22.md).
## 2026-10-21: fix: unescape errors and parse_query's semicolon error as Go's

- Kind: fix
- Commit: 60c8372e
- Found by: differential test against Go (scripts/stdcorpus url: 1,500 escape texts, 1,200 queries)
- Go reference: net/url url.go EscapeError.Error, parseQuery (go1.26.1)
- Test: internal/stdtest/testdata/corpus/url

Natively, an escape cut inside a rune was quoted with `%XX` in the error
(`invalid URL escape "%#%C3"`); Go's strconv.Quote writes `"%#\xc3"`.
parse_query returned the first escape error even when a later pair held a
semicolon. Go reports `invalid semicolon separator in query` then,
because that error replaces any earlier one.

## 2026-10-20: port: std/url, Go's query and path escaping and url.Values

- Kind: port
- Commit: 3c9839e6
- Found by: survey
- Go reference: net/url/url.go (go1.26.1)
- Test: std/native/url_test.xo (Go's url_test.go tables); internal/llvm/testdata/golden/url_basic

New module: `query_escape`, `query_unescape`, `path_escape`,
`path_unescape`, and `Values` with `parse_query` and `encode`, with Go's
results and error texts on every backend. Bytes that decode to invalid
UTF-8 stay escaped, so the results are valid `Str`.
