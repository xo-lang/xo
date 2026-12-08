# std/udp changes

## 2026-12-08: test: package net's UDP tests ported or cited (task #1789)

- Kind: test
- Commit: this push
- Found by: task #1789, after #1785's split (scripts/stdaudit/testsplit.txt); gotestparity -module udp: 0 of 24 named
- Go reference: net (go1.26.11)
- Change: 24 of 24 named: 8 cited onto the existing datagram, truncation, close and bad-address rows, the other 16 cited in std/udp_test.xo's header with what std/udp lacks (multicast and interface lists, network strings, deadlines and buffer setters, ResolveUDPAddr, remote name, ReadMsg/WriteMsg control messages)
- Measured: gotestparity -module udp: 24 named, 0 missing, 0 cases

## 2026-12-05: test: the udp differential as a Go reference property; the fuzz harness retired (task #1505)

- Kind: test (decision 0764 stage F)
- Commit: this push
- Found by: task #1505 (the udp fuzz harness, retired)
- Go reference: Go's net package through internal/goref/udp: listen, dial, a port text's exact error, and send (two loopback sockets exchanging datagrams of a drawn length, max and seed)
- Test: std/udp_test.xo "std/udp answers as Go's net package (reference internal/goref/udp)": 3000 cases on each of seeds 1 to 4 pass
- Timing: none

The property draws the step the old differential ran, with the harness's
hosts, port texts and datagram lengths; the reference answers it, and the
step's answer is compared as the old test compared it (a listen or dial
only says ok or error, their address texts being Go's). A service name
is not drawn as a port: the system's services file maps "domain" and
"ntp" to ports this process may not bind, and Go's error text then is
the system's, not the reference's (the port test above leaves them out
for the same reason). internal/stdtest/udpfuzz_test.go, scripts/udpdiff
and TestUdpFuzz's stdproven line go; the fuzz rotation runs the property.

## 2026-12-04: fix: a port's digits saturate at 2^30 as Go's uint32 parsePort does

- Kind: fix
- Commit: this commit
- Found by: task #1450's udp differential (the port step of internal/stdtest TestUdpFuzz)
- Go reference: Go 1.26.11 net/port.go parsePort (cutoff 1 << 30, max 1<<32 - 1)
- Test: std/udp_test.xo "a port with one sign before its digits is Go's parsePort" (the four saturation rows fail at the base), and the port step of the differential over seeds 1 to 4
- Timing: none

Go reads a port's digits in a uint32: when the value is at 2^30 as a
digit starts, or the next value would pass 2^32 - 1, it saturates and
stops, so the bytes after it are never read. A sign after those digits
is therefore no service name: Go says `address 17426353483+9: invalid
port` where the native net kept scanning and said `lookup
udp/17426353483+9: unknown port`. A value the scan does read that is
above 65535 is still "invalid port", and 1073741824+9 is a lookup in
both, the saturating digit never starting.

## 2026-12-04: fix: a listen's port and error texts are Go's parsePort and ListenPacket's

