kind: interop
module: dns
result: pass
commit: 71626f09e
source: 462299ebde346d532286352febd7d6849130e308367727879a7c96c9ff800694
date: 2026-12-11
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" dns
measure: Go's net go1.26.11 net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched, 34s

Interop evidence (decision 0769): std/evidence/dns/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net go1.26.11 net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched
```
