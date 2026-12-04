# std/netip changes

## 2026-12-04: test: AddrPort's Compare in the Go reference property (task #1413)

- Kind: test
- Commit: this commit
- Found by: task #1413, after its other items were found covered by the property of task #816
- Go reference: net/netip netip.go (go1.26.11) AddrPort.Compare
- Test: std/testing_test.xo "std/netip parses and answers as Go's net/netip and net" (internal/goref/netip; both AddrPorts' Compare is asked when the second parses)
- Shipped in: not yet released

The property already ran ParseAddr, ParsePrefix, ParseAddrPort, the predicates, Unmap, Zone, Addr's Compare, Contains, Masked, Overlaps, Next and Prev against net/netip, with errors compared by Go's full text; AddrPort's Compare was the one item of the task left. The addrport case now draws a second text (often one that parses) and compares the ports' order as Go does.

## 2026-12-04: fix: a Prefix past its family's length is invalid, as Go's

- Kind: fix
- Commit: this commit
- Found by: Go's TestPrefixOverlaps rows left out by task #1351 (xw ask 678; task #1357)
- Go reference: net/netip netip.go (go1.26.11) Prefix.IsValid, Bits, Masked, Contains, Overlaps, IsSingleIP, String; netip_test.go TestPrefixOverlaps
- Test: std/netip_test.xo "a Prefix past its family's length is invalid, as Go's (task #1357)" and Go's two PrefixFrom(1.2.3.4, 33) and (2000::, 129) rows in "Prefix overlaps answers Go's TestPrefixOverlaps rows" (both fail at the base)
- Shipped in: not yet released

A hand built `Prefix{addr, len}` whose len is negative or past the address's family (33 on IPv4, 129 on IPv6) displayed as `1.2.3.4/33` and overlapped and contained addresses. It is now invalid as in Go: `display()` is "invalid Prefix", `bits()` -1 (also for the zero Prefix, which gave 0), `masked()` the zero Prefix, and `contains`, `overlaps` and `is_single_ip` false. New `Prefix.is_valid()` (Go's IsValid).

## 2026-12-04: test: Go's compare, overlaps, AddrPort and Next/Prev tables

- Kind: test
- Commit: this push
- Found by: task #1351 (test gaps after #1267): the Order, Overlaps, AddrPort and edge-walk tables of netip_test.go were unswept
- Go reference: net/netip's netip_test.go (go1.26.11, The Go Authors, BSD license): TestAddrLessCompare and TestAddrPortCompare sort cases, TestPrefixOverlaps, TestAddrPortString, and net/netip's own ParseAddrPort and Next/Prev answers
- Test: std/netip_test.xo "addresses order as Go's Less table", "an AddrPort orders as Go's Compare", "Prefix overlaps answers Go's TestPrefixOverlaps rows" (16 rows, twice each for commutativity), "AddrPort displays as Go's TestAddrPortString rows", "ParseAddrPort answers go1.26.11's net/netip" (13 rows, valid and each error), "Next and Prev at the edges" (9 rows incl. 0.0.0.0, 255.255.255.255, ::, the IPv6 maximum, a 4-in-6 form and a zone) and "every address's display parses back to itself" (the GO_PARSE_ADDRS rows)
- Shipped in: not yet released

Two of Go's rows are left out: a hand built Prefix past its family (33 bits on IPv4, 129 on IPv6) reads as "invalid Prefix" with Bits -1 and no overlaps in Go, where Xo displays the length and overlaps it (xw ask 678). Prefix has no ordering in std/netip, so Go's TestPrefixCompare table has no Xo form; and there is no StringExpanded, so TestIPStringExpanded does not either.

## 2026-12-04: feature: is_global_unicast, is_interface_local_multicast and is_link_local_multicast (task #1267)

