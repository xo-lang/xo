# std/httpproxy changes
## 2026-12-10: perf: proxy_func counts up only the setting it returns (task #1937)

- Kind: perf
- Commit: this push
- Found by: task #1936 (xo-lang-2's amd64 perf row: route 1.43 of Go), task #1937
- Go reference: x/net's Config.ProxyFunc, unchanged answers (the Go reference property and the module's tests)
- Test: std/httpproxy_test.xo (proxy_for and proxy_func answers unchanged); bench/perf/rcpart stroptret7 guards the compiler rule not taken
- Timing: bench/perf/httpproxy_rules route, xo bench --ab on host 1 (linux/arm64) against 8d69c51ce5: wall 0.587 (0.578 to 0.602), rss the same

Rules.proxy_for returns one of Rules' two proxy settings, so the
compiler took its receiver owned (decision 0612 borrows a partly
consumed struct only from 8 heap leaves; Rules has 7): proxy_func's
closure counted up all 7 heap leaves of its captured Rules per request
and proxy_for dropped them. A new Rules.route answers which way a URL
goes (direct, the HTTP or the HTTPS setting, or the CGI refusal) without
giving away a field, so it borrows Rules; the closure and proxy_for read
the setting it names, a request counting up that setting alone.

## 2026-12-05: test: the corpus fuzz harness retired (task #1505)

