# A UDP port from :0 can be taken for TCP

Status: Observed (2026-12-01, task #1072)

## Symptom

A program that serves UDP and TCP on one port died at start with
`listen tcp 127.0.0.1:PORT: bind: address already in use`. The dns
stress program's llvm run 1 on linux/arm64 host 2 hit this after two
arm64 runs had passed.

## Cause

`udp.listen(net, "127.0.0.1:0")` asks the system for a free UDP port.
The same number can still be in use for TCP: another program's listener,
or a connection of an earlier run in TIME_WAIT. The program then bound
TCP on that port and stopped at the first refusal.

## Fix

Let that port go and pick again. std/evidence/dns/stress `listen_pair`
tries up to 50 picks. `TestDNSStressListenPair` (scripts/stdproven) runs
a test it writes beside a copy of the program, which holds a TCP port and asks for it first.
std/dns_test.xo uses the same pattern for single short tests; a rare
failure there with this message has the same cause.