- Kind: fix
- Commit: this commit
- Found by: Xo Lang 2, Go comparison of net.ListenPacket (task #1400)
- Go reference: Go 1.26.11 net/port.go parsePort, net.ListenPacket's
  OpError texts
- Test: std/udp_test.xo "a port with one sign before its digits is Go's
  parsePort" (16 rows; fails at the base, passes after)
- Timing: none

A port of + or - alone is 0 as in Go, and a port past Int's range,
+65536 among them, is "invalid port" with the port as written (the sign
was dropped before). A port with a second sign or other characters
(++0, 0x10) is "lookup udp/PORT: unknown port", Go's failed service
lookup, not an invalid port. The texts no longer repeat the address
after "udp" ("listen udp: address A: ...", as Go's OpError writes an
address error). wasm's udp listen reads ports the same way.

## 2026-11-20: fix: a port with a sign reads as Go's net reads it

- Kind: fix
- Commit: this commit
- Found by: Lang 3, the upstream sweep (TestUdpFuzz seed 1000001, 33 of
  5,000 cases; task #460)
- Go reference: net/port.go parsePort (one + or - before the digits)
- Test: std/udp_test.xo "a port with a sign reads as Go's net reads it";
  TestUdpFuzz seed 1000001 (33 of 5,000 cases differed before, 5,000
  equal on arm64 and llvm after)
- Timing: none

"+0", "-0" and "+53" were errors (getaddrinfo takes no sign); they are
ports 0, 0 and 53, and "-53" is an invalid port, as in Go. The same
address split serves TCP's listen and dial (llrt/netpolicy.xo).

## 2026-11-17: fix: an empty address listens on port 0

- Kind: fix
- Commit: this commit
- Found by: Lang 3, the udp fuzz evidence run (TestUdpFuzz seed 3, case 2934)
- Go reference: net.ListenPacket("udp", "")
- Test: std/udp_test.xo "an empty address listens on port 0"; TestUdpFuzz
  seed 3 (1 of 5,000 cases differed before, 5,000 equal on arm64 and
  llvm after)
- Timing: none
- Shipped in: since std/udp (decision 0406) through v0.35.0

`udp.listen(net, "")` failed with "missing port in address" where Go's
ListenPacket binds port 0 of every interface. It now listens as `":0"`
does, on the native backends and in a wasip2 command; `udp.dial(net, "")`
is still an error, as in Go. The harness also stops trimming its steps, so an
empty address is tested at all.

## 2026-11-17: fix: addresses split as Go's net.SplitHostPort splits them

- Kind: fix
- Commit: this commit
- Found by: Lang 3, the new udp differential against Go's net package
  (internal/stdtest TestUdpFuzz, std Proven fuzz evidence)
- Go reference: net.SplitHostPort, net.ListenPacket, net.Dial
- Test: std/udp_test.xo "addresses split as Go's net splits them";
  TestUdpFuzz (8 of 300 cases differed at seed 2 before, 3,000 of 3,000
  equal on arm64 and llvm after)
- Timing: none
- Shipped in: since std/udp (decision 0406) through v0.35.0

`udp.listen` and `udp.dial` (and TCP's listen and dial and udp's
write_to, which share llrt/netpolicy.split_hostport) split an address at
its last colon whatever came before it, so "::1:53" reached getaddrinfo
as host "::1" and opened a socket where Go reports "too many colons",
and an empty port (`listen(net, "127.0.0.1:")`, `":"`) failed where Go
binds port 0. The split is now Go's: an IPv6 host needs its brackets, a
stray bracket is an error, and an empty port is port 0.

## 2026-11-03: port: std/udp in a wasip2/wasm command

- Kind: port
- Commit: this commit
- Found by: Lang 4, decision 0447 step R2 (the networking std modules on wasip2)
- Go reference: none
- Test: goldens udp_echo and udp_no_tasks as wasm commands (TestWasmCommandGoldens)
- Timing: none
- Shipped in: unreleased

udp.listen, udp.dial, read_from, write_to, write, local_addr and close
run over wasi:sockets/udp in a command, with the native error texts and
deadlines (decision 0447 R2h).

## 2026-11-03: fix: a program whose only network is std/udp builds, and keeps the shutdown

- Kind: fix
- Commit: this commit
- Found by: Lang 1, checking which std modules the compiler's concurrency count missed (after the netpoller tick of gotchas/netpoll-wait-idle-wake-latency.md)
- Go reference: none
- Test: golden udp_no_tasks; internal/llvm TestNativeSignalNetNoTasks/udp
- Timing: none
- Shipped in: since std/udp (decision 0406) through v0.35.0

A program with no task in its code whose only network was std/udp did
not build (`_xo_x_nc_conn_free` is named in `netconn.conn_new` but no
function of the program defines it): the compiler counted neither its
network nor its concurrency, so it built neither the network runtime's
exports nor the scheduler. A call of a std function that declares a
network effect now counts as both (ssa/call.xo net_waits), so such a
program builds, and the two phase shutdown of core 7.5 applies to it: a
blocked read unwinds at the second signal and main's defers run.

## 2026-10-30: fix: a cut datagram on Windows

- Kind: fix
- Commit: this commit
- Found by: the lead's native Windows golden run (2026-10-30: udp_echo
  timed out after "dial echo")
- Go reference: UDPConn.ReadFrom (Go's Windows netFD treats
  WSAEMSGSIZE as a read that filled the buffer)
- Test: internal/llvm/testdata/golden/udp_echo, natively on the Windows
  offload host

On windows/amd64, `read_from(max)` of a datagram longer than max returned
an error instead of its first max bytes: sock.xo's Winsock error mapping
turned WSAEMSGSIZE into EIO, so netconn.xo's check for the truncation
never matched. A server reading with a small max stopped at the first long
datagram and its peer waited forever. WSAEMSGSIZE now maps to EMSGSIZE,
which the check tests.

## 2026-10-29: feature: std/udp

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-29 std survey (std-coverage.md S7): an exporter
  sending statsd and syslog
- Go reference: net.ListenPacket, net.DialUDP, UDPConn.ReadFrom/WriteTo
  (a datagram cut to the buffer); decision 0406
- Test: internal/llvm/testdata/golden/udp_echo (native and Go)

`udp.listen(net, addr)` and `udp.dial(net, addr)` return a UdpConn with
`read_from`, `write_to`, `read`, `write`, `local_addr` and `close`, on the
native backends over llrt/netconn.xo and on the Go backend over Go's net.
