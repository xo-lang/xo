# std/cookiejar changes

## 2026-12-04: test: a Go reference property for set_cookies and cookies (publicsuffix.List)

- Kind: test
- Commit: this commit
- Found by: task #1367 (DeepSeek trial; `~/xo-lead/notes/xo-lang-2/goref-gaps.md` ranks 9 and 10)
- Go reference: net/http/cookiejar (go1.26.11) with golang.org/x/net v0.62.0's publicsuffix.List, the public_suffix_list.dat revision d6c92f1 std/publicsuffix carries (internal/goref/cookiejar)
- Test: std/cookiejar_test.xo "cookies answer as net/http/cookiejar over x/net's publicsuffix.List" (`xo test --fuzz --ref --cases=5000 --std-module=cookiejar`, seeds 1 to 4, no mismatch); its shrunk case `std/testdata/fuzz/cookies_answer_as_net_http_cookiejar_over_x_net_s_publicsuffix_list/87c325e8b1620db5` pins a Domain=com cookie refused for www.example.com
- Shipped in: not yet released

Each case sets up to six cookies (the corpus's hosts, paths, domains,
names, Secure, Max-Age -1, 0 and 3600, Expires 2000 or 2100) on a set URL
and asks for a query URL's cookies; `new_with(psl: true)` must answer as
Go's jar with publicsuffix.List. The first run's shrunk case showed a
Domain=com cookie sent when Go refuses it: the test was on `new()`, whose
jar has no list, not on the jar; the case is kept as its regression seed.

## 2026-12-04: fix: a cookie for an empty or dotted host is kept

- Kind: fix
- Commit: this commit
- Found by: ds-2 in task #1336 (ask #675); fixed in task #1347
- Go reference: net/http/cookiejar jar.go SetCookies and Cookies (no empty host check), jar_test.go TestIssue19384 (go1.26.1)
- Test: std/cookiejar_test.xo "as Go's net/http/cookiejar TestIssue19384: an empty or dotted host keeps its cookie"
- Shipped in: not yet released (the bug since v0.38.0)

`set_cookies` and `cookies` returned at once for a Url whose host is
empty after canonicalization ("", "."), so the cookie was dropped. Go's
jar keys it under the empty host and sends it back; so does this one now,
with and without the public suffix list.

## 2026-12-04: test: Go's net/http/cookiejar jarTest tables (basics, update/delete, the Chromium tables, domain handling, expiration)

- Kind: test
- Commit: this commit
- Found by: task #1336 (std test gaps)
- Go reference: net/http/cookiejar jar_test.go basicsTests, updateAndDeleteTests, chromiumBasicsTests, chromiumDomainTests, chromiumDeletionTests, domainHandlingTests and TestExpiration (go1.26.11)
- Test: std/cookiejar_test.xo "as Go's net/http/cookiejar TestBasics" and the six others beside it
- Shipped in: not yet released

