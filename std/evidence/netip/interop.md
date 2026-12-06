kind: interop
module: netip
result: pass
commit: 21d27b811
source: 996254b117c8342f1d84a583418190604a69fd9a2a4ccd4c41d2da786eadbcb1
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" netip
measure: Go's net/netip and net go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/netip parses and answers as Go's net/netip and net), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/netip/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/netip and net go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/netip parses and answers as Go's net/netip and net), every answer matched
```
