kind: interop
module: dns
result: pass
commit: 966fb0507
source: 0dc0459db36dfb0f1ace5c51035c1d9a0f91e85ecb12faf90b4a4b1bce963e7f
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" dns
measure: Go's net go1.26.11 net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched, 14s

Interop evidence (decision 0769): std/evidence/dns/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net go1.26.11 net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched
```