- Kind: feature
- Commit: this commit
- Found by: task #1263 (the three predicates Go's netip_test.go TestIPProperties has and std/netip lacked)
- Go reference: net/netip netip.go (go1.26.11; Copyright 2009 The Go Authors, BSD-style license): IsGlobalUnicast, IsInterfaceLocalMulticast, IsLinkLocalMulticast, and netip_test.go's TestIPProperties rows
- Test: std/netip_test.xo "the predicates follow Go (TestIPProperties)", Go's 29 rows against all eight predicates; the netip corpus's predicate string carries the three (scripts/stdcorpus netip, internal/stdtest/testdata/corpus/netip), and a resolved call from it in stdcoverage -since=origin/main
- Shipped in: not yet released

`Addr.is_global_unicast` is not the zero, unspecified, loopback, multicast
or link-local unicast address (a private address and an IPv6 one outside
2000::/3 are still global unicast, as Go's net.IsGlobalUnicast has them);
`is_interface_local_multicast` is an IPv6 address in ff01::/16;
`is_link_local_multicast` is 224.0.0.0/24 or an IPv6 address in ff02::/16.

## 2026-12-03: test: Go's net/netip test tables, in the module's own tests (task #1263)

- Kind: test
- Commit: this push
- Found by: task #1263 (test gaps against Go's own tests)
- Go reference: net/netip netip_test.go (go1.26.11; Copyright 2009 The Go Authors, BSD-style license): TestParseAddr (validIPs and invalidIPs), TestIs4AndIs6, TestIs4In6, TestPrefixIsSingleIP, TestParsePrefixError, TestIPProperties, TestAddrWellKnown, TestPrefix, TestPrefixMasked, TestPrefixFromInvalidBits, TestAddrFromSlice
- Test: std/netip_test.xo, 10 new tests (xo test --std-module=netip: 17 passed); every case equal
- Shipped in: not yet released

No difference found. The tables' answers were computed with Go's net/netip;
internal/stdtest/testdata/corpus/netip keeps the wider seeded differential.
TestIPProperties checks all eight predicates, the three added in the same
push (task #1267) included.

## 2026-11-24: fix: parse_mac takes a MAC address with no separator (b91)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b91 (task #871)
- Go reference: go1.26 net.ParseMAC (its last branch) and net/mac_test.go's rows
- Test: std/netip module test "parse_mac takes go1.26's form with no separator (b91)", failing before
- Shipped in: not yet released

`parse_mac` reads 12, 16 or 40 hex digits with no separator
(`00005e005301`), as Go 1.26's ParseMAC does, where it refused them.

## 2026-11-16: feature: std/netip, Go's net.HardwareAddr and ParseMAC

- Kind: feature
- Commit: this commit
- Found by: task #184 (feature gaps, ~/xo-lead/notes/stdcov/502a0170c.json)
- Go reference: net (mac.go ParseMAC, HardwareAddr.String; mac_test.go parseMACTests) of go1.26.1
- Test: std/netip_test.xo "parse_mac and HardwareAddr.display follow Go's ParseMAC and String" (Go's table: EUI-48, EUI-64 and InfiniBand forms with ':', '-' and '.', and its bad inputs with the error text)
- Shipped in: not yet released

`netip.parse_mac` and `HardwareAddr` with `display`, Go's ParseMAC and
HardwareAddr.String.

## 2026-11-16: perf: plain IPv6 addresses parse in one pass

- Kind: perf
- Commit: this push
- Found by: task #88 (performance Early to Proven), std/evidence/netip/perf.md parse6 at 1.517 of Go on host 1
- Go reference: net/netip parseIPv6 (one pass over the bytes, hex digits from a table)
- Test: std/netip_test.xo (the plain IPv6 fast path agrees with parse_ipv6 and declines the rest), Go's ParseAddr table unchanged
- Timing: 20M parses of the parse6 row on the Mac, 0.70 to 0.73 s before, 0.37 to 0.40 s after
- Shipped in: not yet released

parse_addr tries a one pass parser for an IPv6 address with no zone and
no embedded IPv4 part, reading the bytes with a hex table. Anything else
(a zone, a dotted tail, any error) goes to parse_ipv6 as before, so
errors keep Go's texts.

## 2026-11-16: behavior: ParseErr keeps its parts and formats on display (breaking)

- Kind: behavior
- Commit: this push
- Found by: task #88 (bench/perf/httpproxy_rules: a host tried as an address formatted a quoted message it then dropped); direction from the lead, 2026-11-16
- Go reference: net/netip ParseError (In, Msg, At; Error() formats)
- Test: std/netip_test.xo (a ParseErr keeps Go's parts and builds Go's text on display; Go's ParseAddr and ParsePrefix tables compare display())
- Timing: none (the error path only)

`ParseErr` had one field, `msg`, the whole text, formatted (with a
quote of the input) on every failed parse. It now holds `what`
(`ParseAddr`, `netip.ParsePrefix`, `address`, or "" for a text alone),
`input`, `msg` (the reason alone) and `at` (the rest where parsing
stopped), as Go's ParseError does, and `display()` builds the same text
as before. Breaking: `e.msg` is the reason alone; use `e.display()` for
the whole text.

## 2026-11-16: perf: parse_ipv6 finds the zone with Str.find

- Kind: perf
- Commit: this push
- Found by: task #88 (performance Early to Proven), std/evidence/netip/perf.md parse6 at 1.407 of Go
- Go reference: net/netip parseIPv6 (bytealg.IndexByteString for the zone)
- Test: netip corpus (parse cases with and without zones), unchanged
- Shipped in: not yet released

The zone's `%` was found with a byte loop over the whole input before
parsing; Str.find's one-byte search does it as Go's IndexByteString.
About 6% of parse6 on the Mac (20M parses 0.73 s to 0.68 s; Go 0.47 s):
the rest of the gap is spread over the parser, not this change's.

## 2026-11-11: feature: split_host_port and join_host_port (Go's net.SplitHostPort and JoinHostPort)

- Kind: feature
- Commit: this push
- Found by: std audit 2026-11-11 gap 19
- Go reference: net/ipsock.go SplitHostPort and JoinHostPort (go1.26.1)
- Test: netip corpus HOST_PORTS (420 cases) and JOINS (100) from Go, on go, arm64, llvm
- Shipped in: not yet released

split_host_port takes host names as well as IP literals (parse_addr_port
takes only literals), with Go's AddrError texts (`address X: missing port
in address`, `too many colons in address`, `missing ']' in address`,
`unexpected '[' in address`, `unexpected ']' in address`).

## 2026-11-11: refactor: std/netip is one file (decisions 0588, 0597)

- Kind: refactor
- Commit: this push
- Found by: decision 0597 part 1 (rt.cast is a portable intrinsic)
- Go reference: none (no behavior change)
- Test: TestStdCorpora netip, cookiejar, x509, smtp on go, arm64, llvm; goldens http_client_ip, http_h2c, net_lookup_dial_timeout, parse_edge_formats, tls_mtls, tls_verify_conn (arm64, llvm, Go parity); xo test --std-module=std/netip, native/http
- Shipped in: not yet released

std/native/netip.xo moved into std/netip.xo, its tests into
std/netip_test.xo. The module is generated into std/rt (std/rt_hosted.txt):
the Go backend's display of Addr, Prefix and AddrPort is the port's now,
not Go's net/netip (the same texts, checked by the corpus).

## 2026-11-11: feature: AddrPort, Addr.prefix, next, prev, with_zone, prefix_from, Prefix.bits, is_single_ip, overlaps

- Kind: feature
- Commit: this push
- Found by: the std audit of 2026-11-11 (bench/results/std-audit-2026-11-11.md, sixth gap: no AddrPort type), and the netip gap rows of scripts/stdaudit/map.txt
- Go reference: net/netip netip.go (go1.26.1): ParseAddrPort, AddrPortFrom, AddrPort.String, Addr.Prefix, Next, Prev, WithZone, PrefixFrom, Prefix.Bits, IsSingleIP, Overlaps
- Test: the netip corpus on go, arm64, llvm (ADDR_PORTS 1,500 texts with Go's errors; ADDR_OPS 1,500 addresses including each family's ends; ZONES 200; OVERLAPS 1,500 pairs both ways)
- Timing: none (new functions over the existing words)
- Shipped in: not yet released

`netip.parse_addr_port(s)` and `netip.addr_port(addr, port)` give an
`AddrPort {addr, port}` ordered as Go's Compare, displayed as Go's String.
`Addr.prefix(bits)` (masked, zone dropped, Go's errors), `next()` and
`prev()` (None past the family's range), `with_zone(zone)`;
`netip.prefix_from(addr, bits)` (None out of range), `Prefix.bits()`,
`is_single_ip()` and `overlaps(o)`.

## 2026-11-10: refactor: integer bounds as `Int.max` and `Int.min` (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt64 and MinInt64)
- Test: the std module tests and goldens of the gate; the self build

`9223372036854775807` and `-9223372036854775807 - 1` in std/netip's code are
`Int.max` and `Int.min`; masks, Float literals, comments and texts keep their
digits. No behavior change.

## 2026-11-07: perf: a plain IPv4 address parses in one pass

- Kind: perf
- Commit: this commit
- Found by: the Xo-vs-Go survey (bench/results/xo-vs-go-survey-2026-11-07.md: netip/parse4 1.44x Go)
- Go reference: net/netip ParseAddr (go1.26.1)
- Test: the netip corpus on go, arm64 and llvm; `xo test --std-module=native/netip`; a probe of 281 inputs (valid quads, leading zeros, >255, too short or long, empty fields, zones, v4-in-v6, v6, junk) whose results and error texts equal main's on native and LLVM
- Timing: bench/perf/netip on linux/arm64 host 1, --ab against main d75ec0647: parse4 0.816 (0.771 to 0.843, n=6); parse6 0.998 and mixed 0.985 within noise (n=7); a first version that tried the plain parse before the dispatch made parse6 1.035 and mixed 1.029
- Shipped in: not yet released

`parse_addr`, once its dispatch finds a dot, first tries a plain dotted quad (four fields of 1 to 3 digits,
no leading zero, each at most 255) in one pass over the bytes, falling back to the general path (and its Go
error texts) for anything else. Results unchanged.

## 2026-11-04: perf: display of an IPv4 address packs its octets in two words; IPv6 hex digits come from a table

- Kind: perf
- Commit: this push
- Found by: the host 1 rows after decision 0485 (std-twin-netip-2026-11-03.md): display4 1.98, parse6 1.70 of Go
- Go reference: net/netip Addr.string4 (appendDecimal into a stack array), parseIPv6's hex loop
- Test: the netip corpus (arm64, LLVM, Go backend) and `xo test --std-module=netip`
- Timing: host 1 A/B display4 0.637 of before (0.629-0.645), parse6 0.901 (0.884-0.925), both n=6
- Shipped in: not yet released

`string4` builds the text in two registers (each octet's digits and dot by shifts and ors), stores them with two `put_le` into a 16 byte builder and cuts the result to its length, in place of up to 15 `write_byte` calls. `parse_ipv6` reads a hex digit with one load from a 256 byte table. An in-place `ipv4_fields` (no slice) was tried and measured worse (parse4 1.03, n=15), so it stays as it was.

## 2026-11-03: perf, breaking: Addr holds its 16 bytes as two words

- Kind: perf (breaking)
- Commit: this commit
- Found by: bench/perf/netip 1.79 of Go's wall (decision 0485)
- Go reference: net/netip (go1.26.1): `Addr{addr uint128, z}`
- Test: the netip, x509 and http corpora (arm64, LLVM, Go backend), twincheck bench/perf/netip
- Timing: host row follows in std-twin-netip-2026-11-03.md

`Addr` is `{bits, hi, lo, zone}` with the top bit of each word flipped so that the derived order of the signed words is the order of the bytes (as `Uuid`). The parsers build the words with shifts (a `::` moves the later groups with a 128-bit shift), the predicates and `Prefix.contains` compare masked words, and `string4`/`string6` read octets and groups from them. Breaking: the field `ip: Bytes` is gone; read `a.bytes()` and build with `netip.addr_from_bytes(b)`. std/x509's IP SANs and the corpus helpers use `bytes()`.

## 2026-11-03: perf: address text is returned without a UTF-8 check, and parse_ipv6 scans for % by byte

- Kind: perf
- Commit: this commit
- Found by: bench/perf/netip 1.88 of Go's wall on host 1 (n1: Go 19.0 ms, Xo 35.8); Mac profile: parse_ipv6, parse_addr, ipv4_fields, `drop Str`
- Go reference: net/netip (go1.26.1)
- Test: the netip corpus (arm64, LLVM, Go backend), twincheck bench/perf/netip
- Timing: host row follows in std-twin-netip-2026-11-03.md

`string4` and `string6` return their built bytes as the Str they are (digits, dots, colons, hex and the zone Str) without `to_str`'s validation, and `parse_ipv6` finds the zone separator with a byte loop instead of `Str.find`.

## 2026-10-29: feature: netip.lookup

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-29 std survey (std-coverage.md S7)
- Go reference: net.LookupIP; decision 0406
- Test: internal/llvm/testdata/golden/net_lookup_dial_timeout

`netip.lookup(net, host)` returns host's addresses as `netip.Addr`, through
`Net.lookup_host`.

## 2026-10-22: perf: parse and display without per group strings and lists

- Kind: perf
- Commit: dd05b4c3a
- Found by: the std Go ranking (netip 1.85x Go's net/netip), XO_PROF=cpu
- Go reference: net/netip (go1.26.1)
- Test: internal/stdtest/testdata/corpus/netip (go, arm64, LLVM); golden http_client_ip (Go parity)

`parse_ipv6` walks the text by an index instead of slicing the rest at every
group, writes the bytes straight into a builder (the `::` gap is filled when
the address ends, not by moving a 16 word list), and the IPv4 and IPv6
displays write digits into one builder (`string6` also skips past a zero run it has counted, as
Go does). 200,000 loops of two parses, `is_private` and two displays: 1,016 M
to 872 M instructions (native arm64; `xo bench --ab` wall 0.829, instructions
0.858); Go's net/netip on the same loop (no Sprintf): 551 M, so 1.85x to 1.58x.
Results are the same. bench/results/netip-2026-10-22.md.

## 2026-10-21: behavior: the Go backend runs netip.xo too

- Kind: behavior
- Commit: 2f7d03c8
- Found by: decision 0312 (std written once)
- Go reference: net/netip (go1.26.1), as ported in std/native/netip.xo
- Test: internal/stdtest/testdata/corpus/netip (go, arm64, LLVM); golden http_client_ip (Go parity)

The Go backend compiles std/native/netip.xo instead of wrapping Go's
net/netip; the display methods and the runtime's client_ip conversion stay in
std/rt/netip.go. Results are the same. On the Go backend 200,000 loops of two
parses, is_private, and two displays take 99 ms (Go's package 59 ms, the old
wrapper 49 ms): 1.7 times Go's package.

## 2026-10-21: perf: addresses written without per digit strings

- Kind: perf
- Commit: 3a2d9f52
- Found by: XO_PROF=cpu of a parse and display loop (string slices and concatenations per hex digit)
- Go reference: net/netip (go1.26.1)
- Test: internal/stdtest/testdata/corpus/netip (go, arm64, LLVM)

An IPv6 address is written into one byte builder (no substring or
concatenation per hex digit), its parse keeps one zeroed word array and reads
each digit once. 200,000 loops of two parses, is_private and two displays,
median of 5: native 126 ms to 72 ms (Go's package 37 ms, which includes its
Sprintf of the inputs). Results are the same.

## 2026-10-20: port: std/netip, Go's net/netip addresses and prefixes

- Kind: port
- Commit: d7409fb1
- Found by: survey
- Go reference: net/netip/netip.go (go1.26.1)
- Test: std/native/netip_test.xo (Go's results on 3,323 address and prefix cases)

New module: `parse_addr`, `parse_prefix`, `addr_from_bytes`, the Is
predicates, `unmap`, `bytes`, `display`, and Prefix `contains`, `masked`,
`display`, with Go's results and error texts on every backend.
