kind: interop
module: dns
result: pass
commit: 5490e2dd4
source: 24c0086c73a58b45eb9d5becd51c1f53277e68f18eaf41014dc998f245edfa98
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" dns
measure: Go's net go1.26.11 net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched, 22s

Interop evidence (decision 0769): std/evidence/dns/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net go1.26.11 net.Resolver through internal/goref/dns: 20,000 generated cases of the hostile-server property (MX, TXT, SRV, CNAME, NS and PTR answers over UDP and TCP), every answer matched
```
