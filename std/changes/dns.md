# std/dns changes

## 2026-12-11: fix: on Windows a lookup waits on the netpoller while other tasks run (task #2041)

- Kind: fix
- Commit: this commit
- Found by: task #2041 (windows.yml run 48926269115 on windows-2025, 4 vCPUs: "many tasks look up at once" failed with server misbehaving)
- Go reference: net dnsclient_unix.go (the goroutine parks on the poller)
- Test: std/dns_test.xo "many tasks look up at once" with few worker threads on Windows (before: lookups held every worker in a thread wait, so the test's own server could not answer)
- Timing: none
- Shipped in: not yet released

## 2026-12-11: fix: on Windows, localhost resolves when the hosts file has no localhost line; the tests' servers bind a port Windows has not excluded (task #2016)

- Kind: fix (Windows), test
- Commit: this push
- Found by: public CI windows.yml run 48899852407 (windows-2025), std/dns --real: 5 of 15 failed; reproduced on the Windows offload host (4 and 6 of 15)
- Go reference: Go's LookupHost on Windows asks the system resolver, which answers localhost itself
- Change: Windows' default hosts file has its localhost lines as comments ("localhost name resolution is handled within DNS itself"), so the hosts-first lookups (lookup_host, lookup_cname, lookup_addr) sent localhost to the DNS server. The runtime now adds `127.0.0.1 localhost` and `::1 localhost`, the lines that file comments out, when no line names localhost (Windows only). The tests' UDP and TCP server pair, after a bind refused with permission denied, tries a port from 20000 to 31999: Windows excludes ranges of 1,000 ports for TCP (49725 to 50759 on the host) and for UDP (56113 to 56812), and hands out its ephemeral ports in order through them, so 100 ephemeral tries ran out.
- Test: std/native/llrt/dns_test.xo (hosts_localhost on Windows' default hosts file); std/dns --real on the Windows host: 14 of 15 within xo test's minute, and "20,000 truncated answers" passes in 2 min 56 s (4.4 s on the Mac), so scripts/ci/windows-trial.sh gives std's --real runs --timeout=5m
- Note: the runner's one "mx 0/0: server misbehaving" in "many tasks look up at once" did not come back on the host (2 runs); tracked in task #2016's notes

## 2026-12-08: test: package net's name resolution tests ported or cited (task #1789)

- Kind: test
- Commit: this push
- Found by: task #1789, after #1785's split (scripts/stdaudit/testsplit.txt) gave net's tests one module each; gotestparity -module dns: 0 of 32 named
- Go reference: net (go1.26.11)
- Change: 32 of 32 named: 6 cited onto the existing lookup_host, concurrent-lookup and hostile-server rows, the other 26 cited in std/dns_test.xo's header with what std/dns lacks (RFC 6724 tables, resolv.conf and hosts configuration, search lists, EDNS packet size, port lookup, keepalive and socket control, Resolve* values)
- Measured: gotestparity -module dns: 32 named, 0 missing, 0 cases

## 2026-12-06: test: the hostile-server test closes its TCP connection first, so 20,000 truncated answers in one process keep their client ports (task #1582)

- Kind: test (the loose server, not std/dns, was the cause)
- Commit: this push
- Found by: #1569's repeated scaling runs, task #1582 (about 1 of 3 process runs failed with "server misbehaving")
- Go reference: none (the test's own loopback server; Go's net.Resolver remains the property's reference)
- Test: std/dns_test.xo "20,000 truncated answers in one process keep the client's ports (task #1582)": with the server keeping its end open the test failed with 3,974 of 20,000 lookups failing (the last ~4,000); with the server closing first, 0 of 20,000 fail, in one process, on one worker in 4.4 s (darwin/arm64)
- Timing: the 20,000 truncated TXT lookups ran in 4.4 s with XO_THREADS=1 (4.6 s with two workers)

Every truncated answer opens a TCP connection for the retry. The
property's server answered the query and then kept reading for another
one, so the client closed first, and each retry's local port stayed in
TIME_WAIT. At about 16,000 (the loopback ephemeral port range on
darwin) a lookup could not bind a local port, and every later lookup
reported "server misbehaving". `dnf_serve_conn` now answers the one
query a DNS client sends per connection and closes first, and
internal/goref/dns's replay server does the same, so TIME_WAIT falls on
the server's side and the client's ports stay free. The 20,000-case
test is the regression: it failed at case 15904 against the old
server and passes against this one.

## 2026-12-05: test: hostile DNS answers against Go's net.Resolver; the fuzz harness retired (task #1505)

- Kind: test (decision 0764 stage F)
- Commit: this push
- Found by: task #1505 (the dns fuzz harness, retired)
- Go reference: net.Resolver (PreferGo, its Dial) through internal/goref/dns's client kind, which replays the drawn answer bytes on a loopback server of its own
- Test: std/dns_test.xo "std/dns reads what Go's net.Resolver reads from one hostile server (task #1505)": 3000 cases on each of seeds 1 to 4 pass
- Timing: none

The property draws an MX, TXT, SRV, CNAME, NS or PTR question, an
answer of 0 to 5 records whose names are valid, invalid or compressed,
an rcode, a lame referral or a truncated UDP answer, then mutates the
records (RDLENGTH, cuts, changed bytes, compression pointers, counts).
std/dns and Go read one Xo loopback server (std/udp, and TCP on the
same port for a truncated answer); the reference builds the same reply
from its own resolver's query. std/dns's stricter answer loop is
modelled: a reply it refuses is "cannot unmarshal DNS message" even
where Go's parser keeps the records. A changed cname case is not drawn:
std/dns ignores a target that is not a domain name and answers its
previous lookup's error where Go reports the invalid names (ask #702).
internal/stdtest/dnsfuzz_test.go, scripts/dnsdiff and TestDnsFuzz's
stdproven line go; the fuzz rotation runs the property.

## 2026-12-05: docs: the CNAME error text under SERVFAIL and REFUSED is a known difference from Go

- Kind: docs
- Commit: this push
- Found by: ask #702, answer decision #711 (owner 2026-12-04)
- Go reference: net.Resolver LookupCNAME answers "no such host" for every failure; std/dns keeps the server's reason ("server misbehaving" under SERVFAIL or REFUSED)
- Measured: no speed claim
- Test: internal/stdtest dnsfuzz skips the cname error texts and says so by name

The spec's std/dns section and the dnsfuzz skip now name this known difference; the behavior is unchanged (owner: keep the server reason).

## 2026-11-24: feature: effects kept in a --ring binary's effect ring

- Kind: feature
- Commit: this push
- Found by: task #844 (spec core 11.3)
- Go reference: none
- Measured: no speed claim
- Test: internal/stdtest TestNativeCrashBundleRing

In a binary built with `xo build --ring` and run with `XO_RING=N`, lookups are kept in the effect ring as a
recording keeps them (fxrec.keeping where the module asked fxrec.recording); std/changes/prelude.md has the
feature. No change without `--ring`.

## 2026-11-16: feature: std/dns, Go's LookupCNAME, LookupNS and Resolver.LookupHost

- Kind: feature
- Commit: this commit
- Found by: task #184 (feature gaps, ~/xo-lead/notes/stdcov/502a0170c.json)
- Go reference: net (lookup.go LookupCNAME, LookupNS, Resolver.LookupHost; dnsclient_unix.go goLookupCNAME, goLookupHostOrder; hosts.go lookupStaticHost) of go1.26.1
- Test: std/dns_test.xo (lookup_cname through an alias's A answer, a plain name, a CNAME only name, invalid and missing names, /etc/hosts first; lookup_ns valid, partly and wholly invalid, missing; Resolver.lookup_host: an IP literal, localhost from /etc/hosts, A and AAAA, an alias, a bad address length, missing names)
- Shipped in: not yet released

`dns.lookup_cname` and `lookup_ns` over a Net, and as Resolver
methods, and `Resolver.lookup_host` for a host's addresses from one
chosen server. The CNAME lookup follows Go: /etc/hosts, then the owner
of the first address record of the A answer, else a CNAME query.

## 2026-11-16: fix: a name with a "." byte inside a label makes the answer malformed, as Go's dnsmessage says

- Kind: fix
- Commit: this commit
- Found by: azure-1 (TestDnsFuzz seed 11 case 1440 on linux/arm64 host 3, task #115)
- Go reference: net.Resolver over golang.org/x/net/dns/dnsmessage (Name.unpack refuses a label holding '.', golang/go#56246: "cannot unmarshal DNS message")
- Test: internal/stdtest TestDnsAnswerErrors (a PTR and an MX answer whose name has the label "bad_.ame"); TestDnsFuzz
- Shipped in: not yet released

The name reader took a label's bytes as they came, so an MX, SRV, PTR or TXT answer naming
`\x08bad_.ame\x07example\x00` was returned as the host "bad_.ame.example.", a text that reads as three
labels, not two. Go refuses such a name, and with it the message; std/dns now does the same
("cannot unmarshal DNS message").

## 2026-11-16: fix: the TCP retry of a truncated answer waits in the task, not the worker thread

- Kind: fix
- Commit: this commit
- Found by: azure-1 (the dns stress on linux/arm64, 64 tasks: "txt s705: ... server misbehaving", task #115)
- Go reference: net dnsclient_unix.go dnsStreamRoundTrip over a net.Conn (the goroutine parks on the netpoller)
- Test: internal/stdtest TestDnsTcpOneThread (the dns stress with XO_THREADS=1, 8 and 64 tasks)
- Shipped in: not yet released

A lookup whose UDP answer came back truncated asked again over TCP waiting in ppoll (poll on darwin) on
the worker thread for the connect and each read, where the UDP exchange already waited in the task on
the netpoller while other tasks run or wait. A program answering its own lookups (a test's DNS server,
the dns stress) could not run its server task on that thread, so with one worker thread, or every
worker in such a wait, the TCP exchange waited out its timeout twice (10 s) and the lookup failed with
"server misbehaving". The TCP exchange now waits on the netpoller too, under the same condition as UDP
(the ppoll wait remains for a lone task and on Windows).

## 2026-11-16: fix: an SRV answer whose owner name is not a domain name fails the lookup

- Kind: fix
- Commit: this commit
- Found by: azure-1 (TestDnsFuzz seeds 5 to 7, task #115)
- Go reference: net lookup.go Resolver.LookupSRV (the cname, the first SRV answer's name, must be isDomainName), dnsclient_unix.go goLookupSRV
- Test: internal/stdtest TestDnsAnswerErrors cases 10 and 14 (a control byte, and a byte that is not UTF-8, in the owner name)
- Shipped in: not yet released

`lookup_srv` returned the records of an answer whose first SRV record's owner name was not a domain name (a control byte,
or a byte that is not UTF-8, in a label). Go's LookupSRV checks that name (lookupSRV's cname) after the records parse and
before it filters the targets, and fails with "SRV header name is invalid"; std/dns now does.

## 2026-11-16: fix: a reply with an error RCODE cut inside its records is the RCODE's error

- Kind: fix
- Commit: this commit
- Found by: azure-1 (stdproven fuzz:dns, TestDnsFuzz seed 4 case 3977, task #115)
- Go reference: net dnsclient_unix.go checkHeader and extractExtendedRCode (go1.26: skipping the records minds no error; only the first answer's header must parse)
- Test: internal/stdtest TestDnsAnswerErrors case 6 (REFUSED, its one answer running past the end of the message)
- Shipped in: not yet released

A REFUSED (or other error RCODE) reply whose answer or authority records ran past the end of the message was "cannot
unmarshal DNS message": std/dns parsed every record before it read the RCODE. Go's checkHeader skips the records without
minding errors (the RCODE is then the header's, with no OPT record read) and needs only the first answer's header to
parse, so it is "server misbehaving" (a cut first answer header is still "cannot unmarshal DNS message").

## 2026-11-16: fix: RCODE and lame referral errors are Go's; a TXT string past its RDLENGTH fails the lookup

- Kind: fix
- Commit: this push
- Found by: internal/stdtest TestDnsFuzz (task #90): seed 2 cases 36 and 48 (REFUSED), seed 4 case 293 (a TXT RDLENGTH one short)
- Go reference: net/dnsclient_unix.go checkHeader (errServerMisbehaving, errLameReferral); golang.org/x/net/dns/dnsmessage unpackTXTResource (errCalcLen)
- Test: internal/stdtest TestDnsAnswerErrors (4 of its 6 cases fail on the old std, all pass now; Go's resolver checks each expectation); TestDnsFuzz seeds 2 to 4, 300 cases each, arm64 and llvm
- Timing: none (the kinds are classified where they were; one error check per TXT record)
- Shipped in: not yet released

## 2026-11-03: perf: a one-query lookup waits on the netpoller while other tasks run or wait

- Kind: perf
- Commit: this commit
- Found by: Lang 4, the twin row dns mx at 4.66x Go (bench/results/std-twin-rows2-2026-11-03.md)
- Go reference: net's dnsclient on the netpoller (Go waits there always)
- Test: goldens dns_records, dns_no_tasks; `xo bench --ab` of bench/perf/dns mx and ext and a lookup-only program
- Timing: host 1, 15 rounds, wall B/A: mx 0.175 (103.7 to 18.13 ms), ext 0.997, lone 0.999; against Go's twin mx 0.928 (was 4.657) (bench/results/dns-netpoll-2026-11-03.md)
- Shipped in: unreleased

A lookup with one query (lookup_mx, lookup_txt, lookup_srv, one address
family) waits for its reply in the task on the netpoller when another
task can run or waits for the network or a timer (pool.others_active,
the deadlock check's own test), and in ppoll on the thread otherwise.
The netpoller path was tried for every lookup on 2026-11-02 (31ba6938b)
and reverted (db6eefbfc) when a program with no concurrency waited for
the poller's tick; that tick is gone, but a lone task's lookup still
took twice the CPU there for the same wall time, so it keeps the thread.

## 2026-11-03: port: std/dns in a wasip2/wasm command

- Kind: port
- Commit: this commit
- Found by: Lang 4, decision 0447 step R2 (the networking std modules on wasip2)
- Go reference: none
- Test: goldens dns_records and dns_no_tasks as wasm commands (TestWasmCommandGoldens)
- Timing: none
- Shipped in: unreleased

lookup_mx, lookup_txt, lookup_srv and lookup_addr, with the default
resolver (resolv.conf read through the command's filesystem) or a
Resolver's server, run in a command over its own DNS client on
wasi:sockets UDP, with TCP after a truncated answer and the native
error texts (decision 0447 R2i).

## 2026-11-03: fix: a program whose only network is std/dns keeps the scheduler and the shutdown; a lookup unwinds on cancellation and shows prior output

- Kind: fix
- Commit: this commit
- Found by: Lang 1 (the netpoller tick of gotchas/netpoll-wait-idle-wake-latency.md: a lookup only program had no scheduler)
- Go reference: none
- Test: golden dns_no_tasks; internal/llvm TestNativeSignalNetNoTasks/dns
- Timing: none (the lookup's poll still waits on the thread)
- Shipped in: since std/dns (decision 0417) through v0.35.0

Three faults of a lookup:

- A program with no task in its code whose only network was std/dns was
  built without the scheduler (std/dns's lookups were not counted as
  concurrency), so the first SIGTERM killed it at once (status 143), with
  no defer run and its buffered output lost, where core 7.5 cancels
  nothing at the first signal. A call of a std function that declares a
  network effect now counts as concurrency (ssa/call.xo net_waits).
- A lookup waited in one poll until its timeout (10 s with the default
  resolver options), so the second signal, or a canceled task, did not
  unwind it until then. The poll now waits at most 100 ms at a time and
  looks at the task's cancellation between.
- What the program printed before a lookup stayed in the output buffer
  until the lookup ended: the lookup now flushes standard output before
  it waits, as a task's park does.

## 2026-11-02: fix: the resolver configuration and hosts file were copied from freed memory

- Kind: fix
- Commit: this commit
- Found by: Lang 1's race stress (net_lookup_dial_timeout, the tls and websocket goldens built with --race on linux/arm64: a heap-use-after-free in dns.config and dns.hosts_text)
- Go reference: none
- Test: internal/llvm TestRaceStdNoUseAfterFree/net_lookup_dial_timeout (a --race build reports the use after free before the fix)
- Timing: none
- Shipped in: v0.35.0 (26eaef119, dns.xo) through v0.35.0

Reading /etc/resolv.conf (or Windows' adapters), the host name and the
hosts file into the resolver's cached block copied each from a value
whose last use was in the arguments of the copy itself
(`rt.mem_copy(..., raw.data(host), host.len())`), so the value was
released before the copy (gotchas/raw-address-outlives-bytes.md). The
copy read the right bytes as long as nothing reused the block in between;
a --race build, whose heap is the C library's, reported it on the first
lookup. The values now stay alive past their copies.

## 2026-10-30: port: native Windows record lookups

- Kind: port
- Commit: this commit
- Found by: decision 0417's stage 2 (the lead's queue, after decision 0426)
- Go reference: net/dnsconfig_windows.go (the adapters' DNS servers from GetAdaptersAddresses, fec0::/10 skipped), net/hosts.go (the system directory's drivers\etc\hosts)
- Test: goldens dns_records and net_lookup_dial_timeout on the Windows box (windows/amd64 native) and on arm64, LLVM and Go parity
- Timing: bench/perf/dns on the owner's windows/amd64 box, 11 rounds, median wall: mx (2,000 lookups) Xo 0.217 s, Go net.Resolver (PreferGo) 0.189 s, 1.15x (1.22x after the server setup, none: 0.041 s and 0.045 s); asking GetAdaptersAddresses on every lookup took 11.8 s (60x), so the configuration is kept 5 seconds as Go keeps it

lookup_mx, lookup_txt, lookup_srv and lookup_addr work on native
Windows: they use Xo's own DNS client, as on Linux and macOS, with the
DNS servers of the adapters that are up and the Windows hosts file
(as Go's pure Go resolver, unlike Go's default there, which asks the
system resolver: Windows' NRPT, DNS over HTTPS and cache are not
consulted), instead of returning Io "dns lookups are not supported on windows yet"
(decision 0427).

## 2026-10-30: perf: resolv.conf and /etc/hosts read once, rechecked every 5 seconds

- Kind: perf
- Commit: this commit
- Found by: bench/perf/dns mx at 1.599x Go's instructions; XO_PROF showed open, read and sysctl (the hostname) on every lookup
- Go reference: net/dnsclient_unix.go resolverConfig (tryUpdate: stat at most every 5 seconds, reread on a changed mtime or size), net/hosts.go (the same for /etc/hosts)
- Test: goldens dns_records and net_lookup_dial_timeout (arm64, LLVM, Go parity); TestStaticWords (words 91 to 94)
- Timing: xo bench --ab bench/perf/dns mx, 15 rounds: against the parent, instructions 0.637 (0.634 to 0.644), wall 0.729 (0.645 to 0.865); against Go net.Resolver (PreferGo), instructions 1.004 (0.959 to 1.022, was 1.599), wall 1.12 (0.977 to 1.251, within noise); mx reads no /etc/hosts, so this is the resolv.conf half

Native lookups (lookup_mx, lookup_txt, lookup_srv, lookup_addr and the
address lookups behind net.dial) keep /etc/resolv.conf's text and the
hostname in a process cache, and /etc/hosts in another, and stat each
file at most every 5 seconds, reading it again only when its
modification time or size changed, as Go's resolver does. Each lookup
still parses the cached text.
## 2026-10-30: fix: lookup_addr no longer faults on native Windows

- Kind: fix
- Commit: this commit
- Found by: the native Windows golden run (dns_records exited 139 on windows/amd64)
- Go reference: none (Windows native lookups return Io "not supported" for now, decision 0417)
- Test: dns_records on the Windows box (want_windows.txt: every lookup "not supported", the unparsable address and Denied as elsewhere)
- Timing: none (an error path)

`lookup_addr` reads /etc/hosts before it asks, and on Windows the
native file read made Linux system calls and faulted; it now reads no
file there, so the lookup reports Io "dns lookups are not supported on
windows yet" as the others do.

## 2026-10-29: feature: std/dns, Go's MX, TXT, SRV and PTR lookups

- Kind: feature
- Commit: this commit
- Found by: the lead's queue (2026-10-29), decision 0417
- Go reference: net (lookup.go LookupMX, LookupTXT, LookupSRV, LookupAddr; dnsclient_unix.go goLookupMX, goLookupTXT, goLookupSRV, goLookupPTR, reverseaddr; dnsclient.go byPref and byPriorityWeight; hosts.go lookupStaticAddr) of go1.26.1
- Test: internal/llvm/testdata/golden/dns_records (a UDP and TCP DNS server in the program: MX order, TXT strings joined, SRV order, PTR for IPv4 and IPv6, some and all invalid records, truncation to TCP, NXDOMAIN, SERVFAIL, an address that does not parse, Net.only's Denied) on arm64, LLVM and the Go backend
- Timing: xo bench --ab bench/perf/dns mx (2,000 lookup_mx round trips to a local UDP server), A Go net.Resolver (PreferGo), B Xo native, 15 rounds: wall 1.27 (0.98 to 1.422, within noise; 19% spread), instructions 1.599 (1.523 to 1.617), the server in the program counted on both sides

`dns.lookup_mx`, `lookup_txt`, `lookup_srv` and `lookup_addr` over a
Net (`uses net.dial`), and `dns.Resolver{server}` to ask one server.
Native: Xo's DNS client on Linux and macOS (its file, clock, random,
socket and poll calls gained macOS paths; macOS's scoped resolvers are
not consulted, as with Go's own resolver); Windows returns `Io` ("dns
lookups are not supported on windows yet") for now. Unlike Go, a
response with some invalid records is `Ok` with the valid ones (Go
returns them with an error); `Err` when every record is invalid.
