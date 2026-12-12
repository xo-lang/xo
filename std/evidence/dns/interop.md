kind: interop
module: dns
result: pass
commit: ea2faf21d
source: 5ddd46ab8134fcfbead21901322c08b9b5a2d6583e584c7561db16c219bfee3c
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" dns
measure: Go's net go1.26.11 net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched, 15s

Interop evidence (decision 0769): std/evidence/dns/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net go1.26.11 net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched
```