- Kind: test (decision 0764 stage F)
- Commit: this push
- Found by: task #1505 (the httpproxy fuzz harness, retired)
- Go reference: the property above (x/net v0.62.0's Config.ProxyFunc, internal/goref/httpproxy)
- Test: the property above passes 5000 cases on each of seeds 1 to 4, on arm64 and llvm
- Timing: none

internal/stdtest/httpproxyfuzz_test.go and scripts/httpproxydiff go;
the corpus generator and oracle stay for the frozen corpus.

## 2026-12-04: test: a Go reference property for proxy_func (x/net v0.62.0)

- Kind: test
- Commit: this commit
- Found by: task #1367 (DeepSeek trial; `~/xo-lead/notes/xo-lang-2/goref-gaps.md` ranks 9 and 10)
- Go reference: golang.org/x/net/http/httpproxy v0.62.0 Config.ProxyFunc (internal/goref/httpproxy)
- Test: std/httpproxy_test.xo "proxy_func answers as golang.org/x/net's httpproxy" (`xo test --fuzz --ref --cases=5000 --std-module=httpproxy`, seeds 1 to 4, no mismatch)
- Shipped in: not yet released

Each case is HTTP_PROXY, HTTPS_PROXY and a 0 to 4 entry NO_PROXY list from
the shapes the corpus uses (hosts, host:port, user:pass@, IPv6, CIDRs,
leading dots, wildcards, `*`, spaces, non-ASCII, empty and `:1`), CGI
either way, and a request URL; `proxy_func` must answer as Go's: None, an
error, or the proxy URL. Settings whose scheme is not http or https are
left out: Go accepts them and Xo refuses them by decision 0685, so the
two do not answer alike there.

## 2026-12-01: breaking: a proxy setting it cannot use fails the request (decision 0685)

- Kind: breaking (behavior and signatures)
- Commit: this commit
- Found by: TestHttpproxyFuzz (task #115) showed Go's answers for such settings; the owner accepted decision 0685 (amends 0617 B); branch hp-failclosed, landed by task #963
- Go reference: golang.org/x/net/http/httpproxy proxyForURL and parseProxy; net/http's CGI refusal (golang.org/s/cgihttpproxy)
- Test: std/httpproxy_test.xo "a proxy setting that is set but unusable fails the request, naming the setting and not its value" (fails before); golden http_client_proxy (with_proxy_func's Err, every backend); TestHttpproxyFuzz, whose oracle (scripts/stdcorpus/httpproxyoracle) models it
- Shipped in: not yet released

A setting that is set (not empty after trimming) but unusable (it does not parse as an http or https
URL, by itself or with `http://` before it, or has no host) fails every request it would carry, with
`HTTPS_PROXY is set but is not an http or https proxy URL` (the setting's name, never its value, which
may hold credentials); it was ignored and the request connected directly, around a proxy the
deployment may require. NO_PROXY still applies first. Under CGI an http request with HTTP_PROXY set
fails with Go's `refusing to use HTTP_PROXY value in CGI environment; see golang.org/s/cgihttpproxy`
(it connected directly). The chooser can now fail:
`Config.proxy_func() -> fn(http.Url) -> http.Url? ! Str`, `proxy_from_env(env) -> (fn(http.Url) ->
http.Url? ! Str)`, `Rules.proxy_for(u) -> http.Url? ! Str`; `parse_proxy` gives None for a URL with
no host. Callers pass it to `http.Client.with_proxy_func` (new) where they passed `with_proxy_for`.

## 2026-12-01: fix: a NO_PROXY block of IPv4-mapped addresses holds IPv4 requests, as Go's net.IPNet does

- Kind: fix
- Commit: this commit
- Found by: azure-1 (TestHttpproxyFuzz, task #115: a differential against net/http's ProxyFromEnvironment; branch hp-failclosed, landed by task #963)
- Go reference: golang.org/x/net/http/httpproxy (net.ParseCIDR and IPNet.Contains, whose networkNumberAndMask takes a network of the ::ffff:0:0/96 form as IPv4)
- Test: std/httpproxy_test.xo "a NO_PROXY block of IPv4-mapped addresses holds IPv4 requests"; internal/stdtest TestHttpproxyFuzz
- Shipped in: not yet released

A NO_PROXY entry such as `::ffff:10.0.0.1/116` was an IPv6 block, which no request matched (an IPv4
request, and a mapped one once unmapped, are IPv4), so they went through the proxy. Go masks the
address and, when the network is still IPv4-mapped, matches it as the IPv4 block of its last bits
(10.0.0.0/20 here); std/httpproxy now does the same. The module's doc also states that ports compare
as numbers, where Go compares them as text.

## 2026-11-17: perf: proxy_for reads the request URL's host and port without building an address

- Kind: perf
- Commit: this push
- Found by: task #99 (perf evidence: route 1.665 against Go on linux/arm64 host 1, over the 1.05 Proven bar)
- Go reference: x/net/http/httpproxy proxyForURL and useProxy (canonicalAddr, then net.SplitHostPort)
- Test: std/httpproxy_test.xo "proxy_for's fast path answers as use_proxy of the canonical address"; TestHttpproxyFuzz seed 2 equal on arm64 and llvm (15,361 cases)
- Timing: bench/perf/httpproxy_rules route on the Mac: 0.43 s to 0.29 s (Go 0.31 s); the twin's result length is counted, not formatted, as Go's len(p.Host) reads a stored string
- Shipped in: not yet released

This replaces the one pass of the entry below (task #103) with one that also compares ports as numbers. For an ASCII host with no brackets inside, proxy_for no longer joins the host and port into an address and splits it again, scans the host once for whether it can be an IP address and whether trim and to_lower change it, and compares a NO_PROXY port with the request's port as a number (the text Go compares: "08080" is not 8080).

## 2026-11-17: perf: a request's host and port are no longer joined and split again

- Kind: perf
- Commit: this push
- Found by: task #103 (compiler/llrt perf levers from #88: httpproxy route, 1.665 of Go on host 1 at a2dcc9bc7)
- Go reference: x/net/http/httpproxy proxyForURL, which joins canonicalAddr and splits it in useProxy
- Test: std/httpproxy_test.xo "proxy_for's one pass over the host agrees with use_proxy(canonical_addr(u))"
- Shipped in: not yet released

proxy_for reads the request URL's host once (a byte above 0x7f, a bracket, a colon, or anything but digits and dots) and asks the NO_PROXY rules with the host and port it has, where it built `host:port` and split it again with up to four searches; a host with a bracket or a non-ASCII byte still takes the join and split, for SplitHostPort's errors and the IDNA form. bench/perf/httpproxy_rules route on the Mac: 1.149 of Go's wall (twincheck -time 9), from 455 ms to 380 ms a run.

## 2026-11-17: fix: a NO_PROXY CIDR mask may have leading zeros

- Kind: fix
- Commit: this push
- Found by: task #115, TestHttpproxyFuzz seed 4 (NO_PROXY "0.0.0.0/00" bypassed the proxy in Go, not in Xo)
- Go reference: x/net/http/httpproxy config.init, whose net.ParseCIDR reads the mask with dtoi (leading zeros allowed)
- Test: std/httpproxy_test.xo "a NO_PROXY CIDR mask may have leading zeros, as net.ParseCIDR reads it" (fails before)
- Shipped in: not yet released

NO_PROXY entries such as "10.0.0.0/08" were not read as CIDR blocks, since netip.parse_prefix refuses a mask with leading zeros; they now match as in Go.

## 2026-11-17: test: a differential fuzz against x/net/http/httpproxy

- Kind: test
- Commit: this push
- Found by: task #115 (fuzz evidence for Proven)
- Go reference: golang.org/x/net v0.62.0 http/httpproxy Config.ProxyFunc
- Test: TestHttpproxyFuzz (internal/stdtest/httpproxyfuzz_test.go, oracle scripts/stdcorpus/httpproxyoracle, Xo side scripts/httpproxydiff/xo): seeds 2 to 5, 20,000 generated settings and request URLs each (15,265 to 15,361 compared after the documented departures), equal on arm64 and llvm
- Shipped in: not yet released

Generated HTTP_PROXY, HTTPS_PROXY, NO_PROXY and CGI settings with mutated names, ports, IPv6 literals, CIDR blocks and IDNA hosts; the cases Go answers by its documented departures (an error, a scheme other than http and https, the http:// retry) are skipped. It found the leading zero mask above.

## 2026-11-16: perf: a request sent direct no longer copies the proxy URL

- Kind: perf
- Commit: this push
- Found by: task #103 (compiler/llrt perf levers from #88: httpproxy route 1.73 of Go)
- Go reference: x/net/http/httpproxy proxyForURL, which returns its *url.URL pointer only when a proxy applies
- Test: the std/httpproxy tests (NO_PROXY by name, suffix, CIDR, IP and port; https and http proxies; CGI); bench/perf/httpproxy_rules twincheck output matches Go
- Timing: bench/perf/httpproxy_rules route on the Mac, 10x loop: 5.86 s to 4.82 s (checksum unchanged); host 1 --ab (n=3) route: 552.3 to 482.4 ms, 0.873 (0.862 to 0.879), max_rss the same
- Shipped in: not yet released

Rules.proxy_for copied the proxy URL for every request and dropped it again when NO_PROXY sent the request direct. It now checks the scheme and NO_PROXY first and copies the URL only when it is the answer.

## 2026-11-16: perf: a host name skips the address parse

- Kind: perf
- Commit: this push
- Found by: task #88 (performance Early to Proven), the module's first Go twin (bench/perf/httpproxy_rules against x/net/http/httpproxy v0.60.0: route 2.053 on the Mac)
- Go reference: x/net/http/httpproxy useProxy, whose net.ParseIP returns nil for a name without building an error
- Test: the std/httpproxy tests (NO_PROXY by name, suffix, CIDR, IP and port); bench/perf/httpproxy_rules twincheck output matches Go
- Timing: bench/perf/httpproxy_rules on the Mac, Xo over Go: route 2.053 to 1.731 (twincheck -time 3)
- Shipped in: not yet released

use_proxy parsed every host as an IP address, and netip.parse_addr formats its error text for each host name. It now parses only a host that can be an address (a colon, or only digits and dots).

## 2026-11-12: feature: std/httpproxy, Go's ProxyFromEnvironment rules

- Kind: feature
- Commit: this push
- Found by: decision 0617 B (the owner's high group of std features, 2026-11-12)
- Go reference: golang.org/x/net/http/httpproxy proxy.go (v0.47.0, the copy go1.26.1 vendors for net/http)
- Test: the httpproxy corpus on go, arm64, llvm (48 seeded HTTP_PROXY, HTTPS_PROXY and NO_PROXY settings and 1,920 request URLs, every answer equal to net/http's ProxyFromEnvironment run with that environment); std/httpproxy_test.xo ports Go's proxyForURLTests, UseProxyTests, TestInvalidNoProxy and TestAllNoProxy
- Timing: none (string matching once a request, beside a connection)
- Shipped in: not yet released

A new merged module: Config, from_env, proxy_func, proxy_from_env and parse_proxy. A proxy of another scheme than http or https is ignored, and under CGI an http request connects directly where Go returns an error. spec/std.md 82. The Client's with_proxy and with_proxy_for follow.