The 76 entries of Go's jar tables run as named tests: each sets its cookies
at t0, checks the stored non-expired entries (a session cookie is kept, as
Go's), and asks each query 1001 ms later, in order. updateAndDelete,
chromiumDomain and chromiumDeletion run on one jar, the others on a fresh
one, as Go's tests do. TestIssue19384 (an empty or dotted host) is the
fix entry above (task #1347).

## 2026-12-04: test: Go's net/http/cookiejar unit tables as named tests

- Kind: test
- Commit: this commit
- Found by: task #1285 (test gaps; the corpus covers the jar through lookups but not these unit tables)
- Go reference: net/http/cookiejar jar_test.go TestHasDotSuffix, TestDefaultPath, TestDomainAndType, TestCanonicalHost, TestJarKeyNilPSL (go1.26.1)
- Test: std/cookiejar_test.xo "as Go's net/http/cookiejar ..." (five tests)
- Shipped in: not yet released

The dot suffix, default path, domain and host-only, canonical host and
no-suffix-list jar key tables are module tests now, with Go's expected
values; the public suffix cases use the real std/publicsuffix list.

## 2026-11-24: fix: an IPv6 host without a port keeps its brackets (b89)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b89 (task #871)
- Go reference: go1.26.11 net/http/cookiejar jar.go (canonicalHost, hasPort) and net/url (URL.Host keeps the brackets)
- Test: std/cookiejar_test.xo "an IPv6 host keeps its brackets without a port, as Go's URL.Host and canonicalHost (b89)", failing before; results from Go's cookiejar
- Shipped in: not yet released

http.parse_url strips an IPv6 host's brackets, so the jar keyed
http://[::1]/ and http://[::1]:8080/ as the one IP host ::1. Go strips the
brackets only with a port: "[::1]" is a host name, "[::1]:8080" the IP
::1. The jar now puts the brackets back for an IPv6 host without a port,
as spec/std.md says: the two keep their cookies apart, a Domain=::1 cookie
from http://[::1]/ is refused and Domain=[2001:db8::1] from
http://[2001:db8::1]/ is kept.

## 2026-11-24: perf: cookies() sorts indexes by numbers; the scaling guard is 15 times for 10 n

- Kind: perf
- Commit: this push
- Found by: the lead's review of task #870's guard (30 times for 10 n would pass a 1.5 power algorithm)
- Go reference: net/http/cookiejar Jar.Cookies
- Measured: Mac Studio, the least of 9 lookups: 4,000 cookies 0.44 ms, 40,000 5.6 to 6.2 ms (12.8 to 14.2 times;
  n log n is 12.8), 400,000 94 to 101 ms (15.2 to 17.0 times from 40,000). Before this change (the merge sort of
  whole entries): 25,000 4.3 ms, 800,000 437 ms; after: 3.6 ms and 233 to 257 ms
- Test: std/cookiejar_test.xo "cookies() orders a host's cookies in n log n time": 25 lookups at 40,000 cookies
  against 25 at 4,000, at most 15 times (decision 0769's bound; it was 30 times at 30,000 and 300,000)
- Shipped in: not yet released

`Jar.cookies` sorted the entries themselves with a comparison that copied two entries (seven fields with their
counts each), and wrote each sent cookie's last access with a lookup and a store. It now sorts the entries'
indexes by three numbers (the rank of the path among the distinct paths, the creation time, the sequence
number) and writes each entry back with one store. Past about 100,000 cookies the ratio for 10 n is 15 to 17:
the entries no longer fit the caches (Go's own lookups in the evaluation's figures scale 2.3 to 2.6 times a
doubling, 16 to 24 times for 10 n), which is not the sort's order.

## 2026-11-24: fix: cookies() sorts in n log n time

- Kind: fix (performance: quadratic in the cookies a host has)
- Commit: this push
- Found by: the owner's v0.55.1 evaluation (bug b88; task #870)
- Go reference: net/http/cookiejar Jar.Cookies (sort.Slice)
- Measured: one lookup with 32,000 cookies of three paths 717 ms to 5 ms on the Mac Studio (4,000: 10 ms to under 1 ms)
- Test: std/cookiejar_test.xo "cookies() orders a host's cookies in n log n time" (decision 0769's scaling guard with a
  bound of 30 times for 10 n, a sort being n log n, and the order; before, 30,000 cookies took over the 500 ms
  bound)
- Shipped in: not yet released

`Jar.cookies` ordered its result (longest path first, then the earliest set) with an insertion sort, so a host
with n cookies of differing paths cost n^2 on every request to it; a server sets as many cookies as it likes.
It is `List.sort_with` (a stable merge sort) now, with the same order.

## 2026-11-19: fix: a host that is not ASCII is keyed by its punycode, as Go's

- Kind: fix
- Commit: this push
- Found by: task #403 (gotests: Go's domainHandlingTests 3 to 6 through the jar)
- Go reference: net/http/cookiejar jar.go canonicalHost and punycode.go toASCII and encode, go1.26.11
- Test: std/cookiejar_test.xo "a cookie from an IDN host is kept under its punycode" and "a punycode Domain from an IDN host covers both spellings" (both failed before: `www.bücher.test` was ignored), punycodeTestCases' vectors
- Timing: none (ASCII hosts, the common case, take the same check as before)
- Shipped in: not yet released

## 2026-11-18: fix: a Max-Age past Int's nanoseconds wraps as Go's, with no fault

- Kind: fix
- Commit: this push
- Found by: task #352 (the cookiejar fuzz harness given the hostile dictionary's Int edges in Max-Age)
- Go reference: net/http/cookiejar jar.go newEntry (`now.Add(time.Duration(c.MaxAge) * time.Second)`), go1.26.1
- Test: internal/stdtest corpus cookiejar's "a Max-Age past Int's seconds wraps as Go's Duration does, with no fault" (faulted before; the saturation case kept no cookie before), TestCookiejarFuzz seeds 1 to 5
- Timing: none (one multiply and one add a cookie set)
- Shipped in: not yet released

`set_cookies` with a Max-Age of 9223372036854775806 faulted (`integer overflow: 9223372036854775806 * 1000000000 does not fit Int`). The seconds now become nanoseconds with wrapping arithmetic, as Go's Duration multiply, so that Max-Age is -2s and the cookie is deleted, as Go's jar does. Go's Time holds int64 seconds, so now plus any Duration is in range; a Time is int64 nanoseconds (decision 0364), so an expiry past 2262 (a Max-Age of 9e9 seconds) stops at Time's end instead of wrapping into the 1700s.

## 2026-11-12: feature: new_with, the public suffix list; a Jar is an http.CookieStore

- Kind: feature
- Commit: this push
- Found by: decision 0617 B (the owner's high group of std features, 2026-11-12)
- Go reference: net/http/cookiejar jar.go (jarKey and domainAndType with a PublicSuffixList), go1.26.1; golang.org/x/net/publicsuffix v0.60.0
- Test: internal/stdtest corpus cookiejar's STEPS_PSL (80 seeded scripts replayed on Go's jar with publicsuffix.List by scripts/stdcorpus/psloracle) and its new_with tests, on go, arm64 and llvm
- Timing: none (one table lookup a cookie set and a jar key)
- Shipped in: not yet released

`new_with(psl: Bool = true)` makes a jar that consults std/publicsuffix: a Domain attribute that is a public suffix (`co.uk`, `github.io`) is refused, or makes a host cookie when it is the host itself, and cookies are kept per registrable domain. `new()` is unchanged (no list, Go's default). `Jar` satisfies `http.CookieStore`, so `client.with_jar(cookiejar.new_with(), os.clock)` keeps a client's cookies.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: internal/stdtest corpus cookiejar on go, arm64 and llvm

std/cookiejar.xo now holds the bodies of std/native/cookiejar.xo (removed), and the Go
backend compiles them from it as its own package. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-11-03: perf: no IP parse of host names; domain maps changed in place

- Kind: perf
- Commit: this push (std/cookiejar and compiler/ssa map.xo)
- Found by: the std timing rows (std-twin-rows12: 1.54 to 1.68 of Go) and XO_PROF on linux/arm64
- Go reference: net/http/cookiejar jar.go (isIP through net.ParseIP; entries changed in place)
- Test: internal/stdtest corpus cookiejar on arm64, LLVM and Go; bench/perf/cookiejar twincheck; test/codegen/maps
- Timing: get 1.415 of Go's wall (was 1.54), both 1.476 (was 1.681), set within noise of Go on linux/arm64 (bench/results/std-twin-cookiejar-2026-11-03.md)
- Shipped in: not yet released

A host name is no longer parsed as an IP address (a byte other than a
digit or a dot, and no colon, rules it out, as Go's ParseIP fails without
an error value), and a domain's cookie map is changed through Map.update
instead of read and written back. Map.update's closure no longer keeps
the value it was given for a fault (compiler/ssa), which had made every
write to a nested map copy it (gotchas/var-closure-kept-value-copies-map.md).

## 2026-11-03: feature: std/cookiejar, a cookie jar with Go's rules

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-30 backend survey (std-coverage.md: net/http/cookiejar); decision 0475 (Accepted, owner 2026-11-03)
- Go reference: net/http/cookiejar (go1.26.1, jar.go), BSD-style license
- Test: internal/stdtest/testdata/corpus/cookiejar (100 seeded sequences of SetCookies and Cookies, 12 hosts incl. IPv6, localhost and a trailing dot, hostile Domain and Path attributes, Max-Age and Expires, Secure, compared with the real package; handwritten host/domain, Secure and path order, expiry by time, clear and handle sharing) on arm64, LLVM and the Go backend; bench/perf/cookiejar twincheck against the real package
- Timing: bench/results/std-twin-rows12-2026-11-03.md: 1.67 (set), 1.54 (get) and 1.68 (both) of Go's wall, peak memory 0.22; not Proven, profile follows

`cookiejar.new`, `Jar.set_cookies`, `Jar.cookies`, `Jar.clear` (spec/std.md 59).
